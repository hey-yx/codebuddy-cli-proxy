package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"workbuddy2api-pure/internal/config"
)

const (
	DeviceTokenCacheTTL          = 5 * time.Second
	DeviceTokenHTTPCacheTTL      = 300 * time.Second
	DeviceTokenHTTPErrorCacheTTL = 5 * time.Second
	DeviceTokenHTTPTimeout       = 45 * time.Second
	DeviceTokenMaxBytes          = 131072
	DeviceTokenFileReadLimit     = DeviceTokenMaxBytes + 64
	DeviceTokenMaxPushedAccounts = 2048
	DeviceTokenMaxTTLSeconds     = 86400
	DeviceTokenDefaultTTLSeconds = 360
	DeviceTokenStaleSeconds      = 360 // 5m official CLI refresh interval + 60s grace window
	DeviceTokenCollisionWindow   = 600 * time.Second
	deviceTokenStateFilename     = ".ccp-device-tokens.state"
)

// ErrMissingDeviceToken is returned when a CN account has no fresh Turing X-Device-Token.
// Requests are blocked (fail-closed) rather than sent without a valid token.
var ErrMissingDeviceToken = errors.New("缺少有效图灵设备票据 (X-Device-Token)，已拒绝发往上游；请在控制台「取票源」配置并确保 360s 内有新鲜票据")

// ErrDeviceTokenCollision is returned when two distinct accounts resolve to the exact
// same X-Device-Token within DeviceTokenCollisionWindow. Requests are blocked (fail-closed)
// to prevent cross-account fingerprint collision / 12153 session revocation.
var ErrDeviceTokenCollision = errors.New("检测到不同账号复用了相同的 X-Device-Token，已拦截防风控连坐")

var safeTokenFileUIDRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// DeviceTokenStatus holds redacted diagnostics for X-Device-Token sources.
// The raw token never leaves memory or appears in API responses.
type DeviceTokenStatus struct {
	Path           string              `json:"path"`
	Intl           bool                `json:"intl"`
	Configured     bool                `json:"configured"`
	Loaded         bool                `json:"loaded"`
	Ready          bool                `json:"ready"`
	Stale          bool                `json:"stale"`
	Mode           string              `json:"mode"`
	Source         string              `json:"source"`
	Platform       string              `json:"platform,omitempty"`
	Length         int                 `json:"length"`
	Masked         string              `json:"masked,omitempty"`
	UpdatedAt      int64               `json:"updatedAt,omitempty"`
	LoadedAt       int64               `json:"loadedAt,omitempty"`
	ExpiresAt      int64               `json:"expiresAt,omitempty"`
	PushedAccounts int                 `json:"pushedAccounts"`
	Feeders        []FeederTokenStatus `json:"feeders,omitempty"`
	DefaultFeeder  string              `json:"defaultFeeder,omitempty"`
	TTLSeconds     int                 `json:"ttlSeconds"`
	Error          string              `json:"error,omitempty"`
}

// FeederTokenStatus holds redacted per-feeder diagnostics for admin display.
type FeederTokenStatus struct {
	Name        string   `json:"name"`
	Mode        string   `json:"mode"` // "http" | "file"
	URL         string   `json:"url,omitempty"`
	HasAPIKey   bool     `json:"hasApiKey"`
	Path        string   `json:"path,omitempty"`
	Enabled     bool     `json:"enabled"`
	Ready       bool     `json:"ready"`
	Stale       bool     `json:"stale"`
	Length      int      `json:"length"`
	Masked      string   `json:"masked,omitempty"`
	LatencyMs   int64    `json:"latencyMs,omitempty"`
	UpdatedAt   int64    `json:"updatedAt,omitempty"`
	UIDs        []string `json:"uids,omitempty"`
	UIDPrefixes []string `json:"uidPrefixes,omitempty"`
	Error       string   `json:"error,omitempty"`
}

type pushedTokenEntry struct {
	Token     string `json:"token"`
	Platform  string `json:"platform,omitempty"`
	UpdatedAt int64  `json:"updatedAt"`
	ExpiresAt int64  `json:"expiresAt,omitempty"`
}

type pushedTokenState struct {
	Global   *pushedTokenEntry            `json:"global,omitempty"`
	Accounts map[string]*pushedTokenEntry `json:"accounts,omitempty"`
}

type fileCacheEntry struct {
	token     string
	mtime     int64
	readAt    time.Time
	loadErr   string
	isDir     bool
	latencyMs int64
}

type seenTokenClaim struct {
	uid    string
	source string
	seenAt time.Time
}

type deviceTokenCache struct {
	mu          sync.Mutex
	statePath   string
	stateLoaded bool
	pushed      pushedTokenState
	files       map[string]fileCacheEntry
	httpEntries map[string]fileCacheEntry
	seenTokens  map[string]seenTokenClaim
	now         func() time.Time
}

func newDeviceTokenCache(dataDir string) *deviceTokenCache {
	sp := ""
	if strings.TrimSpace(dataDir) != "" {
		sp = filepath.Join(dataDir, deviceTokenStateFilename)
	}
	return &deviceTokenCache{
		statePath:   sp,
		files:       make(map[string]fileCacheEntry),
		httpEntries: make(map[string]fileCacheEntry),
		seenTokens:  make(map[string]seenTokenClaim),
		now:         time.Now,
	}
}

func (c *deviceTokenCache) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

func (c *deviceTokenCache) loadStateLocked() {
	if c.stateLoaded {
		return
	}
	c.stateLoaded = true
	if c.pushed.Accounts == nil {
		c.pushed.Accounts = make(map[string]*pushedTokenEntry)
	}
	if c.statePath == "" {
		return
	}
	raw, err := os.ReadFile(c.statePath)
	if err != nil {
		return
	}
	var st pushedTokenState
	if err := json.Unmarshal(raw, &st); err != nil {
		return
	}
	if st.Accounts == nil {
		st.Accounts = make(map[string]*pushedTokenEntry)
	}
	c.pushed = st
}

func (c *deviceTokenCache) persistStateLocked() error {
	if c.statePath == "" {
		return nil
	}
	data, err := json.Marshal(c.pushed)
	if err != nil {
		return err
	}
	return config.AtomicWriteFile(c.statePath, data, 0600)
}

func (c *deviceTokenCache) pruneExpiredLocked(nowUnix int64) bool {
	changed := false
	if c.pushed.Global != nil && c.pushed.Global.ExpiresAt > 0 && c.pushed.Global.ExpiresAt <= nowUnix {
		c.pushed.Global = nil
		changed = true
	}
	for uid, entry := range c.pushed.Accounts {
		if entry == nil || (entry.ExpiresAt > 0 && entry.ExpiresAt <= nowUnix) {
			delete(c.pushed.Accounts, uid)
			changed = true
		}
	}
	return changed
}

func (c *deviceTokenCache) invalidateFiles() {
	c.mu.Lock()
	c.files = make(map[string]fileCacheEntry)
	c.httpEntries = make(map[string]fileCacheEntry)
	c.mu.Unlock()
}

func feederHTTPCacheKey(rawURL, apiKey string, uid string) string {
	return strings.TrimSpace(rawURL) + "\x00" + strings.TrimSpace(apiKey) + "\x00" + strings.TrimSpace(uid)
}

func feederFreshMode() bool {
	for _, name := range []string{"WBP_FEEDER_FRESH", "WBP_FEEDER_NO_CACHE", "CCP_FEEDER_FRESH", "CCP_FEEDER_NO_CACHE"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(name)))
		if v == "1" || v == "true" || v == "yes" || v == "on" {
			return true
		}
	}
	return false
}

func withFreshQuery(rawURL string) string {
	u := strings.TrimSpace(rawURL)
	if u == "" || strings.Contains(u, "fresh=") {
		return u
	}
	if strings.Contains(u, "?") {
		return u + "&fresh=1"
	}
	return u + "?fresh=1"
}

func isAccountDirectLinkURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return strings.Contains(rawURL, "/api/dt/")
	}
	return strings.Contains(u.Path, "/api/dt/")
}

func factoryOverviewURL(rawURL string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", false
	}
	if !strings.Contains(u.Path, "/api/dt/token") {
		return "", false
	}
	ov := url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/api/overview"}
	return ov.String(), true
}

func probeFactoryOverview(ctx context.Context, overviewURL, apiKey string) (latencyMs int64, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(ctx, DeviceTokenHTTPTimeout)
	defer cancel()
	client := &http.Client{}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, overviewURL, nil)
	if err != nil {
		return 0, fmt.Errorf("构造探测请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	key := strings.TrimSpace(apiKey)
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("X-Feeder-Key", key)
	}
	start := time.Now()
	resp, err := client.Do(req)
	latencyMs = time.Since(start).Milliseconds()
	if err != nil {
		return latencyMs, fmt.Errorf("探测失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return latencyMs, fmt.Errorf("HTTP %d（鉴权失败）", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return latencyMs, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return latencyMs, fmt.Errorf("读取探测响应失败: %v", err)
	}
	var obj struct {
		OK    *bool  `json:"ok"`
		Error string `json:"error"`
	}
	if json.Unmarshal(raw, &obj) == nil && obj.OK != nil && !*obj.OK {
		if msg := strings.TrimSpace(obj.Error); msg != "" {
			return latencyMs, errors.New(msg)
		}
		return latencyMs, errors.New("工厂状态异常")
	}
	return latencyMs, nil
}

func withUIDQuery(rawURL, uid string) string {
	u := strings.TrimSpace(rawURL)
	cleanUID := strings.TrimSpace(uid)
	if u == "" || cleanUID == "" {
		return u
	}
	if strings.Contains(u, "uid=") {
		return u
	}
	sep := "?"
	if strings.Contains(u, "?") {
		sep = "&"
	}
	return u + sep + "uid=" + url.QueryEscape(cleanUID)
}

func fetchFeederHTTP(ctx context.Context, rawURL, apiKey, uid string) (token string, updatedAt int64, latencyMs int64, err error) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return "", 0, 0, errors.New("HTTP 地址为空")
	}
	directLink := isAccountDirectLinkURL(u)
	if directLink && strings.TrimSpace(uid) != "" {
		u = withUIDQuery(u, uid)
	} else if !directLink && feederFreshMode() {
		u = withFreshQuery(u)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(ctx, DeviceTokenHTTPTimeout)
	defer cancel()
	client := &http.Client{}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
	if err != nil {
		return "", 0, 0, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json, text/plain, */*")
	key := strings.TrimSpace(apiKey)
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("X-Feeder-Key", key)
	}
	start := time.Now()
	resp, err := client.Do(req)
	latencyMs = time.Since(start).Milliseconds()
	if err != nil {
		return "", 0, latencyMs, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if len(raw) > 0 {
			var obj struct {
				Error string `json:"error"`
			}
			if json.Unmarshal(raw, &obj) == nil {
				if msg := strings.TrimSpace(obj.Error); msg != "" {
					return "", 0, latencyMs, fmt.Errorf("HTTP 429（取票频率超限：%s）", msg)
				}
			}
		}
		return "", 0, latencyMs, errors.New("HTTP 429（取票频率超限，请稍后重试）")
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return "", 0, latencyMs, fmt.Errorf("HTTP %d（鉴权失败、链接已停用或 UID 不匹配）", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", 0, latencyMs, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, DeviceTokenFileReadLimit+1))
	if err != nil {
		return "", 0, latencyMs, fmt.Errorf("读取响应失败: %v", err)
	}
	if len(raw) > DeviceTokenFileReadLimit {
		return "", 0, latencyMs, fmt.Errorf("响应超过 %dKB 上限", DeviceTokenMaxBytes/1024)
	}
	body := strings.TrimSpace(string(raw))
	if body == "" {
		return "", 0, latencyMs, errors.New("响应内容为空")
	}
	if strings.HasPrefix(body, "{") {
		var obj struct {
			Token          string `json:"token"`
			UpdatedAt      int64  `json:"updatedAt"`
			UpdatedAtSnake int64  `json:"updated_at"`
			Data           struct {
				Token          string `json:"token"`
				UpdatedAt      int64  `json:"updatedAt"`
				UpdatedAtSnake int64  `json:"updated_at"`
			} `json:"data"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal(raw, &obj); err != nil {
			return "", 0, latencyMs, errors.New("JSON 响应解析失败")
		}
		cand := strings.TrimSpace(obj.Token)
		if cand == "" {
			cand = strings.TrimSpace(obj.Data.Token)
		}
		if cand == "" {
			if obj.Error != "" {
				return "", 0, latencyMs, errors.New(obj.Error)
			}
			return "", 0, latencyMs, errors.New("JSON 中未找到 token 字段")
		}
		switch {
		case obj.UpdatedAt > 0:
			updatedAt = obj.UpdatedAt
		case obj.UpdatedAtSnake > 0:
			updatedAt = obj.UpdatedAtSnake
		case obj.Data.UpdatedAt > 0:
			updatedAt = obj.Data.UpdatedAt
		case obj.Data.UpdatedAtSnake > 0:
			updatedAt = obj.Data.UpdatedAtSnake
		}
		if updatedAt > 1e12 {
			updatedAt /= 1000
		}
		body = cand
	}
	tok, err := ValidateDeviceToken(body)
	if err != nil {
		return "", 0, latencyMs, err
	}
	return tok, updatedAt, latencyMs, nil
}

func (c *deviceTokenCache) loadFeeder(f config.DeviceTokenFeeder, force bool, cacheOnly bool) fileCacheEntry {
	return c.loadFeederForUID(context.Background(), f, "", force, cacheOnly)
}

func (c *deviceTokenCache) loadFeederForUID(ctx context.Context, f config.DeviceTokenFeeder, uid string, force bool, cacheOnly bool) fileCacheEntry {
	if strings.TrimSpace(f.URL) != "" {
		directLink := isAccountDirectLinkURL(f.URL)
		freshMode := feederFreshMode()
		statusKey := feederHTTPCacheKey(f.URL, f.APIKey, "")
		key := statusKey
		if (freshMode || directLink) && strings.TrimSpace(uid) != "" {
			key = feederHTTPCacheKey(f.URL, f.APIKey, uid)
		}
		if freshMode && !cacheOnly {
			force = true
		}
		now := c.clock()
		nowUnix := now.Unix()
		c.mu.Lock()
		if c.httpEntries == nil {
			c.httpEntries = make(map[string]fileCacheEntry)
		}
		cached, hasCached := c.httpEntries[key]
		c.mu.Unlock()
		cachedFresh := hasCached && cached.token != "" && cached.mtime > 0 && nowUnix-cached.mtime <= DeviceTokenStaleSeconds
		if !force && hasCached && !cached.readAt.IsZero() {
			cacheTTL := DeviceTokenHTTPCacheTTL
			if cached.token == "" {
				cacheTTL = DeviceTokenHTTPErrorCacheTTL
			}
			if now.Sub(cached.readAt) < cacheTTL && (cached.token == "" || cachedFresh) {
				return cached
			}
		}
		if cacheOnly && !force {
			if cachedFresh {
				return cached
			}
			if hasCached && cached.token != "" && cached.mtime > 0 {
				return fileCacheEntry{
					mtime:     cached.mtime,
					readAt:    cached.readAt,
					latencyMs: cached.latencyMs,
					loadErr:   fmt.Sprintf("票据已过期（距签发已 %ds，上限 %ds）", nowUnix-cached.mtime, DeviceTokenStaleSeconds),
				}
			}
			if hasCached {
				return cached
			}
			return fileCacheEntry{loadErr: "待测试 / 尚未拉取"}
		}
		tok, updatedAt, lat, err := fetchFeederHTTP(ctx, f.URL, f.APIKey, uid)
		entry := fileCacheEntry{
			readAt:    now,
			latencyMs: lat,
		}
		if err != nil {
			entry.loadErr = err.Error()
			// Only reuse previous token while its real issuance age stays within DeviceTokenStaleSeconds (6 minutes).
			if cachedFresh {
				entry.token = cached.token
				entry.mtime = cached.mtime
			}
		} else if updatedAt > 0 && nowUnix-updatedAt > DeviceTokenStaleSeconds {
			entry.mtime = updatedAt
			entry.loadErr = fmt.Sprintf("远端票据已过期（距签发已 %ds，上限 %ds）", nowUnix-updatedAt, DeviceTokenStaleSeconds)
		} else {
			entry.token = tok
			if updatedAt > 0 {
				entry.mtime = updatedAt
			} else {
				entry.mtime = nowUnix
			}
		}
		// Do not poison the shared HTTP cache when the caller canceled the request.
		if err != nil && ctx != nil && ctx.Err() != nil {
			if cachedFresh {
				entry.token = cached.token
				entry.mtime = cached.mtime
			}
			return entry
		}
		c.mu.Lock()
		c.httpEntries[key] = entry
		if key != statusKey {
			c.httpEntries[statusKey] = entry
		}
		c.mu.Unlock()
		return entry
	}
	return c.loadPath(f.Path, "", force)
}

// cachedFeederForUIDs reports the most recent bound-account ticket without
// issuing a network request. UID-scoped HTTP feeders reject a bare status
// probe, so refusing to synthesize an empty-UID request avoids false errors.
func (c *deviceTokenCache) cachedFeederForUIDs(f config.DeviceTokenFeeder) fileCacheEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	var latest fileCacheEntry
	for _, uid := range f.UIDs {
		entry, ok := c.httpEntries[feederHTTPCacheKey(f.URL, f.APIKey, uid)]
		if ok && (latest.readAt.IsZero() || entry.readAt.After(latest.readAt)) {
			latest = entry
		}
	}
	if latest.readAt.IsZero() {
		prefix := feederHTTPCacheKey(f.URL, f.APIKey, "")
		for k, entry := range c.httpEntries {
			if strings.HasPrefix(k, prefix) && !entry.readAt.IsZero() && (latest.readAt.IsZero() || entry.readAt.After(latest.readAt)) {
				latest = entry
			}
		}
	}
	if latest.readAt.IsZero() {
		return fileCacheEntry{loadErr: "待测试 / 尚未拉取"}
	}
	return latest
}

func (c *deviceTokenCache) loadPath(path string, uid string, force bool) (entry fileCacheEntry) {
	p := strings.TrimSpace(path)
	if p == "" {
		return fileCacheEntry{}
	}
	cacheKey := p + "\x00" + strings.TrimSpace(uid)
	now := c.clock()
	c.mu.Lock()
	if c.files == nil {
		c.files = make(map[string]fileCacheEntry)
	}
	if !force {
		if cached, ok := c.files[cacheKey]; ok && !cached.readAt.IsZero() && now.Sub(cached.readAt) < DeviceTokenCacheTTL {
			c.mu.Unlock()
			return cached
		}
	}
	c.mu.Unlock()

	info, err := os.Stat(p)
	if err != nil {
		em := err.Error()
		if errors.Is(err, os.ErrNotExist) {
			em = "文件或目录不存在"
		}
		entry = fileCacheEntry{readAt: now, loadErr: em}
	} else if info.IsDir() {
		tok, mt, readErr := readDeviceTokenFromDir(p, uid)
		em := ""
		if readErr != nil {
			tok = ""
			em = readErr.Error()
		}
		entry = fileCacheEntry{token: tok, mtime: mt, readAt: now, loadErr: em, isDir: true}
	} else if info.Mode().IsRegular() {
		tok, mt, readErr := readDeviceTokenFile(p)
		em := ""
		if readErr != nil {
			tok = ""
			em = readErr.Error()
		}
		entry = fileCacheEntry{token: tok, mtime: mt, readAt: now, loadErr: em, isDir: false}
	} else {
		entry = fileCacheEntry{readAt: now, loadErr: "路径既不是普通文件也不是目录"}
	}

	c.mu.Lock()
	if c.files == nil {
		c.files = make(map[string]fileCacheEntry)
	}
	c.files[cacheKey] = entry
	c.mu.Unlock()
	return entry
}

func readDeviceTokenFromDir(dir, uid string) (string, int64, error) {
	u := strings.TrimSpace(uid)
	if u == "" {
		cand := filepath.Join(dir, "default.txt")
		if _, err := os.Stat(cand); err == nil {
			return readDeviceTokenFile(cand)
		}
		return "", 0, errors.New("按号目录未找到 default.txt")
	}
	if !safeTokenFileUIDRe.MatchString(u) {
		return "", 0, errors.New("账号 UID 包含非法路径字符")
	}
	candidates := []string{
		filepath.Join(dir, u+".txt"),
		filepath.Join(dir, u),
	}
	for _, cand := range candidates {
		info, err := os.Stat(cand)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		return readDeviceTokenFile(cand)
	}
	// Missing per-account file in directory mode must NOT fall back to global.
	return "", 0, errors.New("按号目录未找到该账号令牌")
}

// ValidateDeviceToken enforces single-line visible ASCII (0x21..0x7e) up to 128 KiB.
func ValidateDeviceToken(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("令牌内容为空")
	}
	if strings.ContainsAny(trimmed, "\r\n") {
		return "", errors.New("令牌须为单行纯文本")
	}
	if len(trimmed) > DeviceTokenMaxBytes {
		return "", fmt.Errorf("令牌超过 %dKB 上限 (%dB)", DeviceTokenMaxBytes/1024, len(trimmed))
	}
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if c < 0x21 || c > 0x7e {
			return "", errors.New("令牌仅允许可见 ASCII 字符")
		}
	}
	return trimmed, nil
}

func normalizeTokenPlatform(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "darwin", "macos", "mac":
		return "macos"
	case "win32", "windows", "win":
		return "windows"
	default:
		return "windows"
	}
}

func readDeviceTokenFile(path string) (string, int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", 0, errors.New("文件不存在")
		}
		return "", 0, err
	}
	if !info.Mode().IsRegular() {
		return "", 0, errors.New("路径不是普通文件")
	}
	mtime := info.ModTime().Unix()
	if info.Size() == 0 {
		return "", mtime, errors.New("文件内容为空")
	}
	if info.Size() > DeviceTokenFileReadLimit {
		return "", mtime, fmt.Errorf("文件超过 %dKB 上限", DeviceTokenMaxBytes/1024)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", mtime, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, DeviceTokenFileReadLimit+1))
	if err != nil {
		return "", mtime, err
	}
	if len(raw) > DeviceTokenFileReadLimit {
		return "", mtime, fmt.Errorf("文件超过 %dKB 上限", DeviceTokenMaxBytes/1024)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return "", mtime, errors.New("文件内容为空")
	}
	tok, err := ValidateDeviceToken(trimmed)
	if err != nil {
		return "", mtime, err
	}
	return tok, mtime, nil
}

func maskDeviceToken(tok string) string {
	s := strings.TrimSpace(tok)
	if s == "" {
		return ""
	}
	if len(s) <= 10 {
		return "***"
	}
	return s[:6] + "…" + s[len(s)-4:]
}

func (p *Pool) ensureDeviceTokenCache() *deviceTokenCache {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.devTok == nil {
		dataDir := filepath.Dir(p.dir)
		p.devTok = newDeviceTokenCache(dataDir)
	}
	return p.devTok
}

// DeviceTokenFingerprint returns a redacted diagnostic fingerprint (length + sha256 prefix)
// so logs can confirm whether a token changed without ever exposing its secret value.
func DeviceTokenFingerprint(tok string) string {
	trimmed := strings.TrimSpace(tok)
	if trimmed == "" {
		return "none"
	}
	sum := sha256.Sum256([]byte(trimmed))
	return fmt.Sprintf("len=%d sha8=%s", len(trimmed), hex.EncodeToString(sum[:4]))
}

func isIsolatedDeviceTokenSource(src string) bool {
	return src == "pushed_account" || src == "own_token" || strings.HasPrefix(src, "feeder:")
}

// CheckDeviceTokenCollision verifies that an isolated X-Device-Token (from a feeder,
// per-account push, or account own token) was not recently used by a different UID.
// Global fallback modes (pushed_global / file_token) are intentionally exempt.
func (p *Pool) CheckDeviceTokenCollision(uid, tok, src string) error {
	cleanUID := strings.TrimSpace(uid)
	cleanTok := strings.TrimSpace(tok)
	if cleanUID == "" || cleanTok == "" || !isIsolatedDeviceTokenSource(src) {
		return nil
	}
	sum := sha256.Sum256([]byte(cleanTok))
	fullHash := hex.EncodeToString(sum[:])
	sha8 := fullHash[:8]

	cache := p.ensureDeviceTokenCache()
	now := cache.clock()

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.seenTokens == nil {
		cache.seenTokens = make(map[string]seenTokenClaim)
	}
	for k, v := range cache.seenTokens {
		if now.Sub(v.seenAt) > DeviceTokenCollisionWindow {
			delete(cache.seenTokens, k)
		}
	}
	if prev, ok := cache.seenTokens[fullHash]; ok && prev.uid != cleanUID {
		return fmt.Errorf("%w (uid=%s src=%s 与 uid=%s src=%s 撞车 sha8=%s)", ErrDeviceTokenCollision, cleanUID, src, prev.uid, prev.source, sha8)
	}
	cache.seenTokens[fullHash] = seenTokenClaim{
		uid:    cleanUID,
		source: src,
		seenAt: now,
	}
	return nil
}

// ResolveDeviceToken resolves the effective X-Device-Token for an account.
// Returns (token, source).
func (p *Pool) ResolveDeviceToken(a *Account) (string, string) {
	tok, src, _ := p.ResolveDeviceTokenWithPlatform(a)
	return tok, src
}

// ResolveDeviceTokenWithPlatform resolves the effective X-Device-Token and its
// issuing platform ("windows" / "macos") using the 5-layer precedence:
//  1. Per-account HTTP push (pushed_account)
//  2. deviceTokenFile (dir mode: <dir>/<uid>.txt without global fallback; file mode: single file)
//  3. Global HTTP push (pushed_global; skipped when dir mode is active for a known uid)
//  4. Account own DeviceToken (own_token)
//  5. None
//
// Realm gate: enabled for CN by default; shared layers disabled for Intl unless deviceTokenIntl is true.
func (p *Pool) ResolveDeviceTokenWithPlatform(a *Account) (token string, source string, platform string) {
	return p.ResolveDeviceTokenWithPlatformContext(context.Background(), a)
}

// ResolveDeviceTokenWithPlatformContext resolves the effective X-Device-Token
// and issuing platform while respecting ctx cancellation for HTTP feeder calls.
func (p *Pool) ResolveDeviceTokenWithPlatformContext(ctx context.Context, a *Account) (token string, source string, platform string) {
	return p.resolveDeviceTokenWithPlatform(ctx, a, false)
}

// ResolveDeviceTokenCached resolves the effective X-Device-Token strictly from
// in-memory/local caches without issuing outbound HTTP feeder requests.
// Intended for read-only admin views/polling so opening the dashboard cannot
// hammer upstream /api/dt/ rate limits.
func (p *Pool) ResolveDeviceTokenCached(a *Account) (token string, source string, platform string) {
	return p.resolveDeviceTokenWithPlatform(context.Background(), a, true)
}

func (p *Pool) resolveDeviceTokenWithPlatform(ctx context.Context, a *Account, cacheOnly bool) (token string, source string, platform string) {
	if a == nil {
		return "", "none", ""
	}
	own := ""
	if v, err := ValidateDeviceToken(a.DeviceToken); err == nil {
		own = v
	}
	cfg := p.cfg.Snapshot()
	realmAllowed := !strings.EqualFold(strings.TrimSpace(a.Realm), "intl") || cfg.DeviceTokenIntl

	if realmAllowed {
		cache := p.ensureDeviceTokenCache()
		nowUnix := cache.clock().Unix()
		uid := strings.TrimSpace(a.UID)

		// 1. Per-account HTTP push
		cache.mu.Lock()
		cache.loadStateLocked()
		cache.pruneExpiredLocked(nowUnix)
		if uid != "" {
			if ent, ok := cache.pushed.Accounts[uid]; ok && ent != nil && ent.Token != "" {
				plat := normalizeTokenPlatform(ent.Platform)
				tok := ent.Token
				cache.mu.Unlock()
				return tok, "pushed_account", plat
			}
		}
		var globalPush *pushedTokenEntry
		if cache.pushed.Global != nil && cache.pushed.Global.Token != "" {
			cp := *cache.pushed.Global
			globalPush = &cp
		}
		hasPerAccountPush := len(cache.pushed.Accounts) > 0
		cache.mu.Unlock()

		// 2a. Explicit feeder assignment (uids / longest uidPrefixes) beats single-file fallback.
		if tok, src, ok := cache.resolveExplicitFeederToken(ctx, cfg, uid, cacheOnly); ok {
			return tok, src, "windows"
		}

		// 2b. deviceTokenFile (single file or per-account dir)
		dtPath := strings.TrimSpace(cfg.DeviceTokenFile)
		dirMode := false
		if dtPath != "" {
			fe := cache.loadPath(dtPath, uid, false)
			dirMode = fe.isDir
			if fe.token != "" {
				return fe.token, "file_token", "windows"
			}
			// Directory mode strictly avoids falling back to global for known uid.
			if dirMode && uid != "" {
				if own != "" {
					return own, "own_token", ""
				}
				return "", "none", ""
			}
		}

		// 2c. Default feeder fallback (defaultFeeder or name "default")
		if tok, src, ok := cache.resolveDefaultFeederToken(ctx, cfg, uid, cacheOnly); ok {
			return tok, src, "windows"
		}

		// 3. Global HTTP push
		if globalPush != nil {
			return globalPush.Token, "pushed_global", normalizeTokenPlatform(globalPush.Platform)
		}

		// If per-account pushes exist without a global push, do not cross-contaminate known uid.
		if hasPerAccountPush && uid != "" {
			if own != "" {
				return own, "own_token", ""
			}
			return "", "none", ""
		}
	}

	// 4. Account own token
	if own != "" {
		return own, "own_token", ""
	}
	return "", "none", ""
}

func feederEnabled(f config.DeviceTokenFeeder) bool {
	if f.Enabled == nil {
		return true
	}
	return *f.Enabled
}

// resolveExplicitFeederToken matches exact UIDs across all enabled feeders first,
// then longest matching UID prefix. Strictly keeps an account pinned to its bound
// feeder: if that feeder is unavailable, returns an empty token instead of drifting
// to defaultFeeder or another host (which risks 12153 session revocation).
func (c *deviceTokenCache) resolveExplicitFeederToken(ctx context.Context, cfg config.Config, uid string, cacheOnly bool) (string, string, bool) {
	cleanUID := strings.TrimSpace(uid)
	if len(cfg.DeviceTokenFeeders) == 0 || cleanUID == "" {
		return "", "", false
	}
	var matched *config.DeviceTokenFeeder
	for i := range cfg.DeviceTokenFeeders {
		f := &cfg.DeviceTokenFeeders[i]
		if !feederEnabled(*f) {
			continue
		}
		for _, u := range f.UIDs {
			if u == cleanUID {
				matched = f
				break
			}
		}
		if matched != nil {
			break
		}
	}
	if matched == nil {
		bestLen := -1
		for i := range cfg.DeviceTokenFeeders {
			f := &cfg.DeviceTokenFeeders[i]
			if !feederEnabled(*f) {
				continue
			}
			for _, pfx := range f.UIDPrefixes {
				if pfx != "" && strings.HasPrefix(cleanUID, pfx) && len(pfx) > bestLen {
					bestLen = len(pfx)
					matched = f
				}
			}
		}
	}
	if matched == nil {
		return "", "", false
	}
	fe := c.loadFeederForUID(ctx, *matched, cleanUID, false, cacheOnly)
	if fe.token != "" {
		return fe.token, "feeder:" + matched.Name, true
	}
	return "", "feeder_unavailable:" + matched.Name, true
}

// resolveDefaultFeederToken reads the configured defaultFeeder ("" -> "default").
func (c *deviceTokenCache) resolveDefaultFeederToken(ctx context.Context, cfg config.Config, uid string, cacheOnly bool) (string, string, bool) {
	if len(cfg.DeviceTokenFeeders) == 0 {
		return "", "", false
	}
	defaultName := strings.TrimSpace(cfg.DefaultFeeder)
	if defaultName == "" {
		defaultName = "default"
	}
	for _, f := range cfg.DeviceTokenFeeders {
		if !feederEnabled(f) || f.Name != defaultName {
			continue
		}
		fe := c.loadFeederForUID(ctx, f, uid, false, cacheOnly)
		if fe.token != "" {
			return fe.token, "feeder:" + f.Name, true
		}
	}
	return "", "", false
}

// PushDeviceToken validates and persists a global or per-account X-Device-Token.
func (p *Pool) PushDeviceToken(uid string, rawToken string, ttlSeconds int, platform string) (DeviceTokenStatus, error) {
	tok, err := ValidateDeviceToken(rawToken)
	if err != nil {
		return DeviceTokenStatus{}, err
	}
	if ttlSeconds < 0 || ttlSeconds > DeviceTokenMaxTTLSeconds {
		return DeviceTokenStatus{}, fmt.Errorf("ttl_seconds 范围须在 0..%d 之间", DeviceTokenMaxTTLSeconds)
	}
	cleanUID := strings.TrimSpace(uid)
	if cleanUID != "" && !safeTokenFileUIDRe.MatchString(cleanUID) {
		return DeviceTokenStatus{}, errors.New("账号 UID 格式非法")
	}
	plat := normalizeTokenPlatform(platform)

	cache := p.ensureDeviceTokenCache()
	nowUnix := cache.clock().Unix()
	var exp int64
	if ttlSeconds > 0 {
		exp = nowUnix + int64(ttlSeconds)
	}
	entry := &pushedTokenEntry{
		Token:     tok,
		Platform:  plat,
		UpdatedAt: nowUnix,
		ExpiresAt: exp,
	}

	cache.mu.Lock()
	cache.loadStateLocked()
	cache.pruneExpiredLocked(nowUnix)
	if cleanUID == "" {
		cache.pushed.Global = entry
	} else {
		if _, exists := cache.pushed.Accounts[cleanUID]; !exists && len(cache.pushed.Accounts) >= DeviceTokenMaxPushedAccounts {
			cache.mu.Unlock()
			return DeviceTokenStatus{}, fmt.Errorf("按号推送数量已达上限 (%d)", DeviceTokenMaxPushedAccounts)
		}
		cache.pushed.Accounts[cleanUID] = entry
	}
	persistErr := cache.persistStateLocked()
	cache.mu.Unlock()
	if persistErr != nil {
		return DeviceTokenStatus{}, persistErr
	}
	return p.DeviceTokenStatus(), nil
}

// ClearDeviceToken removes the global push, a single account push, or all pushes.
func (p *Pool) ClearDeviceToken(uid string, clearAll bool) DeviceTokenStatus {
	cache := p.ensureDeviceTokenCache()
	cleanUID := strings.TrimSpace(uid)
	cache.mu.Lock()
	cache.loadStateLocked()
	changed := false
	if clearAll {
		if cache.pushed.Global != nil || len(cache.pushed.Accounts) > 0 {
			cache.pushed.Global = nil
			cache.pushed.Accounts = make(map[string]*pushedTokenEntry)
			changed = true
		}
	} else if cleanUID != "" {
		if _, ok := cache.pushed.Accounts[cleanUID]; ok {
			delete(cache.pushed.Accounts, cleanUID)
			changed = true
		}
	} else if cache.pushed.Global != nil {
		cache.pushed.Global = nil
		changed = true
	}
	if changed {
		_ = cache.persistStateLocked()
	}
	cache.mu.Unlock()
	return p.DeviceTokenStatus()
}

func (p *Pool) removePushedToken(uid string) {
	u := strings.TrimSpace(uid)
	if u == "" || p.devTok == nil {
		return
	}
	p.devTok.mu.Lock()
	p.devTok.loadStateLocked()
	if _, ok := p.devTok.pushed.Accounts[u]; ok {
		delete(p.devTok.pushed.Accounts, u)
		_ = p.devTok.persistStateLocked()
	}
	p.devTok.mu.Unlock()
}

func (p *Pool) buildDeviceTokenStatus(forceFile bool) DeviceTokenStatus {
	cfg := p.cfg.Snapshot()
	path := strings.TrimSpace(cfg.DeviceTokenFile)
	cache := p.ensureDeviceTokenCache()
	nowUnix := cache.clock().Unix()

	cache.mu.Lock()
	cache.loadStateLocked()
	pruned := cache.pruneExpiredLocked(nowUnix)
	if pruned {
		_ = cache.persistStateLocked()
	}
	pushedCount := len(cache.pushed.Accounts)
	var globalPush *pushedTokenEntry
	if cache.pushed.Global != nil && cache.pushed.Global.Token != "" {
		cp := *cache.pushed.Global
		globalPush = &cp
	}
	cache.mu.Unlock()

	var feederStatuses []FeederTokenStatus
	readyFeeder := (*FeederTokenStatus)(nil)
	for _, f := range cfg.DeviceTokenFeeders {
		en := feederEnabled(f)
		mode := "file"
		if strings.TrimSpace(f.URL) != "" {
			mode = "http"
		}
		fs := FeederTokenStatus{
			Name:        f.Name,
			Mode:        mode,
			URL:         f.URL,
			HasAPIKey:   strings.TrimSpace(f.APIKey) != "",
			Path:        f.Path,
			Enabled:     en,
			UIDs:        f.UIDs,
			UIDPrefixes: f.UIDPrefixes,
		}
		if en && (strings.TrimSpace(f.URL) != "" || strings.TrimSpace(f.Path) != "") {
			var ffe fileCacheEntry
			if mode == "http" && isAccountDirectLinkURL(f.URL) {
				ffe = cache.cachedFeederForUIDs(f)
			} else {
				ffe = cache.loadFeeder(f, forceFile, mode == "http" && !forceFile)
			}
			fs.UpdatedAt = ffe.mtime
			fs.LatencyMs = ffe.latencyMs
			fs.Error = ffe.loadErr
			if ffe.token != "" {
				fs.Ready = true
				fs.Length = len(ffe.token)
				fs.Masked = maskDeviceToken(ffe.token)
				fs.Stale = ffe.mtime > 0 && nowUnix-ffe.mtime > DeviceTokenStaleSeconds
				if mode == "http" && ffe.loadErr != "" {
					fs.Error = ffe.loadErr
				} else {
					fs.Error = ""
				}
				if readyFeeder == nil {
					cp := fs
					readyFeeder = &cp
				}
			}
		}
		feederStatuses = append(feederStatuses, fs)
	}

	defaultFeederName := strings.TrimSpace(cfg.DefaultFeeder)
	if defaultFeederName == "" && len(feederStatuses) > 0 {
		defaultFeederName = "default"
	}

	st := DeviceTokenStatus{
		Path:           path,
		Intl:           cfg.DeviceTokenIntl,
		Configured:     path != "" || globalPush != nil || pushedCount > 0 || len(feederStatuses) > 0,
		Mode:           "none",
		Source:         "none",
		PushedAccounts: pushedCount,
		Feeders:        feederStatuses,
		DefaultFeeder:  defaultFeederName,
		TTLSeconds:     int(DeviceTokenCacheTTL.Seconds()),
	}

	var fe fileCacheEntry
	if path != "" {
		fe = cache.loadPath(path, "", forceFile)
		st.LoadedAt = fe.readAt.Unix()
		st.UpdatedAt = fe.mtime
		st.Error = fe.loadErr
	}

	switch {
	case path != "" && fe.isDir:
		st.Mode = "dir"
		if fe.token != "" {
			st.Loaded = true
			st.Ready = true
			st.Source = "dir"
			st.Platform = "windows"
			st.Length = len(fe.token)
			st.Masked = maskDeviceToken(fe.token)
			st.Stale = fe.mtime > 0 && nowUnix-fe.mtime > DeviceTokenStaleSeconds
			st.Error = ""
		} else if pushedCount > 0 {
			st.Mode = "push_accounts"
			st.Loaded = true
			st.Ready = true
			st.Source = "pushed_account"
			st.Error = ""
		}
	case path != "" && fe.token != "":
		st.Mode = "file"
		st.Loaded = true
		st.Ready = true
		st.Source = "file_token"
		st.Platform = "windows"
		st.Length = len(fe.token)
		st.Masked = maskDeviceToken(fe.token)
		st.Stale = fe.mtime > 0 && nowUnix-fe.mtime > DeviceTokenStaleSeconds
		st.Error = ""
	case globalPush != nil:
		st.Mode = "push_global"
		st.Loaded = true
		st.Ready = true
		st.Source = "pushed_global"
		st.Platform = normalizeTokenPlatform(globalPush.Platform)
		st.Length = len(globalPush.Token)
		st.Masked = maskDeviceToken(globalPush.Token)
		st.UpdatedAt = globalPush.UpdatedAt
		st.ExpiresAt = globalPush.ExpiresAt
		st.Stale = (globalPush.ExpiresAt > 0 && globalPush.ExpiresAt <= nowUnix) ||
			(globalPush.UpdatedAt > 0 && nowUnix-globalPush.UpdatedAt > DeviceTokenStaleSeconds)
		st.Error = ""
	case pushedCount > 0:
		st.Mode = "push_accounts"
		st.Loaded = true
		st.Ready = true
		st.Source = "pushed_account"
		st.Error = ""
	case readyFeeder != nil:
		st.Mode = "feeder"
		st.Loaded = true
		st.Ready = true
		st.Source = "feeder:" + readyFeeder.Name
		st.Platform = "windows"
		st.Length = readyFeeder.Length
		st.Masked = readyFeeder.Masked
		st.UpdatedAt = readyFeeder.UpdatedAt
		st.Stale = readyFeeder.Stale
		st.Error = ""
	case path != "":
		st.Mode = "file"
	case len(feederStatuses) > 0:
		st.Mode = "feeder"
		for _, fs := range feederStatuses {
			if fs.Enabled && fs.Error != "" {
				st.Error = fs.Name + ": " + fs.Error
				break
			}
		}
	}

	return st
}

// DeviceTokenStatus returns redacted diagnostics for all configured X-Device-Token sources.
func (p *Pool) DeviceTokenStatus() DeviceTokenStatus {
	return p.buildDeviceTokenStatus(false)
}

// ReloadDeviceToken clears file/HTTP caches, prunes expired pushes, and re-reads all active sources immediately.
func (p *Pool) ReloadDeviceToken() DeviceTokenStatus {
	cache := p.ensureDeviceTokenCache()
	cache.invalidateFiles()
	return p.buildDeviceTokenStatus(true)
}

// TestFeeder probes a single saved feeder by name (or an ad-hoc spec) without returning raw token.
func (p *Pool) TestFeeder(spec config.DeviceTokenFeeder) FeederTokenStatus {
	cache := p.ensureDeviceTokenCache()
	mode := "file"
	if strings.TrimSpace(spec.URL) != "" {
		mode = "http"
	}
	var fe fileCacheEntry
	if mode == "http" && isAccountDirectLinkURL(spec.URL) {
		if len(spec.UIDs) > 0 {
			fe = cache.loadFeederForUID(context.Background(), spec, spec.UIDs[0], true, false)
		} else if overviewURL, ok := factoryOverviewURL(spec.URL); ok {
			lat, err := probeFactoryOverview(context.Background(), overviewURL, spec.APIKey)
			fs := FeederTokenStatus{
				Name:        spec.Name,
				Mode:        mode,
				URL:         spec.URL,
				HasAPIKey:   strings.TrimSpace(spec.APIKey) != "",
				Path:        spec.Path,
				Enabled:     feederEnabled(spec),
				UIDs:        spec.UIDs,
				UIDPrefixes: spec.UIDPrefixes,
				LatencyMs:   lat,
			}
			if err != nil {
				fs.Error = err.Error()
			} else {
				fs.Ready = true
				fs.Masked = "factory"
			}
			return fs
		} else {
			return FeederTokenStatus{
				Name:        spec.Name,
				Mode:        mode,
				URL:         spec.URL,
				HasAPIKey:   strings.TrimSpace(spec.APIKey) != "",
				Path:        spec.Path,
				Enabled:     feederEnabled(spec),
				UIDs:        spec.UIDs,
				UIDPrefixes: spec.UIDPrefixes,
				Error:       "暂未绑定账号，无法直接测活",
			}
		}
	} else {
		fe = cache.loadFeeder(spec, true, false)
	}
	nowUnix := cache.clock().Unix()
	fs := FeederTokenStatus{
		Name:        spec.Name,
		Mode:        mode,
		URL:         spec.URL,
		HasAPIKey:   strings.TrimSpace(spec.APIKey) != "",
		Path:        spec.Path,
		Enabled:     feederEnabled(spec),
		UIDs:        spec.UIDs,
		UIDPrefixes: spec.UIDPrefixes,
		UpdatedAt:   fe.mtime,
		LatencyMs:   fe.latencyMs,
		Error:       fe.loadErr,
	}
	if fe.token != "" && fe.loadErr == "" {
		fs.Ready = true
		fs.Length = len(fe.token)
		fs.Masked = maskDeviceToken(fe.token)
		fs.Stale = fe.mtime > 0 && nowUnix-fe.mtime > DeviceTokenStaleSeconds
	}
	return fs
}
