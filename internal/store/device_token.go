package store

import (
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"codebuddy-cli-proxy/internal/protocol"
)

const (
	DeviceTokenCacheTTL = 60 * time.Second
	DeviceTokenMaxBytes = 1024
)

// DeviceTokenStatus holds redacted diagnostics for the global X-Device-Token file.
// The raw token never leaves memory or appears in API responses.
type DeviceTokenStatus struct {
	Path       string `json:"path"`
	Intl       bool   `json:"intl"`
	Configured bool   `json:"configured"`
	Loaded     bool   `json:"loaded"`
	Length     int    `json:"length"`
	Masked     string `json:"masked,omitempty"`
	UpdatedAt  int64  `json:"updatedAt,omitempty"`
	LoadedAt   int64  `json:"loadedAt,omitempty"`
	TTLSeconds int    `json:"ttlSeconds"`
	Error      string `json:"error,omitempty"`
}

type deviceTokenCache struct {
	mu      sync.Mutex
	path    string
	token   string
	mtime   int64
	readAt  time.Time
	loadErr string
	now     func() time.Time
}

func newDeviceTokenCache() *deviceTokenCache {
	return &deviceTokenCache{now: time.Now}
}

func (c *deviceTokenCache) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

func (c *deviceTokenCache) invalidate() {
	c.mu.Lock()
	c.path = ""
	c.token = ""
	c.mtime = 0
	c.readAt = time.Time{}
	c.loadErr = ""
	c.mu.Unlock()
}

func (c *deviceTokenCache) load(path string, force bool) (token string, mtime int64, loadedAt int64, errMsg string) {
	p := strings.TrimSpace(path)
	if p == "" {
		return "", 0, 0, ""
	}
	now := c.clock()
	c.mu.Lock()
	if !force && c.path == p && !c.readAt.IsZero() && now.Sub(c.readAt) < DeviceTokenCacheTTL {
		tok, mt, la, em := c.token, c.mtime, c.readAt.Unix(), c.loadErr
		c.mu.Unlock()
		return tok, mt, la, em
	}
	c.mu.Unlock()

	tok, mt, err := readDeviceTokenFile(p)
	em := ""
	if err != nil {
		tok = ""
		em = err.Error()
	}

	c.mu.Lock()
	c.path = p
	c.token = tok
	c.mtime = mt
	c.readAt = now
	c.loadErr = em
	c.mu.Unlock()
	return tok, mt, now.Unix(), em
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
	if info.Size() > DeviceTokenMaxBytes {
		return "", mtime, errors.New("文件超过 1KB 上限")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", mtime, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, DeviceTokenMaxBytes+1))
	if err != nil {
		return "", mtime, err
	}
	if len(raw) > DeviceTokenMaxBytes {
		return "", mtime, errors.New("文件超过 1KB 上限")
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return "", mtime, errors.New("文件内容为空")
	}
	if strings.ContainsAny(trimmed, "\r\n") {
		return "", mtime, errors.New("须为单行纯文本")
	}
	tok := protocol.SanitizeHeader(trimmed)
	if tok == "" {
		return "", mtime, errors.New("文件内容无有效字符")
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
		p.devTok = newDeviceTokenCache()
	}
	return p.devTok
}

// ResolveDeviceToken resolves the effective X-Device-Token for an account:
//   - Realm gate: enabled for CN by default; disabled for Intl unless deviceTokenIntl is true.
//   - Precedence: live non-empty deviceTokenFile (60s TTL) > per-account DeviceToken.
//
// Returns (token, source) where source is "file_token", "own_token", or "none".
func (p *Pool) ResolveDeviceToken(a *Account) (string, string) {
	if a == nil {
		return "", "none"
	}
	own := protocol.SanitizeHeader(a.DeviceToken)
	cfg := p.cfg.Snapshot()
	realmAllowed := !strings.EqualFold(strings.TrimSpace(a.Realm), "intl") || cfg.DeviceTokenIntl
	if realmAllowed && strings.TrimSpace(cfg.DeviceTokenFile) != "" {
		tok, _, _, _ := p.ensureDeviceTokenCache().load(cfg.DeviceTokenFile, false)
		if tok != "" {
			return tok, "file_token"
		}
	}
	if own != "" {
		return own, "own_token"
	}
	return "", "none"
}

// DeviceTokenStatus returns redacted diagnostics for the configured deviceTokenFile.
func (p *Pool) DeviceTokenStatus() DeviceTokenStatus {
	cfg := p.cfg.Snapshot()
	path := strings.TrimSpace(cfg.DeviceTokenFile)
	st := DeviceTokenStatus{
		Path:       path,
		Intl:       cfg.DeviceTokenIntl,
		Configured: path != "",
		TTLSeconds: int(DeviceTokenCacheTTL.Seconds()),
	}
	if path == "" {
		return st
	}
	tok, mtime, loadedAt, errMsg := p.ensureDeviceTokenCache().load(path, false)
	st.UpdatedAt = mtime
	st.LoadedAt = loadedAt
	st.Error = errMsg
	if tok != "" {
		st.Loaded = true
		st.Length = len(tok)
		st.Masked = maskDeviceToken(tok)
	}
	return st
}

// ReloadDeviceToken clears the in-memory cache and re-reads deviceTokenFile immediately.
func (p *Pool) ReloadDeviceToken() DeviceTokenStatus {
	cache := p.ensureDeviceTokenCache()
	cache.invalidate()
	cfg := p.cfg.Snapshot()
	path := strings.TrimSpace(cfg.DeviceTokenFile)
	st := DeviceTokenStatus{
		Path:       path,
		Intl:       cfg.DeviceTokenIntl,
		Configured: path != "",
		TTLSeconds: int(DeviceTokenCacheTTL.Seconds()),
	}
	if path == "" {
		return st
	}
	tok, mtime, loadedAt, errMsg := cache.load(path, true)
	st.UpdatedAt = mtime
	st.LoadedAt = loadedAt
	st.Error = errMsg
	if tok != "" {
		st.Loaded = true
		st.Length = len(tok)
		st.Masked = maskDeviceToken(tok)
	}
	return st
}
