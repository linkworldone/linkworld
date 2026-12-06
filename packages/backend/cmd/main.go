package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"

	"linkworld-backend/internal/blockchain"
	"linkworld-backend/internal/blockchain/bindings"
	"linkworld-backend/internal/config"
	"linkworld-backend/internal/handlers"
	"linkworld-backend/internal/middleware"
	"linkworld-backend/internal/models"
	"linkworld-backend/internal/repository"
	"linkworld-backend/internal/services"
	"linkworld-backend/internal/sync"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := config.InitDB()
	if err != nil {
		log.Fatal(err)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Operator{},
		&models.Deposit{},
		&models.Bill{},
		&models.UserService{},
		&models.UsageData{},
		&models.Sim{},
	); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}

	// Seed operators if empty —— 显式写 ID=链上 operatorId(1..11)（design §4.5 / arch-review）。
	// operatorId 固定映射：models.Operator.ID == 链上 operatorId，不靠 name 比对。
	// SeedOperators() 是 seed 与 PricingService 费率表的单一事实源（避免两处漂移）。
	var count int64
	db.Model(&models.Operator{}).Count(&count)
	if count == 0 {
		for _, op := range services.SeedOperators() {
			op := op // 显式主键，逐个 Create（GORM 允许指定 ID）
			if err := db.Create(&op).Error; err != nil {
				log.Fatalf("seed operator %d failed: %v", op.ID, err)
			}
		}
		log.Println("Seeded 11 operators（ID=链上 operatorId 1..11，固定映射）")
	}

	userRepo := repository.NewUserRepository(db)
	operatorRepo := repository.NewOperatorRepository(db)
	billRepo := repository.NewBillRepository(db)
	userServiceRepo := repository.NewUserServiceRepository(db)
	depositRepo := repository.NewDepositRepository(db)
	usageRepo := repository.NewUsageDataRepository(db)
	simRepo := repository.NewSimRepository(db)
	// WalletAuth 一次性 nonce 台账（arch-review 🔴 N1）：自建表（与 settlement/event_sync 同策略）。
	nonceRepo := repository.NewWalletNonceRepository(db)
	if err := nonceRepo.Migrate(); err != nil {
		log.Fatalf("迁移 wallet_nonces 表失败：%v", err)
	}
	// 邮箱验证码台账（与 nonce 同自建表策略）。
	emailVerificationRepo := repository.NewEmailVerificationRepository(db)
	if err := emailVerificationRepo.Migrate(); err != nil {
		log.Fatalf("迁移 email_verifications 表失败：%v", err)
	}

	userService := services.NewUserService(userRepo)
	operatorService := services.NewOperatorService(operatorRepo)
	billingService := services.NewBillingService(billRepo, userRepo)
	oracleService := services.NewOracleService(userServiceRepo, billRepo, usageRepo, userRepo)
	notificationService := services.NewNotificationService(userRepo)
	depositService := services.NewDepositService(depositRepo, userRepo)
	userServiceService := services.NewUserServiceService(userServiceRepo, operatorRepo, userRepo)
	virtualGen := services.NewVirtualNumberGenerator()
	operatorAPI := services.NewOperatorAPISimulator()
	// 计价引擎（design §4.2）：费率表占位 + usage 上界 L1 + 单 bill 硬上限 L1（构造/init 已 log.Warn 占位刺眼提示）。
	pricingService := services.NewPricingService()
	oracleV2 := services.NewOracleServiceV2(operatorAPI, pricingService, userRepo, userServiceRepo, billRepo, usageRepo)
	usageService := services.NewUsageService(oracleV2, usageRepo, userRepo, userServiceRepo)
	simService := services.NewSimService(simRepo, userRepo)
	// 邮箱绑定：Mailer 从 env 读 SMTP（未配 SMTP_HOST 走 [DEV] 日志降级，本地可测流程）。
	mailer := services.NewMailer()
	emailService := services.NewEmailService(userRepo, emailVerificationRepo, mailer)

	// walletAuthChainID 绑定到 WalletAuth EIP-712 domain（防跨链重放，arch-review 🔴 N1）。
	// 取 deployments.chainId（与 env CHAIN_ID 一致校验后），加载失败时回退 env CHAIN_ID。
	var walletAuthChainID uint64

	// Initialize blockchain sync (optional - runs in background)
	deploymentsPath := os.Getenv("DEPLOYMENTS_PATH")
	if deploymentsPath == "" {
		deploymentsPath = "configs/deployments.json"
	}
	if deployments, err := config.LoadDeployments(deploymentsPath); err == nil {
		walletAuthChainID = deployments.ChainID
		// RPC 单一优先级（design §6.5）：deployments.json.rpcUrl 为准，env RPC_URL 覆盖。
		rpcURL := deployments.ResolveRPCURL(os.Getenv("RPC_URL"))
		// chainID 一致校验（design §6.5 / arch-review）：deployments.chainId 必须与 env CHAIN_ID 一致。
		if envChainID := parseUint64(os.Getenv("CHAIN_ID")); envChainID != 0 {
			if cerr := deployments.ValidateChainID(envChainID); cerr != nil {
				log.Fatal(cerr)
			}
		}
		// 占位零地址合约提示（T4 event_sync 据此跳过订阅）。
		if ph := deployments.PlaceholderContracts(); len(ph) > 0 {
			log.Printf("WARN: 合约占位零地址（未上链，事件同步将跳过）：%v", ph)
		}
		if rpcURL != "" {
			bcClient, err := blockchain.NewClient(rpcURL, deployments.ChainID, deployments.Proxies)
			if err == nil {
				// owner key 内存注入开启链上写（design §6.2 / §7.1）：从 env 读，仅内存、不落盘、
				// 不进日志（client 内仅打 owner address）；缺失或 chainID 不一致 → 写降级关闭，
				// 只读 + event_sync 仍可跑（owner=平台 root，不 fatal）。
				if ownerKey := os.Getenv("ORACLE_OWNER_PRIVATE_KEY"); ownerKey != "" {
					if werr := bcClient.EnableOwnerWrites(ownerKey); werr != nil {
						log.Printf("WARN: 链上写降级关闭（EnableOwnerWrites 失败）：%v", werr)
					}
				} else {
					log.Println("WARN: 未设置 ORACLE_OWNER_PRIVATE_KEY，链上写降级关闭（只读仍可）")
				}

				// 结算编排器装配（T6，design §6.1）：仅 owner 写就绪（CanWrite）时挂载——
				// NewSettlementBatchRepoStore（DB 持久幂等 + 历史月均）→ NewSettlementOrchestrator
				// → oracleV2.SetSettlementOrchestrator。未就绪 → 不装配，SettleMonthlyOnChain 返回降级 error。
				if bcClient.CanWrite() {
					batchRepo := repository.NewSettlementBatchRepository(db)
					if merr := batchRepo.Migrate(); merr != nil {
						log.Printf("WARN: 迁移 settlement_batches 表失败，结算编排器未装配：%v", merr)
					} else if store, serr := services.NewSettlementBatchRepoStore(batchRepo); serr != nil {
						log.Printf("WARN: 构造结算 store 失败，结算编排器未装配：%v", serr)
					} else {
						oracleV2.SetSettlementOrchestrator(services.NewSettlementOrchestrator(bcClient, store))
						log.Println("结算编排器已装配（owner 写就绪，月度上链结算可用）")
					}
				} else {
					log.Println("WARN: owner 写未就绪，结算编排器未装配（月度上链结算降级，仅落 DB bill）")
				}

				if ethClient := bcClient.EthClient(); ethClient != nil {
					// operatorId 固定映射 sanity check（design §4.5 / arch-review）：读链 ServiceManager
					// 校验 seed 的 operatorId 在链上存在、countryCode 一致、分账地址非零，不靠 name 比对。
					// 占位零地址（未上链）→ 降级跳过（不阻塞启动）。不一致 → 默认 warn（资金环境可配 fail-fast）。
					smAddr := deployments.Proxies["ServiceManager"]
					if config.IsPlaceholder(smAddr) {
						log.Println("WARN: ServiceManager 占位零地址（未上链），跳过 operatorId sanity check")
					} else if smCaller, cerr := bindings.NewServiceManagerCaller(smAddr, ethClient); cerr != nil {
						log.Printf("WARN: 构造 ServiceManager caller 失败，跳过 operatorId sanity check：%v", cerr)
					} else {
						reader := services.NewServiceManagerCallerReader(smCaller)
						if mism, scerr := services.SanityCheckOperators(reader, services.SeedOperators()); scerr != nil {
							log.Printf("WARN: operatorId sanity check 读链失败（降级跳过）：%v", scerr)
						} else if len(mism) > 0 {
							// 默认 warn（design §4.5：可配置降级为 fail-fast，资金环境建议 fail）。
							log.Printf("WARN: operatorId 链上/seed 不一致（共 %d 项，分账打错风险，上线前必查）：%v", len(mism), mism)
						} else {
							log.Println("operatorId sanity check 通过（seed ID==链上 operatorId，countryCode 一致，分账地址非零）")
						}
					}

					eventSync := sync.NewEventSync(ethClient, userRepo, deployments.Proxies)
					go eventSync.Start(context.Background())
				}
				log.Println("Blockchain event sync started")
			}
		}
	}

	// WalletAuth chainID 兜底（deployments 加载失败时回退 env CHAIN_ID）。
	if walletAuthChainID == 0 {
		walletAuthChainID = parseUint64(os.Getenv("CHAIN_ID"))
	}
	if walletAuthChainID == 0 {
		// WalletAuth EIP-712 必须绑定确定 chainId（防跨链重放，🔴 N1）；无 chainId 无法安全鉴权 → fail。
		log.Fatal("无法确定 chainId（deployments.json 与 env CHAIN_ID 均缺失）：WalletAuth 不可用，拒绝启动")
	}

	handler := handlers.NewHandler(userService, operatorService, billingService, oracleService, notificationService, depositService, userServiceService, virtualGen, oracleV2, usageService, simService, emailService, nonceRepo)

	// AdminAuth 中间件（design §6.6）：缺 ADMIN_API_KEY → 启动 fail（管理端点不允许裸奔）。
	adminAuth, aerr := middleware.NewAdminAuth(os.Getenv("ADMIN_API_KEY"))
	if aerr != nil {
		log.Fatalf("AdminAuth 初始化失败：%v", aerr)
	}
	// WalletAuth 中间件（design §6.6 / arch-review 🔴 N1）：EIP-712 + ecrecover 绑 wallet + 一次性 nonce 台账。
	// 每个写端点绑定各自的 action（review Medium）：为某动作签的 nonce 不可挪用到别的端点。
	walletAuth := func(action string) gin.HandlerFunc {
		return middleware.NewWalletAuth(nonceRepo, walletAuthChainID, action)
	}

	r := gin.Default()

	// CORS 收口（arch-review/design §7.1）：固定 origin 白名单，禁 "*" + credentials；
	// AllowHeaders 放行 WalletAuth/AdminAuth 自定义鉴权头。
	r.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins(),
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{
			"Content-Type", "Authorization",
			middleware.HeaderAdminKey,
			middleware.HeaderWalletAddr, middleware.HeaderWalletNonce,
			middleware.HeaderWalletAction, middleware.HeaderWalletSig,
		},
		AllowCredentials: true,
	}))

	handlers.RegisterRoamzyRoutes(r)

	// --- 公开读端点（无需鉴权，design §6.6）---
	r.POST("/api/register", walletAuth("register"), handler.Register)
	r.GET("/api/user/:wallet", handler.GetUser)
	r.GET("/api/operators", handler.GetOperators)
	r.GET("/api/service/:wallet", handler.GetUserService)
	r.GET("/api/bills/:wallet", handler.GetBills)
	r.GET("/api/deposit/:wallet", handler.GetDeposit)
	r.GET("/api/deposit/:wallet/history", handler.GetDepositHistory)
	r.POST("/api/virtual-number/generate", handler.GenerateVirtualNumber)
	r.GET("/api/countries", handler.GetCountryList)
	r.GET("/api/usage/:wallet", handler.GetUsage)
	r.GET("/api/sim/:wallet", handler.GetSims)
	// WalletAuth nonce 签发（公开：前端取 nonce 再签名）。
	r.GET("/api/auth/nonce/:wallet", handler.GetWalletNonce)

	// --- 用户写端点（WalletAuth：钱包签名 ecrecover 绑 wallet，design §6.6）---
	r.POST("/api/service/activate", walletAuth("service/activate"), handler.ActivateService)
	r.POST("/api/service/deactivate", walletAuth("service/deactivate"), handler.DeactivateService)
	r.POST("/api/bills/pay", walletAuth("bills/pay"), handler.PayBill)  // B2：仅写 pending 意向不置 IsPaid
	r.POST("/api/deposit", walletAuth("deposit"), handler.Deposit)      // 意向记录
	r.POST("/api/withdraw", walletAuth("withdraw"), handler.Withdraw)   // B3：不凭 txHash 记账，仅 pending
	r.POST("/api/sim/claim", walletAuth("sim/claim"), handler.ClaimSim) // 流量卡销毁兑换 SIM：仅 pending 意向
	r.POST("/api/email/bind", walletAuth("email/bind"), handler.BindEmail)
	r.POST("/api/email/verify", walletAuth("email/verify"), handler.VerifyEmail)

	// --- 管理/平台触发端点（AdminAuth：X-Admin-Key 常量时间比较，design §6.6）---
	r.POST("/api/oracle/monthly-bill", adminAuth, handler.TriggerMonthlyBill)
	r.POST("/api/usage/submit", adminAuth, handler.SubmitUsage) // + binding max= 范围校验（B4）
	r.POST("/api/notification/send", adminAuth, handler.SendNotification)

	listenAddr := strings.TrimSpace(os.Getenv("SERVER_ADDR"))
	if listenAddr == "" {
		listenAddr = "127.0.0.1:" + getEnv("SERVER_PORT", "8080")
	}
	if err := r.Run(listenAddr); err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}
}

func allowedOrigins() []string {
	raw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if raw == "" {
		return []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:3000"}
	}

	origins := make([]string, 0)
	for _, origin := range strings.Split(raw, ",") {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			continue
		}
		if origin == "*" {
			log.Fatal("CORS_ALLOWED_ORIGINS must contain exact origins, not *")
		}
		origins = append(origins, origin)
	}
	return origins
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// parseUint64 解析 env 字符串为 uint64；空或非法返回 0（视为「未设置」，由调用方决定是否强制）。
func parseUint64(s string) uint64 {
	if s == "" {
		return 0
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0
	}
	return v
}
