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
	"time"

	"github.com/gin-gonic/gin"
)

const roamzyResponseLimit = 2 << 20

var roamzyCountrySlugPattern = regexp.MustCompile(`^[a-z0-9-]{1,80}$`)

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

	resp, err := (&http.Client{Timeout: 12 * time.Second}).Do(req)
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
	c.Header("Cache-Control", "public, max-age=30")
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.Data(resp.StatusCode, "application/json; charset=utf-8", data)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", payload)
}
