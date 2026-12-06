package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const roamzyResponseLimit = 2 << 20

var roamzyCountrySlugPattern = regexp.MustCompile(`^[a-z0-9-]{1,80}package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const roamzyResponseLimit = 2 << 20

)

type roamzyCacheEntry struct {
	body      []byte
	status    int
	expiresAt time.Time
}

var roamzyCache = struct {
	sync.Mutex
	items map[string]roamzyCacheEntry
}{items: make(map[string]roamzyCacheEntry)}

var roamzyHTTPClient = &http.Client{
	Timeout: 12 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 || len(via) == 0 || req.URL.Scheme != "https" || req.URL.Host != via[0].URL.Host {
			return http.ErrUseLastResponse
		}
		return nil
	},
}

// RegisterRoamzyRoutes exposes read-only Roamzy catalog and estimate data.
// Order creation is intentionally not proxied here: it creates a real invoice
// and requires per-user account/session ownership plus an explicit purchase UX.
func RegisterRoamzyRoutes(r gin.IRoutes) {
	r.GET("/api/roamzy/status", roamzyGet("/status"))
	r.GET("/api/roamzy/countries", roamzyGet("/catalog"))
	r.GET("/api/roamzy/payment-options", roamzyGet("/payment-options"))
	r.GET("/api/roamzy/countries/:slug", func(c *gin.Context) {
		slug := c.Param("slug")
		if !roamzyCountrySlugPattern.MatchString(slug) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid country slug"})
			return
		}
		roamzyProxy(c, http.MethodGet, "/countries/"+url.PathEscape(slug), nil)
	})
	r.POST("/api/roamzy/estimate", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var req struct {
			CountrySlug string  `json:"country_slug" binding:"required"`
			MBEstimated float64 `json:"mb_estimated" binding:"required,gt=0,lte=1000000"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || !roamzyCountrySlugPattern.MatchString(req.CountrySlug) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "provide a valid country_slug and mb_estimated between 0 and 1000000"})
			return
		}
		body, _ := json.Marshal(req)
		roamzyProxy(c, http.MethodPost, "/estimate", body)
	})
}

func roamzyGet(path string) gin.HandlerFunc {
	return func(c *gin.Context) { roamzyProxy(c, http.MethodGet, path, nil) }
}

func roamzyProxy(c *gin.Context, method, path string, body []byte) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("ROAMZY_API_BASE")), "/")
	if base == "" {
		base = "https://roamzy.io/api/v1"
	}
	target, err := url.Parse(base + path)
	if err != nil || target.Scheme != "https" || target.Host == "" {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Roamzy API is unavailable"})
		return
	}

	cacheKey := method + ":" + target.String()
	cacheable := method == http.MethodGet && (path == "/status" || path == "/catalog" || path == "/payment-options")
	if cacheable {
		if cached, status, ok := getRoamzyCache(cacheKey); ok {
			c.Header("Cache-Control", "public, max-age=30")
			c.Data(status, "application/json; charset=utf-8", cached)
			return
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 12*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, target.String(), bytes.NewReader(body))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Roamzy API is unavailable"})
		return
	}
	req.Header.Set("Accept", "application/json")
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := roamzyHTTPClient.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not reach Roamzy"})
		return
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, roamzyResponseLimit+1))
	if err != nil || len(data) > roamzyResponseLimit {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Roamzy returned an invalid response"})
		return
	}
	var payload json.RawMessage
	if err := json.Unmarshal(data, &payload); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Roamzy returned an invalid response"})
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.Data(resp.StatusCode, "application/json; charset=utf-8", data)
		return
	}
	if cacheable {
		c.Header("Cache-Control", "public, max-age=30")
		setRoamzyCache(cacheKey, http.StatusOK, []byte(payload), time.Minute)
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", payload)
}

func getRoamzyCache(key string) ([]byte, int, bool) {
	roamzyCache.Lock()
	defer roamzyCache.Unlock()
	entry, ok := roamzyCache.items[key]
	if !ok {
		return nil, 0, false
	}
	if time.Now().After(entry.expiresAt) {
		delete(roamzyCache.items, key)
		return nil, 0, false
	}
	return append([]byte(nil), entry.body...), entry.status, true
}

func setRoamzyCache(key string, status int, body []byte, ttl time.Duration) {
	roamzyCache.Lock()
	defer roamzyCache.Unlock()
	now := time.Now()
	for cachedKey, entry := range roamzyCache.items {
		if now.After(entry.expiresAt) {
			delete(roamzyCache.items, cachedKey)
		}
	}
	if len(roamzyCache.items) >= 256 {
		var oldestKey string
		var oldest time.Time
		for cachedKey, entry := range roamzyCache.items {
			if oldestKey == "" || entry.expiresAt.Before(oldest) {
				oldestKey, oldest = cachedKey, entry.expiresAt
			}
		}
		delete(roamzyCache.items, oldestKey)
	}
	roamzyCache.items[key] = roamzyCacheEntry{body: append([]byte(nil), body...), status: status, expiresAt: now.Add(ttl)}
}
