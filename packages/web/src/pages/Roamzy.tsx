import { useEffect, useMemo, useState } from "react";
import { ArrowLeft, ExternalLink, Globe, Loader2, RefreshCw } from "lucide-react";
import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  roamzyApi,
  type RoamzyCatalog,
  type RoamzyEstimate,
  type RoamzyPaymentOptions,
  type RoamzyStatus,
} from "@/services/api/roamzyApi";

export default function Roamzy() {
  const { i18n } = useTranslation();
  const zh = i18n.language.toLowerCase().startsWith("zh");
  const [status, setStatus] = useState<RoamzyStatus | null>(null);
  const [catalog, setCatalog] = useState<RoamzyCatalog | null>(null);
  const [payments, setPayments] = useState<RoamzyPaymentOptions | null>(null);
  const [country, setCountry] = useState("");
  const [mb, setMb] = useState("1024");
  const [estimate, setEstimate] = useState<RoamzyEstimate | null>(null);
  const [payCode, setPayCode] = useState("");
  const [topup, setTopup] = useState("20");
  const [demoOrder, setDemoOrder] = useState<{ id: string; paid: boolean; country: string; amount: number; payment: string } | null>(null);
  const [loading, setLoading] = useState(true);
  const [estimating, setEstimating] = useState(false);
  const [error, setError] = useState("");

  const countries = useMemo(() => catalog?.countries ?? [], [catalog]);

  async function load() {
    setLoading(true);
    setError("");
    try {
      const [nextStatus, nextCatalog, nextPayments] = await Promise.all([
        roamzyApi.status(),
        roamzyApi.countries(),
        roamzyApi.paymentOptions(),
      ]);
      setStatus(nextStatus);
      setCatalog(nextCatalog);
      setPayments(nextPayments);
      setPayCode((current) => current || nextPayments.options?.[0]?.code || "");
      setTopup((current) => current === "20" ? String(nextPayments.minimum_usdt ?? 20) : current);
    } catch (e) {
      setError(e instanceof Error ? e.message : (zh ? "暂时无法加载 Roamzy 数据" : "Could not load Roamzy data"));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void load();
  }, []);

  async function calculate() {
    const amount = Number(mb);
    if (!country || !Number.isFinite(amount) || amount <= 0 || amount > 1_000_000) {
      setError(zh ? "请输入 1 到 1,000,000 MB 之间的用量" : "Enter a data estimate between 1 and 1,000,000 MB");
      return;
    }
    setEstimating(true);
    setError("");
    setEstimate(null);
    try {
      setEstimate(await roamzyApi.estimate(country, amount));
    } catch (e) {
      setError(e instanceof Error ? e.message : (zh ? "暂时无法计算" : "Could not calculate an estimate"));
    } finally {
      setEstimating(false);
    }
  }

  function createDemoOrder() {
    const amount = Number(topup);
    if (!country || !payCode || !Number.isFinite(amount) || amount < minTopup) {
      setError(zh ? "演示金额不能低于 " + minTopup + " USDT，并请选择支付网络" : "Choose a payment network and enter at least " + minTopup + " USDT");
      return;
    }
    setError("");
    setDemoOrder({ id: "demo-" + window.crypto.randomUUID().slice(0, 8), paid: false, country: selected?.name ?? country, amount, payment: payments?.options.find((option) => option.code === payCode)?.display || payCode });
  }

  const selected = countries.find((item) => item.slug === country);
  const total = catalog?.coverage?.total_countries ?? countries.length;
  const minTopup = payments?.minimum_usdt ?? 20;
  const estimateAmount = estimate?.result?.amount_usdt;

  return (
    <main className="min-h-screen max-w-mobile mx-auto bg-surface px-4 py-5 text-text-primary space-y-4">
      <div className="flex items-center justify-between">
        <Link to="/" className="inline-flex items-center gap-2 text-sm text-text-secondary hover:text-text-primary">
          <ArrowLeft className="size-4" />
          {zh ? "返回 LinkWorld" : "Back to LinkWorld"}
        </Link>
        <Button variant="outline" size="sm" onClick={() => void load()} disabled={loading}>
          {loading ? <Loader2 className="size-4 animate-spin" /> : <RefreshCw className="size-4" />}
          {zh ? "刷新" : "Refresh"}
        </Button>
      </div>

      <Card>
        <CardContent className="py-5 space-y-3">
          <div className="flex items-center gap-3">
            <div className="size-11 rounded-full bg-brand-royal/10 flex items-center justify-center">
              <Globe className="size-5 text-brand-royal" />
            </div>
            <div>
              <h1 className="text-xl font-bold">Roamzy eSIM</h1>
              <p className="text-xs text-text-secondary">
                {zh ? "Roamzy 实时国家覆盖、按量资费与支付网络" : "Live coverage, usage rates and payment networks from Roamzy"}
              </p>
            </div>
          </div>
          <p className="text-sm text-text-secondary leading-relaxed">
            {zh
              ? `Roamzy 是独立的 eSIM 服务：按实际流量计费，资费因国家而异；此页面仅查询与估算，最低充值为 ${minTopup} USDT。`
              : `Roamzy is a separate eSIM provider billed by actual data usage; rates vary by country. This page is for lookup and estimates only. Minimum top-up: ${minTopup} USDT.`}
          </p>
          {status?.purchases_paused && (
            <p className="rounded-md bg-status-danger/10 px-3 py-2 text-xs text-status-danger">
              {zh ? "Roamzy 当前暂停购买。" : "Roamzy has paused purchases."}
              {status.reason ? ` ${status.reason}` : ""}
            </p>
          )}
          <div className="text-xs text-text-secondary">
            {zh ? `覆盖国家/地区：${total}` : `Countries and regions: ${total}`}
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardContent className="py-5 space-y-4">
          <h2 className="font-semibold">{zh ? "流量资费估算" : "Data cost estimate"}</h2>
          {loading ? (
            <div className="flex items-center gap-2 text-sm text-text-secondary">
              <Loader2 className="size-4 animate-spin" /> {zh ? "正在读取 Roamzy 数据…" : "Loading Roamzy data…"}
            </div>
          ) : (
            <>
              <label className="block space-y-1.5 text-sm">
                <span>{zh ? "目的地" : "Destination"}</span>
                <select
                  value={country}
                  onChange={(event) => { setCountry(event.target.value); setEstimate(null); }}
                  className="w-full rounded-md border border-border bg-background px-3 py-2"
                >
                  <option value="" disabled>{zh ? "请选择目的地" : "Select a destination"}</option>
                  {countries.map((item) => (
                    <option key={item.slug} value={item.slug}>{item.flag ? `${item.flag} ` : ""}{item.name}</option>
                  ))}
                </select>
              </label>
              <label className="block space-y-1.5 text-sm">
                <span>{zh ? "预计用量（MB）" : "Estimated usage (MB)"}</span>
                <input
                  type="number"
                  min="1"
                  max="1000000"
                  value={mb}
                  onChange={(event) => { setMb(event.target.value); setEstimate(null); }}
                  className="w-full rounded-md border border-border bg-background px-3 py-2"
                />
              </label>
              {selected && (
                <p className="text-xs text-text-secondary">
                  {zh ? "当前参考资费" : "Current reference rate"}:{" "}
                  {selected.rate_usdt_per_gb != null
                    ? `$${selected.rate_usdt_per_gb.toFixed(4)} / GB`
                    : selected.rate_usdt_per_mb != null
                      ? `$${(selected.rate_usdt_per_mb * 1024).toFixed(4)} / GB`
                      : "—"}
                </p>
              )}
              <Button onClick={() => void calculate()} disabled={!country || estimating}>
                {estimating && <Loader2 className="size-4 animate-spin" />}
                {zh ? "估算费用" : "Estimate cost"}
              </Button>
              {estimateAmount != null && (
                <div className="rounded-md bg-brand-royal/5 p-3">
                  <div className="text-xs text-text-secondary">{zh ? "参考估算" : "Reference estimate"}</div>
                  <div className="text-xl font-bold">${estimateAmount.toFixed(6)} USDT</div>
                  <p className="text-xs text-text-secondary">
                    {zh ? "这只是按估算用量计算的参考值，不是订单报价，也不会预留流量。" : "This is an indicative calculation for the selected data volume, not an order quote or reserved balance."}
                  </p>
                </div>
              )}
            </>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardContent className="py-5 space-y-3">
          <h2 className="font-semibold">{zh ? "当前支持的支付网络" : "Available payment networks"}</h2>
          {payments?.options?.length ? (
            <div className="flex flex-wrap gap-2">
              {payments.options.map((option) => (
                <span key={option.code} className="rounded-full border border-border px-3 py-1.5 text-xs">
                  {option.display || `${option.stablecoin} · ${option.network}`}
                </span>
              ))}
            </div>
          ) : !loading ? (
            <p className="text-sm text-text-secondary">{zh ? "暂时无法读取支付网络。" : "Payment options are unavailable right now."}</p>
          ) : null}
          <p className="text-xs text-text-secondary">
            {zh
              ? "LinkWorld 当前的 Arbitrum Sepolia 测试币不能直接支付 Roamzy 的真实订单。此演示不会创建订单或扣款。"
              : "LinkWorld's current Arbitrum Sepolia test tokens cannot pay for a real Roamzy order. This demo does not create orders or charge you."}
          </p>
          <div className="space-y-3 border-t border-border pt-3">
            <label className="block space-y-1.5 text-sm">
              <span>{zh ? "演示支付网络" : "Demo payment network"}</span>
              <select
                value={payCode}
                onChange={(event) => setPayCode(event.target.value)}
                className="w-full rounded-md border border-border bg-background px-3 py-2"
              >
                {(payments?.options ?? []).map((option) => (
                  <option key={option.code} value={option.code}>
                    {option.display || option.stablecoin + " · " + option.network}
                  </option>
                ))}
              </select>
            </label>
            <label className="block space-y-1.5 text-sm">
              <span>{zh ? "模拟充值金额（USDT）" : "Demo top-up amount (USDT)"}</span>
              <input
                type="number"
                min={minTopup}
                step="1"
                value={topup}
                onChange={(event) => setTopup(event.target.value)}
                className="w-full rounded-md border border-border bg-background px-3 py-2"
              />
              <span className="block text-xs text-text-secondary">
                {zh ? "演示校验最低金额：" + minTopup + " USDT" : "Demo validates the provider's current minimum: " + minTopup + " USDT"}
              </span>
            </label>
            <Button onClick={createDemoOrder} disabled={loading || !country || !payments?.options?.length}>
              {zh ? "创建模拟订单" : "Create demo order"}
            </Button>
            {demoOrder && (
              <div className="rounded-md bg-brand-royal/5 p-3 space-y-2" role="status">
                <div className="font-semibold">
                  {zh ? "演示订单已创建" : "Demo order created"}
                </div>
                <div className="text-xs text-text-secondary">
                  {zh ? "演示编号" : "Demo reference"}: {demoOrder.id}<br />
                  {zh ? "目的地" : "Destination"}: {demoOrder.country}<br />
                  {zh ? "充值" : "Top-up"}: {demoOrder.amount} USDT · {demoOrder.payment}
                </div>
                <p className="text-xs text-text-secondary">
                  {demoOrder.paid
                    ? (zh ? "模拟流程完成。没有发送付款，也没有开通 eSIM。" : "Demo flow completed. No payment was sent and no eSIM was activated.")
                    : (zh ? "这是本地演示状态，不是 Roamzy 真实订单或付款请求。" : "This is local demo state, not a real Roamzy order or payment request.")}
                </p>
                {!demoOrder.paid && (
                  <Button variant="outline" size="sm" onClick={() => setDemoOrder({ ...demoOrder, paid: true })}>
                    {zh ? "模拟付款完成" : "Simulate payment confirmation"}
                  </Button>
                )}
              </div>
            )}
          </div>
          <a
            href="https://roamzy.io/mcp-server"
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1 text-sm text-brand-royal hover:underline"
          >
            {zh ? "查看 Roamzy 服务说明" : "Read about Roamzy"} <ExternalLink className="size-3" />
          </a>
        </CardContent>
      </Card>

      {error && <p role="alert" className="rounded-md bg-status-danger/10 px-3 py-2 text-sm text-status-danger">{error}</p>}
    </main>
  );
}

