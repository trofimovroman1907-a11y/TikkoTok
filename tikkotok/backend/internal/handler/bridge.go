package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// ============================================================================
// TikTok bridge
//
// The fork can talk to the real TikTok web API instead of only playing local
// demo content. This file is the whole integration: a proxy that asks
// tiktok.com for the item list behind the "For You" web feed and maps it into
// the shape TikkoTok's client already understands.
//
// TikTok only serves that endpoint to a browser session with the right query
// signature (msToken / X-Bogus), so the bridge is honest about failure: the
// status endpoint reports whether the host can reach tiktok.com at all, and the
// trending endpoint returns a 502 with the upstream reason rather than inventing
// videos. The client then keeps using the self-hosted feed.
// ============================================================================

const (
	defaultTikTokBase   = "https://www.tiktok.com"
	defaultTikTokRegion = "RU"
	bridgeCacheTTL      = 45 * time.Second
)

type bridgeStatus struct {
	Enabled    bool   `json:"enabled"`
	Upstream   string `json:"upstream"`
	Region     string `json:"region"`
	Reachable  bool   `json:"reachable"`
	HTTPStatus int    `json:"http_status"`
	CheckedAt  string `json:"checked_at"`
	Error      string `json:"error,omitempty"`
	Mode       string `json:"mode"`
}

type bridgeProbe struct {
	mu      sync.Mutex
	status  bridgeStatus
	checked time.Time
}

var probe bridgeProbe

func tiktokBase() string {
	if v := os.Getenv("TIKTOK_API_BASE"); v != "" {
		return v
	}
	return defaultTikTokBase
}

func tiktokRegion() string {
	if v := os.Getenv("TIKTOK_REGION"); v != "" {
		return v
	}
	return defaultTikTokRegion
}

func tiktokEnabled() bool {
	return os.Getenv("TIKTOK_BRIDGE_ENABLED") != "0"
}

func tiktokClient() *http.Client {
	return &http.Client{Timeout: 7 * time.Second}
}

func trendingURL(region string) string {
	q := url.Values{}
	q.Set("aid", "1988")
	q.Set("app_language", "ru")
	q.Set("app_name", "tiktok_web")
	q.Set("browser_language", "ru-RU")
	q.Set("browser_platform", "Win32")
	q.Set("browser_name", "Mozilla")
	q.Set("count", "12")
	q.Set("device_platform", "web_pc")
	q.Set("region", region)
	q.Set("priority_region", region)
	q.Set("from_page", "fyp")
	q.Set("pull_type", "0")
	return fmt.Sprintf("%s/api/recommend/item_list/?%s", tiktokBase(), q.Encode())
}

// probeUpstream performs a cheap request against the web endpoint and remembers
// the outcome for a short while so the UI can poll it without hammering TikTok.
func probeUpstream(force bool) bridgeStatus {
	probe.mu.Lock()
	defer probe.mu.Unlock()

	if !force && time.Since(probe.checked) < bridgeCacheTTL && probe.status.CheckedAt != "" {
		return probe.status
	}

	st := bridgeStatus{
		Enabled:   tiktokEnabled(),
		Upstream:  tiktokBase(),
		Region:    tiktokRegion(),
		CheckedAt: time.Now().UTC().Format(time.RFC3339),
		Mode:      "proxy",
	}

	req, err := http.NewRequest(http.MethodGet, trendingURL(tiktokRegion()), nil)
	if err != nil {
		st.Error = err.Error()
	} else {
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124 Safari/537.36")
		req.Header.Set("Accept", "application/json, text/plain, */*")
		req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en;q=0.8")
		resp, err := tiktokClient().Do(req)
		if err != nil {
			st.Error = err.Error()
		} else {
			st.HTTPStatus = resp.StatusCode
			io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
			resp.Body.Close()
			st.Reachable = resp.StatusCode > 0 && resp.StatusCode < 500
			if !st.Reachable {
				st.Error = fmt.Sprintf("upstream responded %d", resp.StatusCode)
			}
		}
	}

	probe.status = st
	probe.checked = time.Now()
	return st
}

// BridgeStatus reports whether this host can reach the real TikTok API.
func (h *Handler) BridgeStatus(c *gin.Context) {
	c.JSON(http.StatusOK, probeUpstream(false))
}

// TikTokTrending proxies the real For You item list and maps it to TikkoTok's
// video shape. On any upstream failure it answers 502 with the reason.
func (h *Handler) TikTokTrending(c *gin.Context) {
	region := c.DefaultQuery("region", tiktokRegion())
	req, err := http.NewRequest(http.MethodGet, trendingURL(region), nil)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"ok": false, "error": err.Error()})
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en;q=0.8")

	resp, err := tiktokClient().Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"ok": false, "upstream": tiktokBase(), "error": err.Error()})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))

	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusBadGateway, gin.H{
			"ok":          false,
			"upstream":    tiktokBase(),
			"status":      resp.StatusCode,
			"error":       "tiktok rejected the anonymous request (signature required)",
			"body_excerpt": string(body[:min(len(body), 220)]),
		})
		return
	}

	var payload struct {
		ItemList []struct {
			ID       string `json:"id"`
			Desc     string `json:"desc"`
			Video    struct {
				Cover  string   `json:"cover"`
				Play   string   `json:"playAddr"`
				DynamicCover string `json:"dynamicCover"`
			} `json:"video"`
			Stats struct {
				PlayCount    int64 `json:"playCount"`
				DiggCount    int64 `json:"diggCount"`
				CommentCount int64 `json:"commentCount"`
				ShareCount   int64 `json:"shareCount"`
			} `json:"stats"`
			Author struct {
				UniqueID string `json:"uniqueId"`
				Nickname string `json:"nickname"`
				Avatar   string `json:"avatarLarger"`
			} `json:"author"`
		} `json:"itemList"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"ok": false, "error": "unexpected upstream payload", "detail": err.Error()})
		return
	}

	items := make([]gin.H, 0, len(payload.ItemList))
	for _, it := range payload.ItemList {
		items = append(items, gin.H{
			"id":         it.ID,
			"author":     it.Author.Nickname,
			"username":   it.Author.UniqueID,
			"avatar":     it.Author.Avatar,
			"description": it.Desc,
			"cover":      it.Video.Cover,
			"video_url":  it.Video.Play,
			"plays":      it.Stats.PlayCount,
			"likes":      it.Stats.DiggCount,
			"comments":   it.Stats.CommentCount,
			"shares":     it.Stats.ShareCount,
		})
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "source": "tiktok.com", "region": region, "count": len(items), "items": items})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
