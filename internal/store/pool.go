package store

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"workbuddy2api-pure/internal/config"
	"workbuddy2api-pure/internal/protocol"
	"workbuddy2api-pure/internal/proxy"
)

var (
	ErrNoAccount       = errors.New("当前没有可用账号")
	ErrAllBusy         = errors.New("当前账号正忙，并发槽位已满")
	ErrQueueFull       = errors.New("请求排队已满，请稍后重试")
	ErrQueueTimeout    = errors.New("等待账号空闲超时，请稍后重试")
	ErrPoolHold        = errors.New("该区域因命中 11140 风控暂停派发")
	ErrAccountBanned   = errors.New("账号已被上游封禁 (11140)")
	ErrRevoked         = errors.New("refresh token 已被上游吊销")
	ErrCreditsCooldown = errors.New("单号余额查询冷却中，避免高频调用非 CLI 计费接口")
	ErrSwitchCooldown  = errors.New("单号独占模式下正在切号冷却，避免同 IP 秒级切换账号")

	creditsProbeCooldown = 10 * time.Minute

	revokedRe      = regexp.MustCompile(`(?i)\brefresh[ _]token[ _]revoked\b`)
	code12153Re    = regexp.MustCompile(`\b12153\b`)
	code11140Re    = regexp.MustCompile(`"code"\s*:\s*"?(?:11140|11142|17271|17272|17273|17274|17275|17276)"?`)
	code6021Re     = regexp.MustCompile(`"code"\s*:\s*"?6021"?`)
	code6004Re     = regexp.MustCompile(`"code"\s*:\s*"?6004"?`)
	codeNumRe      = regexp.MustCompile(`"code"\s*:\s*"?(\d{1,6})"?`)
	resetWallRe    = regexp.MustCompile(`(?i)(?:reset at|将在)\s*(\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2})`)
	resetWallTZRe  = regexp.MustCompile(`(?i)(\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2})\s*UTC[+-]\d{1,2}`)
	resetOffsetRe  = regexp.MustCompile(`(?i)UTC([+-]\d{1,2})(?::?(\d{2}))?`)
	unicodeEscRe   = regexp.MustCompile(`\\u([0-9a-fA-F]{4})`)
	retryAfterRe   = regexp.MustCompile(`(?i)"retry_after"\s*:\s*"?(\d+)"?`)
	rateLimitMaxTS = int64(4102444800) // 2100-01-01T00:00:00Z
)

type runtimeState struct {
	mu                   sync.Mutex
	refreshMu            sync.Mutex
	client               *http.Client
	clientProxyURL       string
	inflight             int
	balanceUntil         int64
	lastCreditsAt        int64
	lastSuccessAt        int64
	lastErrorAt          int64
	lastPersistAt        int64
	nextHeartbeat        int64
	configFetchedAt      int64
	nextConfigFetch      int64
	hbFailures           int
	hbInFlight           bool
	modelCooldowns       map[string]int64
	modelCooldownMeta    map[string]ModelCooldownView
	modelCooldownStrikes map[string]int
	lastError            string
}

type slotWaiter struct {
	ch chan struct{}
}

type Pool struct {
	mu           sync.RWMutex
	dir          string
	cfg          *config.Manager
	bridge       *proxy.NodeBridge
	devTok       *deviceTokenCache
	accounts     map[string]*Account
	runtime      map[string]*runtimeState
	affinity     map[string]string
	activeUID    map[string]string
	lastSwitchAt map[string]int64
	holdUntil    map[string]int64
	cursor       int

	waitMu    sync.Mutex
	waiters   map[string][]*slotWaiter
	slotEpoch map[string]uint64
}

func NewPool(dataDir string, cfg *config.Manager) (*Pool, error) {
	acctDir := filepath.Join(dataDir, "accounts")
	if err := os.MkdirAll(acctDir, 0700); err != nil {
		return nil, err
	}
	protocol.LoadModelsCache(filepath.Join(dataDir, "models-cache.json"))
	p := &Pool{
		dir:          acctDir,
		cfg:          cfg,
		accounts:     make(map[string]*Account),
		runtime:      make(map[string]*runtimeState),
		affinity:     make(map[string]string),
		activeUID:    make(map[string]string),
		lastSwitchAt: make(map[string]int64),
		holdUntil:    make(map[string]int64),
		waiters:      make(map[string][]*slotWaiter),
		slotEpoch:    make(map[string]uint64),
	}
	if err := p.loadAll(); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Pool) loadAll() error {
	entries, err := os.ReadDir(p.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(p.dir, entry.Name()))
		if err != nil {
			continue
		}
		var a Account
		if err := json.Unmarshal(raw, &a); err != nil || a.UID == "" || a.AccessToken == "" {
			continue
		}
		if a.ClientVersion == "" {
			a.ClientVersion = protocol.CLIVersion
		}
		a.ClientPlatform = protocol.NormalizePlatform(fallbackStr(a.ClientPlatform, a.OS))
		if a.OS == "" {
			a.OS = a.ClientPlatform
		}
		a.Arch = protocol.StainlessArch(a.Arch)
		if a.ClientProduct == "" {
			a.ClientProduct = protocol.ClientProduct
		}
		if a.AuthRefreshSource == "" {
			a.AuthRefreshSource = "plugin"
		}
		if a.Domain == "" {
			a.Domain = protocol.DefaultDomain(a.Realm)
		}
		if ensureDeviceIdentity(&a) {
			_ = p.saveAccount(&a)
		}
		p.accounts[a.UID] = &a
		rt := &runtimeState{
			modelCooldowns:    make(map[string]int64),
			modelCooldownMeta: make(map[string]ModelCooldownView),
		}
		now := time.Now().Unix()
		for m, mc := range a.ModelCaps {
			if m == "" || mc.ResetAt <= now {
				delete(a.ModelCaps, m)
				continue
			}
			rt.modelCooldowns[m] = mc.ResetAt
			rt.modelCooldownMeta[m] = ModelCooldownView{
				Model:   m,
				ResetAt: mc.ResetAt,
				HitAt:   mc.HitAt,
				Code:    mc.Code,
				Reason:  mc.Reason,
				IsCap:   true,
			}
		}
		p.runtime[a.UID] = rt
	}
	return nil
}

func ensureDeviceIdentity(a *Account) bool {
	changed := false
	if strings.TrimSpace(a.DeviceID) == "" {
		a.DeviceID = protocol.UUIDv4()
		changed = true
	}
	if strings.TrimSpace(a.DeviceName) == "" {
		short := strings.ReplaceAll(a.DeviceID, "-", "")
		if len(short) > 6 {
			short = short[:6]
		}
		switch protocol.NormalizePlatform(a.ClientPlatform) {
		case "macos":
			a.DeviceName = "MacBook-" + strings.ToUpper(short)
		case "windows":
			a.DeviceName = "DESKTOP-" + strings.ToUpper(short)
		default:
			a.DeviceName = "linux-" + strings.ToLower(short)
		}
		changed = true
	}
	return changed
}

func (p *Pool) SetNodeBridge(b *proxy.NodeBridge) {
	p.mu.Lock()
	p.bridge = b
	p.mu.Unlock()
}

func (p *Pool) TransportMode() string {
	p.mu.RLock()
	b := p.bridge
	p.mu.RUnlock()
	if b != nil {
		return "node"
	}
	return "go"
}

func (p *Pool) NodeVersion() string {
	p.mu.RLock()
	b := p.bridge
	p.mu.RUnlock()
	if b != nil {
		if v := b.NodeVersion(); v != "" {
			return v
		}
	}
	return protocol.NodeVersion
}

// DoRequest sends an outbound HTTP request for acc via NodeBridge when enabled
// (matching Node.js TLS/JA3/HTTP framing and zlib gzipSync), or falls back to
// the account's isolated Go net/http client.
func (p *Pool) DoRequest(ctx context.Context, a *Account, method, targetURL string, headers http.Header, body []byte, timeout time.Duration, compressGzip bool) (*http.Response, error) {
	return p.DoRequestWithStyle(ctx, a, method, targetURL, headers, body, timeout, compressGzip, false)
}

func (p *Pool) DoRequestWithStyle(ctx context.Context, a *Account, method, targetURL string, headers http.Header, body []byte, timeout time.Duration, compressGzip, fetchStyle bool) (*http.Response, error) {
	p.mu.RLock()
	b := p.bridge
	p.mu.RUnlock()
	if b != nil {
		eff := p.effectiveProxy(a)
		return b.DoWithStyle(ctx, method, targetURL, headers, body, a.UID, eff, timeout, compressGzip, fetchStyle)
	}
	var payload []byte
	if compressGzip && len(body) > 0 {
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		if _, err := zw.Write(body); err != nil {
			_ = zw.Close()
			return nil, err
		}
		if err := zw.Close(); err != nil {
			return nil, err
		}
		payload = buf.Bytes()
	} else {
		payload = body
	}
	cl, err := p.ClientFor(a, timeout)
	if err != nil {
		return nil, err
	}
	var bodyReader io.Reader
	if len(payload) > 0 {
		bodyReader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header = headers.Clone()
	if compressGzip && len(payload) > 0 {
		req.Header.Set("Content-Encoding", "gzip")
	}
	return cl.Do(req)
}

func deviceReportFingerprint(a *Account) string {
	devID := strings.TrimSpace(a.DeviceID)
	if devID == "" {
		return ""
	}
	return devID + "\x1f" + strings.TrimSpace(a.DeviceName) + "\x1f" + a.UID + "\x1f" + a.EnterpriseID
}

const (
	presenceRestoreDelay = 5 * time.Second
	presenceDefaultIntv  = 30 * time.Second
	presenceMinIntv      = 10 * time.Second
	presenceMaxIntv      = 3600 * time.Second
	presenceMaxBackoff   = 300 * time.Second
	presenceNotImplIntv  = 1800 * time.Second
	presenceTimeout      = 15 * time.Second
)

// StartPresence runs the official CLI CliSessionPresenceService loop in the
// background: sending sessions/report once per device fingerprint (with device
// headers) and periodic sessions/heartbeat (without device headers).
func (p *Pool) StartPresence(ctx context.Context) {
	go func() {
		timer := time.NewTimer(presenceRestoreDelay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			p.presenceTick(ctx)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (p *Pool) presenceTick(ctx context.Context) {
	now := time.Now().Unix()
	p.mu.RLock()
	var due []string
	for uid, a := range p.accounts {
		if !a.Enabled || a.Banned || a.RefreshRevoked || a.AccessToken == "" || a.IsDesktopChannel() {
			continue
		}
		if a.ExpiresAt > 0 && a.ExpiresAt <= now {
			continue
		}
		rt := p.runtime[uid]
		if rt == nil {
			continue
		}
		rt.mu.Lock()
		ready := !rt.hbInFlight && rt.nextHeartbeat <= now
		if ready {
			rt.hbInFlight = true
		}
		rt.mu.Unlock()
		if ready {
			due = append(due, uid)
		}
	}
	p.mu.RUnlock()

	for _, uid := range due {
		go func(id string) {
			next, _ := p.PresenceBeat(ctx, id)
			rt := p.ensureRuntime(id)
			rt.mu.Lock()
			rt.hbInFlight = false
			rt.nextHeartbeat = time.Now().Add(next).Unix()
			rt.mu.Unlock()
		}(uid)
	}
}

// PresenceBeat executes one sessions/report (if not yet reported for the current
// fingerprint) followed by one sessions/heartbeat, matching official CLI 2.192.0.
func (p *Pool) PresenceBeat(ctx context.Context, uid string) (time.Duration, error) {
	a, ok := p.Get(uid)
	if !ok {
		return presenceDefaultIntv, errors.New("账号不存在")
	}
	if !a.Enabled || a.Banned || a.RefreshRevoked || a.AccessToken == "" {
		return presenceMaxBackoff, nil
	}
	if a.IsDesktopChannel() {
		// The WorkBuddy desktop app has no CLI session report/heartbeat endpoints.
		return presenceMaxBackoff, nil
	}
	cfg := p.cfg.Snapshot()
	base := protocol.UpstreamBase(a.Realm, cfg.CNChatUpstream)
	sp := protocol.SessionHeaderParams{
		Realm:          a.Realm,
		Domain:         a.Domain,
		UID:            a.UID,
		AccessToken:    a.AccessToken,
		EnterpriseID:   a.EnterpriseID,
		ClientVersion:  a.ClientVersion,
		ClientPlatform: a.ClientPlatform,
		ClientProduct:  a.ClientProduct,
		OS:             a.OS,
		DeviceID:       a.DeviceID,
		DeviceName:     a.DeviceName,
	}

	// Step 0: GET /v3/config once per boot, then at a randomized 18h-30h interval
	// (no rigid 30-minute cadence), caching parsed CLI models into protocol.
	rt := p.ensureRuntime(uid)
	now := time.Now().Unix()
	rt.mu.Lock()
	needConfig := rt.configFetchedAt == 0 || (rt.nextConfigFetch > 0 && now >= rt.nextConfigFetch)
	if needConfig {
		rt.configFetchedAt = now
		rt.nextConfigFetch = now + nextConfigFetchDelay(true)
	}
	rt.mu.Unlock()
	if needConfig {
		cfgHdr := protocol.BuildConfigHeaders(sp)
		if resp, err := p.DoRequest(ctx, a, http.MethodGet, base+protocol.ConfigPath, cfgHdr, nil, 10*time.Second, false); err == nil {
			raw, _ := readResponseBody(resp, 512<<10)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK && len(raw) > 0 {
				if models, pErr := protocol.ParseConfigModels(a.Realm, raw); pErr == nil {
					protocol.UpdateDynamicModels(a.Realm, models)
				}
			} else {
				rt.mu.Lock()
				rt.nextConfigFetch = now + nextConfigFetchDelay(false)
				rt.mu.Unlock()
			}
		} else {
			rt.mu.Lock()
			rt.nextConfigFetch = now + nextConfigFetchDelay(false)
			rt.mu.Unlock()
		}
	}

	// Step 1: sessions/report once per device+account fingerprint.
	if fp := deviceReportFingerprint(a); fp != "" && a.DeviceReportedFP != fp {
		repHdr := protocol.BuildSessionReportHeaders(sp)
		if resp, err := p.DoRequest(ctx, a, http.MethodPost, base+protocol.SessionReportPath, repHdr, nil, presenceTimeout, false); err == nil {
			raw, _ := readResponseBody(resp, 64<<10)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				accepted := true
				var env struct {
					Code *int `json:"code"`
				}
				if json.Unmarshal(raw, &env) == nil && env.Code != nil && *env.Code != 0 {
					accepted = false
				}
				if accepted {
					p.mu.Lock()
					if live := p.accounts[uid]; live != nil {
						live.DeviceReportedFP = fp
						_ = p.saveAccount(live)
					}
					p.mu.Unlock()
				}
			}
		}
	}

	// Step 2: sessions/heartbeat (NO device headers).
	hbHdr := protocol.BuildSessionHeartbeatHeaders(sp)
	resp, err := p.DoRequest(ctx, a, http.MethodPost, base+protocol.SessionHeartbeatPath, hbHdr, nil, presenceTimeout, false)
	if err != nil {
		rt.mu.Lock()
		rt.hbFailures++
		fails := rt.hbFailures
		rt.mu.Unlock()
		return presenceBackoff(fails), err
	}
	defer resp.Body.Close()
	raw, _ := readResponseBody(resp, 64<<10)

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusNotImplemented {
		return presenceNotImplIntv, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		rt.mu.Lock()
		rt.hbFailures++
		fails := rt.hbFailures
		rt.mu.Unlock()
		return presenceBackoff(fails), fmt.Errorf("heartbeat HTTP %d", resp.StatusCode)
	}

	rt.mu.Lock()
	rt.hbFailures = 0
	rt.mu.Unlock()

	var env struct {
		Next *float64 `json:"next_heartbeat_seconds"`
		Data struct {
			Next *float64 `json:"next_heartbeat_seconds"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &env) == nil {
		var sec float64
		if env.Next != nil {
			sec = *env.Next
		} else if env.Data.Next != nil {
			sec = *env.Data.Next
		}
		if sec > 0 {
			d := time.Duration(sec * float64(time.Second))
			if d < presenceMinIntv {
				return presenceMinIntv, nil
			}
			if d > presenceMaxIntv {
				return presenceMaxIntv, nil
			}
			return d, nil
		}
	}
	return presenceDefaultIntv, nil
}

func presenceBackoff(failures int) time.Duration {
	if failures <= 0 {
		return presenceDefaultIntv
	}
	shift := failures - 1
	if shift > 4 {
		shift = 4
	}
	d := presenceDefaultIntv * (1 << shift)
	if d > presenceMaxBackoff {
		return presenceMaxBackoff
	}
	return d
}

func fallbackStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func (p *Pool) accountFile(uid string) string {
	return filepath.Join(p.dir, sanitizeUID(uid)+".json")
}

func (p *Pool) saveAccount(a *Account) error {
	a.UpdatedAt = time.Now().Unix()
	raw, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	return config.AtomicWriteFile(p.accountFile(a.UID), append(raw, '\n'), 0600)
}

func (p *Pool) ensureRuntime(uid string) *runtimeState {
	p.mu.Lock()
	defer p.mu.Unlock()
	rt := p.runtime[uid]
	if rt == nil {
		rt = &runtimeState{
			modelCooldowns:    make(map[string]int64),
			modelCooldownMeta: make(map[string]ModelCooldownView),
		}
		p.runtime[uid] = rt
	}
	return rt
}

func (p *Pool) effectiveProxy(a *Account) string {
	raw := ""
	if a.ProxySlot != "" {
		if slot, ok := p.cfg.ResolveProxySlot(a.ProxySlot); ok {
			raw = slot.URL
		}
	}
	if raw == "" {
		raw = a.ProxyURL
	}
	return proxy.ExpandProxyTemplate(raw, a.UID)
}

func (p *Pool) ClientFor(a *Account, timeout time.Duration) (*http.Client, error) {
	eff := p.effectiveProxy(a)
	rt := p.ensureRuntime(a.UID)
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.client != nil && rt.clientProxyURL == eff {
		if rt.client.Timeout == timeout {
			return rt.client, nil
		}
		cp := *rt.client
		cp.Timeout = timeout
		return &cp, nil
	}
	if rt.client != nil {
		if tr, ok := rt.client.Transport.(*http.Transport); ok {
			tr.CloseIdleConnections()
		}
	}
	cl, err := proxy.NewAccountClient(eff, timeout)
	if err != nil {
		return nil, err
	}
	rt.client = cl
	rt.clientProxyURL = eff
	return cl, nil
}

func (p *Pool) Get(uid string) (*Account, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	a, ok := p.accounts[uid]
	if !ok {
		return nil, false
	}
	cp := *a
	if a.Credits != nil {
		c := *a.Credits
		cp.Credits = &c
	}
	cp.ModelCaps = cloneModelCaps(a.ModelCaps)
	return &cp, true
}

func (p *Pool) Import(accounts []*Account) (added, updated int, err error) {
	defer func() {
		if added+updated > 0 {
			p.NotifySlotsChanged()
		}
	}()
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now().Unix()
	for _, incoming := range accounts {
		if incoming.UID == "" {
			continue
		}
		if prev, exists := p.accounts[incoming.UID]; exists {
			credentialsChanged := incoming.RefreshToken != "" && incoming.RefreshToken != prev.RefreshToken
			if prev.AddedAt > 0 {
				incoming.AddedAt = prev.AddedAt
			} else if incoming.AddedAt == 0 {
				incoming.AddedAt = now
			}
			incoming.LastImportedAt = now
			incoming.LastRefreshedAt = prev.LastRefreshedAt
			incoming.LastSuccessAt = prev.LastSuccessAt
			if incoming.ProxySlot == "" {
				incoming.ProxySlot = prev.ProxySlot
			}
			if incoming.ProxyURL == "" {
				incoming.ProxyURL = prev.ProxyURL
			}
			if incoming.Priority == 0 && prev.Priority != 0 {
				incoming.Priority = prev.Priority
			}
			if incoming.Note == "" {
				incoming.Note = prev.Note
			}
			if len(incoming.ModelCaps) == 0 && len(prev.ModelCaps) > 0 {
				kept := make(map[string]ModelCap)
				for m, mc := range prev.ModelCaps {
					if m != "" && mc.ResetAt > now {
						kept[m] = mc
					}
				}
				if len(kept) > 0 {
					incoming.ModelCaps = kept
				}
			}
			if incoming.AuthChannel == "" && prev.AuthChannel != "" {
				incoming.AuthChannel = prev.AuthChannel
			}
			if incoming.TuringChannel == "" && prev.TuringChannel != "" {
				incoming.TuringChannel = prev.TuringChannel
			}
			if incoming.TuringFeeder == nil && prev.TuringFeeder != nil {
				incoming.TuringFeeder = prev.TuringFeeder
			}
			if incoming.Credits == nil {
				incoming.Credits = prev.Credits
			} else if incoming.Credits.Size == 0 && prev.Credits != nil && prev.Credits.Size > 0 {
				// Only inherit previous total size if it came from a real FetchCredits update
				// rather than a legacy import that fabricated Size == Remain.
				if prev.Credits.UpdatedAt > prev.AddedAt && prev.Credits.UpdatedAt > prev.LastImportedAt && incoming.Credits.Remain <= prev.Credits.Size {
					incoming.Credits.Size = prev.Credits.Size
					incoming.Credits.Used = round2(prev.Credits.Size - incoming.Credits.Remain)
					if !incoming.Credits.IsPaidUser && prev.Credits.IsPaidUser {
						incoming.Credits.IsPaidUser = true
					}
				}
			}
			if prev.DeviceID != "" && incoming.DeviceID == "" {
				incoming.DeviceID = prev.DeviceID
			}
			if prev.DeviceName != "" && incoming.DeviceName == "" {
				incoming.DeviceName = prev.DeviceName
			}
			if !credentialsChanged && prev.DeviceReportedFP != "" && incoming.DeviceID == prev.DeviceID && incoming.DeviceName == prev.DeviceName && incoming.EnterpriseID == prev.EnterpriseID {
				incoming.DeviceReportedFP = prev.DeviceReportedFP
			}
			ensureDeviceIdentity(incoming)
			if prev.Banned {
				incoming.Banned = true
				incoming.BannedAt = prev.BannedAt
				incoming.BannedReason = prev.BannedReason
				incoming.Enabled = false
			}
			if prev.RefreshRevoked && incoming.RefreshToken != "" && incoming.RefreshToken == prev.RefreshToken {
				// Same refresh token was already revoked upstream: re-importing it must not resurrect the account.
				incoming.RefreshRevoked = true
				incoming.RevokedAt = prev.RevokedAt
				incoming.LastAuthError = prev.LastAuthError
				incoming.Enabled = false
			} else {
				incoming.RefreshRevoked = false
				incoming.RevokedAt = 0
				incoming.LastAuthError = ""
				// Keep a manual "disabled" choice; only revoked accounts get re-enabled by fresh credentials.
				if !prev.Enabled && !prev.RefreshRevoked && !prev.Banned {
					incoming.Enabled = false
				}
			}
			p.accounts[incoming.UID] = incoming
			if credentialsChanged {
				if rt := p.runtime[incoming.UID]; rt != nil {
					rt.mu.Lock()
					rt.nextHeartbeat = 0
					rt.configFetchedAt = 0
					rt.nextConfigFetch = 0
					rt.mu.Unlock()
				}
			}
			if err := p.saveAccount(incoming); err != nil {
				return added, updated, err
			}
			updated++
		} else {
			if incoming.AddedAt == 0 {
				incoming.AddedAt = now
			}
			if incoming.LastImportedAt == 0 {
				incoming.LastImportedAt = now
			}
			ensureDeviceIdentity(incoming)
			p.accounts[incoming.UID] = incoming
			if p.runtime[incoming.UID] == nil {
				p.runtime[incoming.UID] = &runtimeState{modelCooldowns: make(map[string]int64)}
			}
			if err := p.saveAccount(incoming); err != nil {
				delete(p.accounts, incoming.UID)
				return added, updated, err
			}
			added++
		}
	}
	return added, updated, nil
}

type AccountPatch struct {
	Enabled   *bool   `json:"enabled,omitempty"`
	ProxySlot *string `json:"proxySlot,omitempty"`
	ProxyURL  *string `json:"proxyUrl,omitempty"`
	Priority  *int    `json:"priority,omitempty"`
	Note      *string `json:"note,omitempty"`
	Unban     *bool   `json:"unban,omitempty"`
}

const (
	MinAccountPriority = -100
	MaxAccountPriority = 100
)

func (p *Pool) Update(uid string, patch AccountPatch) (*Account, error) {
	notify := false
	defer func() {
		if notify {
			p.NotifySlotsChanged()
		}
	}()
	p.mu.Lock()
	defer p.mu.Unlock()
	a, ok := p.accounts[uid]
	if !ok {
		return nil, errors.New("账号不存在")
	}
	prev := *a
	if patch.Enabled != nil {
		if *patch.Enabled {
			if a.Banned && (patch.Unban == nil || !*patch.Unban) {
				return nil, errors.New("账号已被上游封禁，请先解除封禁后再启用")
			}
			if a.RefreshRevoked {
				return nil, errors.New("refresh token 已被上游吊销，请重新导入有效凭证或成功刷新后再启用")
			}
		}
		a.Enabled = *patch.Enabled
	}
	if patch.ProxySlot != nil {
		a.ProxySlot = strings.TrimSpace(*patch.ProxySlot)
	}
	if patch.ProxyURL != nil {
		a.ProxyURL = strings.TrimSpace(*patch.ProxyURL)
	}
	if patch.Priority != nil {
		n := *patch.Priority
		if n < MinAccountPriority || n > MaxAccountPriority {
			return nil, fmt.Errorf("优先级范围 %d..%d", MinAccountPriority, MaxAccountPriority)
		}
		a.Priority = n
	}
	if patch.Note != nil {
		n := strings.TrimSpace(*patch.Note)
		if len(n) > 200 {
			n = n[:200]
		}
		a.Note = n
	}
	if patch.Unban != nil && *patch.Unban {
		a.Banned = false
		a.BannedAt = 0
		a.BannedReason = ""
		a.Enabled = true
	}
	if err := p.saveAccount(a); err != nil {
		*a = prev
		return nil, err
	}
	if (patch.Enabled != nil && *patch.Enabled) || (patch.Unban != nil && *patch.Unban) || patch.Priority != nil {
		notify = true
	}
	cp := *a
	return &cp, nil
}

func (p *Pool) Delete(uid string) error {
	p.mu.Lock()
	_, ok := p.accounts[uid]
	if !ok {
		p.mu.Unlock()
		return errors.New("账号不存在")
	}
	rt := p.runtime[uid]
	delete(p.accounts, uid)
	delete(p.runtime, uid)
	p.mu.Unlock()
	if rt != nil {
		rt.mu.Lock()
		if rt.client != nil {
			if tr, ok := rt.client.Transport.(*http.Transport); ok {
				tr.CloseIdleConnections()
			}
		}
		rt.mu.Unlock()
	}
	_ = os.Remove(p.accountFile(uid))
	p.removePushedToken(uid)
	return nil
}

// DeleteByStatuses removes all accounts currently in any of the given statuses
// (allowed: "revoked", "expired", "banned") and returns their UIDs.
func (p *Pool) DeleteByStatuses(statuses []string) []string {
	want := make(map[string]bool, len(statuses))
	for _, s := range statuses {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "revoked", "expired", "banned":
			want[strings.ToLower(strings.TrimSpace(s))] = true
		}
	}
	if len(want) == 0 {
		return nil
	}
	now := time.Now().Unix()
	var removed []string
	var rts []*runtimeState

	p.mu.Lock()
	for uid, a := range p.accounts {
		var status string
		switch {
		case a.Banned:
			status = "banned"
		case a.RefreshRevoked:
			status = "revoked"
		case a.ExpiresAt > 0 && a.ExpiresAt <= now:
			status = "expired"
		}
		if status != "" && want[status] {
			removed = append(removed, uid)
			if rt := p.runtime[uid]; rt != nil {
				rts = append(rts, rt)
			}
			delete(p.accounts, uid)
			delete(p.runtime, uid)
		}
	}
	p.mu.Unlock()

	for _, rt := range rts {
		rt.mu.Lock()
		if rt.client != nil {
			if tr, ok := rt.client.Transport.(*http.Transport); ok {
				tr.CloseIdleConnections()
			}
		}
		rt.mu.Unlock()
	}
	for _, uid := range removed {
		_ = os.Remove(p.accountFile(uid))
		p.removePushedToken(uid)
	}
	return removed
}

func (p *Pool) HoldRemaining(realm string) int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	until := p.holdUntil[strings.ToLower(realm)]
	rem := until - time.Now().Unix()
	if rem > 0 {
		return rem
	}
	return 0
}

func (p *Pool) ClearHold(realm string) {
	p.mu.Lock()
	if realm == "" {
		clear(p.holdUntil)
	} else {
		delete(p.holdUntil, strings.ToLower(realm))
	}
	p.mu.Unlock()
	p.NotifySlotsChanged()
}

func (p *Pool) realmSlotEpoch(realm string) uint64 {
	r := strings.ToLower(strings.TrimSpace(realm))
	p.waitMu.Lock()
	ep := p.slotEpoch[r]
	p.waitMu.Unlock()
	return ep
}

func (p *Pool) signalSlotFree(realm string) {
	r := strings.ToLower(strings.TrimSpace(realm))
	var next *slotWaiter
	p.waitMu.Lock()
	p.slotEpoch[r]++
	if ws := p.waiters[r]; len(ws) > 0 {
		next = ws[0]
		copy(ws, ws[1:])
		ws[len(ws)-1] = nil
		p.waiters[r] = ws[:len(ws)-1]
	}
	p.waitMu.Unlock()
	if next != nil {
		select {
		case next.ch <- struct{}{}:
		default:
		}
	}
}

func (p *Pool) NotifySlotsChanged() {
	var toWake []*slotWaiter
	p.waitMu.Lock()
	for r, ws := range p.waiters {
		p.slotEpoch[r]++
		if len(ws) > 0 {
			toWake = append(toWake, ws...)
			delete(p.waiters, r)
		}
	}
	// Bump known realms even if no waiters exist right now.
	for r := range p.slotEpoch {
		p.slotEpoch[r]++
	}
	p.waitMu.Unlock()
	for _, w := range toWake {
		select {
		case w.ch <- struct{}{}:
		default:
		}
	}
}

func (p *Pool) QueueStats() (inFlight int, queued int, queuedByRealm map[string]int) {
	p.mu.RLock()
	for _, rt := range p.runtime {
		if rt == nil {
			continue
		}
		rt.mu.Lock()
		inFlight += rt.inflight
		rt.mu.Unlock()
	}
	p.mu.RUnlock()

	p.waitMu.Lock()
	for r, ws := range p.waiters {
		if len(ws) > 0 {
			if queuedByRealm == nil {
				queuedByRealm = make(map[string]int, len(p.waiters))
			}
			queuedByRealm[r] = len(ws)
			queued += len(ws)
		}
	}
	p.waitMu.Unlock()
	return inFlight, queued, queuedByRealm
}

func (p *Pool) PickWait(ctx context.Context, realm, model, sessionKey string, exclude map[string]bool) (*Account, func(), time.Duration, error) {
	r := strings.ToLower(strings.TrimSpace(realm))
	epoch := p.realmSlotEpoch(r)
	acc, rel, err := p.Pick(r, model, sessionKey, exclude)
	if err == nil || !errors.Is(err, ErrAllBusy) {
		return acc, rel, 0, err
	}

	cfg := p.cfg.Snapshot()
	if cfg.QueueWaitSeconds <= 0 || cfg.QueueMaxSize <= 0 {
		return nil, nil, 0, ErrAllBusy
	}

	waitStart := time.Now()
	deadline := waitStart.Add(time.Duration(cfg.QueueWaitSeconds) * time.Second)
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()

	for {
		p.waitMu.Lock()
		if p.slotEpoch[r] != epoch {
			epoch = p.slotEpoch[r]
			p.waitMu.Unlock()
			acc, rel, err = p.Pick(r, model, sessionKey, exclude)
			if err == nil {
				return acc, rel, time.Since(waitStart), nil
			}
			if !errors.Is(err, ErrAllBusy) {
				p.signalSlotFree(r)
				return nil, nil, time.Since(waitStart), err
			}
			if !time.Now().Before(deadline) {
				return nil, nil, time.Since(waitStart), ErrQueueTimeout
			}
			continue
		}
		if len(p.waiters[r]) >= cfg.QueueMaxSize {
			p.waitMu.Unlock()
			return nil, nil, time.Since(waitStart), ErrQueueFull
		}
		w := &slotWaiter{ch: make(chan struct{}, 1)}
		p.waiters[r] = append(p.waiters[r], w)
		p.waitMu.Unlock()

		select {
		case <-w.ch:
			epoch = p.realmSlotEpoch(r)
			acc, rel, err = p.Pick(r, model, sessionKey, exclude)
			if err == nil {
				return acc, rel, time.Since(waitStart), nil
			}
			if !errors.Is(err, ErrAllBusy) {
				// Baton-pass so the next queued caller is not starved.
				p.signalSlotFree(r)
				return nil, nil, time.Since(waitStart), err
			}
			if !time.Now().Before(deadline) {
				return nil, nil, time.Since(waitStart), ErrQueueTimeout
			}
		case <-timer.C:
			removed := false
			p.waitMu.Lock()
			ws := p.waiters[r]
			for i, cand := range ws {
				if cand == w {
					copy(ws[i:], ws[i+1:])
					ws[len(ws)-1] = nil
					p.waiters[r] = ws[:len(ws)-1]
					removed = true
					break
				}
			}
			p.waitMu.Unlock()
			if !removed || len(w.ch) > 0 {
				p.signalSlotFree(r)
			}
			return nil, nil, time.Since(waitStart), ErrQueueTimeout
		case <-ctx.Done():
			removed := false
			p.waitMu.Lock()
			ws := p.waiters[r]
			for i, cand := range ws {
				if cand == w {
					copy(ws[i:], ws[i+1:])
					ws[len(ws)-1] = nil
					p.waiters[r] = ws[:len(ws)-1]
					removed = true
					break
				}
			}
			p.waitMu.Unlock()
			if !removed || len(w.ch) > 0 {
				p.signalSlotFree(r)
			}
			return nil, nil, time.Since(waitStart), ctx.Err()
		}
	}
}

func (p *Pool) Pick(realm, model, sessionKey string, exclude map[string]bool) (*Account, func(), error) {
	r := strings.ToLower(strings.TrimSpace(realm))
	if rem := p.HoldRemaining(r); rem > 0 {
		return nil, nil, fmt.Errorf("%w（剩余 %ds）", ErrPoolHold, rem)
	}
	cfg := p.cfg.Snapshot()
	maxConc := cfg.MaxConcurrentPerAccount
	if maxConc <= 0 {
		maxConc = 1
	}
	singleActive := cfg.ScheduleMode == "single_active"
	switchCool := int64(cfg.SwitchCooldownSeconds)
	now := time.Now().Unix()

	p.mu.Lock()
	uids := make([]string, 0, len(p.accounts))
	for uid, a := range p.accounts {
		if a.Realm == r {
			uids = append(uids, uid)
		}
	}
	sort.Slice(uids, func(i, j int) bool {
		pi := p.accounts[uids[i]].Priority
		pj := p.accounts[uids[j]].Priority
		if pi != pj {
			return pi > pj
		}
		return uids[i] < uids[j]
	})
	if len(uids) == 0 {
		p.mu.Unlock()
		return nil, nil, ErrNoAccount
	}

	canPick := func(uid string) bool {
		if exclude[uid] {
			return false
		}
		a := p.accounts[uid]
		if a == nil || !a.Enabled || a.Banned || a.RefreshRevoked || a.AccessToken == "" {
			return false
		}
		rt := p.runtime[uid]
		if rt == nil {
			return true
		}
		rt.mu.Lock()
		ok := rt.balanceUntil <= now && (model == "" || rt.modelCooldowns[model] <= now) && rt.inflight < maxConc
		rt.mu.Unlock()
		return ok
	}

	hasHigherReady := func(pri int) bool {
		for _, uid := range uids {
			a := p.accounts[uid]
			if a == nil || a.Priority <= pri {
				break
			}
			if canPick(uid) {
				return true
			}
		}
		return false
	}

	tryAcquire := func(uid string) (*Account, func()) {
		if exclude[uid] {
			return nil, nil
		}
		a := p.accounts[uid]
		if a == nil || !a.Enabled || a.Banned || a.RefreshRevoked || a.AccessToken == "" {
			return nil, nil
		}
		rt := p.runtime[uid]
		if rt == nil {
			rt = &runtimeState{
				modelCooldowns:    make(map[string]int64),
				modelCooldownMeta: make(map[string]ModelCooldownView),
			}
			p.runtime[uid] = rt
		}
		rt.mu.Lock()
		if rt.balanceUntil > now {
			rt.mu.Unlock()
			return nil, nil
		}
		if model != "" && rt.modelCooldowns[model] > now {
			rt.mu.Unlock()
			return nil, nil
		}
		if rt.inflight >= maxConc {
			rt.mu.Unlock()
			return nil, nil
		}
		rt.inflight++
		rt.mu.Unlock()

		accRealm := a.Realm
		cp := *a
		if a.Credits != nil {
			c := *a.Credits
			cp.Credits = &c
		}
		var once sync.Once
		release := func() {
			once.Do(func() {
				rt.mu.Lock()
				if rt.inflight > 0 {
					rt.inflight--
				}
				rt.mu.Unlock()
				p.signalSlotFree(accRealm)
			})
		}
		return &cp, release
	}

	hasBusyEligible := func() bool {
		for _, uid := range uids {
			if exclude[uid] {
				continue
			}
			a := p.accounts[uid]
			if a == nil || !a.Enabled || a.Banned || a.RefreshRevoked || a.AccessToken == "" {
				continue
			}
			rt := p.runtime[uid]
			if rt == nil {
				continue
			}
			rt.mu.Lock()
			busy := rt.balanceUntil <= now && (model == "" || rt.modelCooldowns[model] <= now) && rt.inflight >= maxConc
			rt.mu.Unlock()
			if busy {
				return true
			}
		}
		return false
	}

	// pickByPriority selects from the highest priority tier that has an available
	// account, preferring the least-loaded account and breaking ties via p.cursor.
	pickByPriority := func() (*Account, func()) {
		for i := 0; i < len(uids); {
			pri := p.accounts[uids[i]].Priority
			j := i + 1
			for j < len(uids) && p.accounts[uids[j]].Priority == pri {
				j++
			}
			tier := uids[i:j]
			start := p.cursor % len(tier)
			bestIdx := -1
			bestInflight := maxConc + 1
			for off := 0; off < len(tier); off++ {
				idx := (start + off) % len(tier)
				uid := tier[idx]
				if !canPick(uid) {
					continue
				}
				curInflight := 0
				if rt := p.runtime[uid]; rt != nil {
					rt.mu.Lock()
					curInflight = rt.inflight
					rt.mu.Unlock()
				}
				if curInflight < bestInflight {
					bestInflight = curInflight
					bestIdx = idx
					if curInflight == 0 {
						break
					}
				}
			}
			if bestIdx >= 0 {
				if acc, rel := tryAcquire(tier[bestIdx]); acc != nil {
					p.cursor = (bestIdx + 1) % len(tier)
					return acc, rel
				}
			}
			i = j
		}
		return nil, nil
	}

	// Single-active mode (recommended without proxy IPs): keep all traffic on one active
	// account per realm and enforce a cooldown before rotating to a different account.
	if singleActive {
		prevActive := p.activeUID[r]
		if prevActive != "" {
			if prevAcc := p.accounts[prevActive]; prevAcc != nil && !hasHigherReady(prevAcc.Priority) {
				if acc, rel := tryAcquire(prevActive); acc != nil {
					p.mu.Unlock()
					return acc, rel, nil
				}
				// If the active account is simply busy (not excluded/banned/disabled/empty),
				// do not fan out to a second account on the same exit IP.
				if !exclude[prevActive] && prevAcc.Enabled && !prevAcc.Banned && !prevAcc.RefreshRevoked && prevAcc.AccessToken != "" {
					if rt := p.runtime[prevActive]; rt != nil {
						rt.mu.Lock()
						busyOnly := rt.balanceUntil <= now && (model == "" || rt.modelCooldowns[model] <= now) && rt.inflight >= maxConc
						rt.mu.Unlock()
						if busyOnly {
							p.mu.Unlock()
							return nil, nil, ErrAllBusy
						}
					}
				}
			}
			if switchCool > 0 {
				if last := p.lastSwitchAt[r]; last > 0 && now-last < switchCool {
					rem := switchCool - (now - last)
					p.mu.Unlock()
					return nil, nil, fmt.Errorf("%w（剩余 %ds）", ErrSwitchCooldown, rem)
				}
			}
		}
		if acc, rel := pickByPriority(); acc != nil {
			if prevActive != acc.UID {
				p.activeUID[r] = acc.UID
				p.lastSwitchAt[r] = now
			}
			p.mu.Unlock()
			return acc, rel, nil
		}
		if hasBusyEligible() {
			p.mu.Unlock()
			return nil, nil, ErrAllBusy
		}
		p.mu.Unlock()
		return nil, nil, ErrNoAccount
	}

	// Prefer sticky session account to maximize upstream prefix cache hits,
	// unless a strictly higher-priority account is now ready.
	if sk := strings.TrimSpace(sessionKey); sk != "" {
		if affUID := p.affinity[r+"|"+sk]; affUID != "" {
			if affAcc := p.accounts[affUID]; affAcc != nil && !hasHigherReady(affAcc.Priority) {
				if acc, rel := tryAcquire(affUID); acc != nil {
					p.mu.Unlock()
					return acc, rel, nil
				}
			}
		}
	}

	if acc, rel := pickByPriority(); acc != nil {
		if sk := strings.TrimSpace(sessionKey); sk != "" {
			p.affinity[r+"|"+sk] = acc.UID
			if len(p.affinity) > 2048 {
				clear(p.affinity)
			}
		}
		p.mu.Unlock()
		return acc, rel, nil
	}
	if hasBusyEligible() {
		p.mu.Unlock()
		return nil, nil, ErrAllBusy
	}
	p.mu.Unlock()
	return nil, nil, ErrNoAccount
}

func (p *Pool) NoteSuccess(uid, model string) {
	now := time.Now().Unix()
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	rt.lastSuccessAt = now
	rt.lastError = ""
	rt.lastErrorAt = 0
	if model != "" {
		delete(rt.modelCooldowns, model)
		delete(rt.modelCooldownMeta, model)
		delete(rt.modelCooldownStrikes, model)
	}
	shouldPersist := rt.lastPersistAt == 0 || now-rt.lastPersistAt >= 60
	if shouldPersist {
		rt.lastPersistAt = now
	}
	rt.mu.Unlock()
	p.mu.Lock()
	if a := p.accounts[uid]; a != nil {
		capCleared := false
		if model != "" && len(a.ModelCaps) > 0 {
			if _, exists := a.ModelCaps[model]; exists {
				delete(a.ModelCaps, model)
				capCleared = true
			}
		}
		if shouldPersist || capCleared {
			if shouldPersist {
				a.LastSuccessAt = now
			}
			_ = p.saveAccount(a)
		}
	}
	p.mu.Unlock()
}

const (
	cooldownBaseSeconds = 30
	cooldownMaxSeconds  = 600
	cooldownMinSeconds  = 5
)

func (p *Pool) NoteModelCooldown(uid, model string, wait time.Duration, reason string) {
	p.NoteModelCooldownWithBackoff(uid, model, wait, wait > 0, reason)
}

// NoteModelCapCooldown records a model-level 429 with an explicit upstream
// reset wall clock (e.g. code 6004). It persists the reset instant to the
// account JSON file so cooldowns survive process restarts.
func (p *Pool) NoteModelCapCooldown(uid, model string, resetAt int64, code int, isCap bool, reason string) {
	now := time.Now().Unix()
	if model == "" || resetAt <= now || resetAt > rateLimitMaxTS {
		return
	}
	short := truncate(reason, 200)
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	if rt.modelCooldowns == nil {
		rt.modelCooldowns = make(map[string]int64)
	}
	if rt.modelCooldownMeta == nil {
		rt.modelCooldownMeta = make(map[string]ModelCooldownView)
	}
	if resetAt >= rt.modelCooldowns[model] {
		rt.modelCooldowns[model] = resetAt
		rt.modelCooldownMeta[model] = ModelCooldownView{
			Model:   model,
			ResetAt: resetAt,
			HitAt:   now,
			Code:    code,
			Reason:  short,
			IsCap:   isCap,
		}
	}
	if isCap {
		rt.lastError = "模型额度限流 (6004): " + truncate(reason, 140)
	} else {
		rt.lastError = short
	}
	rt.lastErrorAt = now
	rt.mu.Unlock()

	if !isCap {
		return
	}
	p.mu.Lock()
	if a := p.accounts[uid]; a != nil {
		if a.ModelCaps == nil {
			a.ModelCaps = make(map[string]ModelCap)
		}
		for m, mc := range a.ModelCaps {
			if mc.ResetAt <= now {
				delete(a.ModelCaps, m)
			}
		}
		if prev, ok := a.ModelCaps[model]; !ok || resetAt >= prev.ResetAt {
			a.ModelCaps[model] = ModelCap{
				Code:    code,
				Reason:  short,
				HitAt:   now,
				ResetAt: resetAt,
			}
			_ = p.saveAccount(a)
		}
	}
	p.mu.Unlock()
}

// NoteModelCooldownWithBackoff cools down a single (account, model) pair.
// When upstream supplies Retry-After, it is honored verbatim (capped by the caller).
// Otherwise exponential backoff (30s -> 60s -> 120s -> ... -> 600s) with ±20% jitter is applied.
func (p *Pool) NoteModelCooldownWithBackoff(uid, model string, retryAfter time.Duration, hasRetryAfter bool, reason string) {
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.modelCooldowns == nil {
		rt.modelCooldowns = make(map[string]int64)
	}
	if rt.modelCooldownMeta == nil {
		rt.modelCooldownMeta = make(map[string]ModelCooldownView)
	}
	if rt.modelCooldownStrikes == nil {
		rt.modelCooldownStrikes = make(map[string]int)
	}

	var wait time.Duration
	if model != "" {
		rt.modelCooldownStrikes[model]++
	}
	if hasRetryAfter && retryAfter > 0 {
		wait = retryAfter
	} else {
		strikes := 1
		if model != "" {
			strikes = rt.modelCooldownStrikes[model]
		}
		wait = cooldownBackoffDuration(strikes, rand.Float64())
	}

	now := time.Now().Unix()
	until := now + int64(wait/time.Second)
	if wait%time.Second != 0 {
		until++
	}
	short := truncate(reason, 200)
	if model != "" && until > rt.modelCooldowns[model] {
		rt.modelCooldowns[model] = until
		rt.modelCooldownMeta[model] = ModelCooldownView{
			Model:   model,
			ResetAt: until,
			HitAt:   now,
			Code:    ParseRateLimitCode(reason),
			Reason:  short,
			IsCap:   false,
		}
	}
	rt.lastError = short
	rt.lastErrorAt = now
}

func nextConfigFetchDelay(ok bool) int64 {
	if ok {
		// Randomized 18h-30h window so /v3/config never fires on a rigid cadence.
		return int64((18*time.Hour + time.Duration(rand.Int63n(int64(12*time.Hour)))) / time.Second)
	}
	// On transient error, retry after a randomized 2h-6h window.
	return int64((2*time.Hour + time.Duration(rand.Int63n(int64(4*time.Hour)))) / time.Second)
}

func cooldownBackoffDuration(strikes int, jitterSample float64) time.Duration {
	if strikes < 1 {
		strikes = 1
	}
	shift := strikes - 1
	if shift > 6 {
		shift = 6
	}
	sec := float64(cooldownBaseSeconds) * float64(int(1)<<uint(shift))
	if sec > cooldownMaxSeconds {
		sec = cooldownMaxSeconds
	}
	// ±20% jitter to avoid synchronized wake-ups across accounts.
	factor := 0.8 + jitterSample*0.4
	sec *= factor
	if sec < cooldownMinSeconds {
		sec = cooldownMinSeconds
	}
	return time.Duration(sec * float64(time.Second))
}

// ClearModelCooldown manually clears model cooldown(s) and persisted 6004 caps
// for uid. If model is empty, all model cooldowns for uid are cleared.
// Returns the number of entries cleared.
func (p *Pool) ClearModelCooldown(uid, model string) (int, error) {
	m := strings.TrimSpace(model)
	p.mu.Lock()
	a, ok := p.accounts[uid]
	if !ok {
		p.mu.Unlock()
		return 0, errors.New("账号不存在")
	}
	cleared := 0
	if m == "" {
		if len(a.ModelCaps) > 0 {
			cleared += len(a.ModelCaps)
			a.ModelCaps = nil
			_ = p.saveAccount(a)
		}
	} else if len(a.ModelCaps) > 0 {
		if _, exists := a.ModelCaps[m]; exists {
			delete(a.ModelCaps, m)
			cleared++
			_ = p.saveAccount(a)
		}
	}
	rt := p.runtime[uid]
	p.mu.Unlock()

	if rt != nil {
		rt.mu.Lock()
		if m == "" {
			if n := len(rt.modelCooldowns); n > cleared {
				cleared = n
			}
			clear(rt.modelCooldowns)
			clear(rt.modelCooldownMeta)
			clear(rt.modelCooldownStrikes)
		} else {
			if _, exists := rt.modelCooldowns[m]; exists {
				if cleared == 0 {
					cleared = 1
				}
				delete(rt.modelCooldowns, m)
			}
			delete(rt.modelCooldownMeta, m)
			delete(rt.modelCooldownStrikes, m)
		}
		rt.mu.Unlock()
	}
	if cleared > 0 {
		p.NotifySlotsChanged()
	}
	return cleared, nil
}

// MinModelCooldownRemaining returns the shortest remaining cooldown (in seconds)
// among enabled, non-banned, non-revoked accounts in realm for model.
// Returns 0 if no eligible account is currently cooling for that model.
func (p *Pool) MinModelCooldownRemaining(realm, model string) int64 {
	_, rem := p.MinModelCooldownReset(realm, model)
	return rem
}

// MinModelCooldownReset returns the earliest upcoming cooldown reset epoch and
// remaining seconds among enabled, non-banned, non-revoked accounts in realm
// for model. Returns (0, 0) if no eligible account is currently cooling.
func (p *Pool) MinModelCooldownReset(realm, model string) (int64, int64) {
	r := strings.ToLower(strings.TrimSpace(realm))
	if model == "" {
		return 0, 0
	}
	now := time.Now().Unix()
	var minUntil int64

	p.mu.RLock()
	for uid, a := range p.accounts {
		if a == nil || a.Realm != r || !a.Enabled || a.Banned || a.RefreshRevoked || a.AccessToken == "" {
			continue
		}
		rt := p.runtime[uid]
		if rt == nil {
			continue
		}
		rt.mu.Lock()
		until := rt.modelCooldowns[model]
		balUntil := rt.balanceUntil
		rt.mu.Unlock()
		if balUntil > now {
			continue
		}
		if until > now {
			if minUntil == 0 || until < minUntil {
				minUntil = until
			}
		}
	}
	p.mu.RUnlock()
	if minUntil <= now {
		return 0, 0
	}
	return minUntil, minUntil - now
}

func nextCN4AM() int64 {
	tz := config.Timezone()
	now := time.Now().In(tz)
	target := time.Date(now.Year(), now.Month(), now.Day(), 4, 0, 0, 0, tz)
	if !target.After(now) {
		target = target.Add(24 * time.Hour)
	}
	return target.Unix()
}

func (p *Pool) NoteBalanceExhausted(uid, detail string) {
	now := time.Now().Unix()
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	defer rt.mu.Unlock()
	until := nextCN4AM()
	if until > rt.balanceUntil {
		rt.balanceUntil = until
	}
	rt.lastError = "积分耗尽 (402/14018): " + truncate(detail, 140)
	rt.lastErrorAt = now
}

func (p *Pool) NoteBanned(uid, detail string) {
	now := time.Now().Unix()
	reason := truncate(detail, 180)
	p.mu.Lock()
	a, ok := p.accounts[uid]
	if ok {
		a.Banned = true
		a.BannedAt = now
		a.BannedReason = reason
		a.Enabled = false
		_ = p.saveAccount(a)
		holdSec := p.cfg.Snapshot().RestrictionHoldSeconds
		if holdSec > 0 {
			p.holdUntil[strings.ToLower(a.Realm)] = now + int64(holdSec)
		}
	}
	p.mu.Unlock()
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	rt.lastError = "上游风控封禁 (11140): " + truncate(detail, 140)
	rt.lastErrorAt = now
	rt.mu.Unlock()
}

func (p *Pool) NoteError(uid, msg string) {
	now := time.Now().Unix()
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.lastError = truncate(msg, 200)
	rt.lastErrorAt = now
}

func IsBannedBody(status int, body string) bool {
	if status != http.StatusForbidden {
		return false
	}
	low := strings.ToLower(body)
	return code11140Re.MatchString(body) ||
		strings.Contains(low, "unusual activity") ||
		strings.Contains(body, "账号存在异常行为") ||
		strings.Contains(body, "已被限制")
}

// IsChannelError reports whether upstream rejected the request body/identity
// with HTTP 400 / code 11-128 (unapproved channel). Rotating accounts cannot fix it.
func IsChannelError(status int, body string) bool {
	if status != http.StatusBadRequest {
		return false
	}
	low := strings.ToLower(body)
	return strings.Contains(low, "11-128") || strings.Contains(low, "unapproved channel")
}

// IsQueueFullBody reports whether upstream returned a cluster-level inference queue
// saturation error (HTTP 429/503 with code 6021 or queue.full). Rotating accounts
// cannot fix it and would otherwise cool down the entire healthy pool.
func IsQueueFullBody(status int, body string) bool {
	if status != http.StatusTooManyRequests && status != http.StatusServiceUnavailable {
		return false
	}
	low := strings.ToLower(body)
	return code6021Re.MatchString(body) || strings.Contains(low, "queue.full")
}

// IsCapLimitBody reports whether upstream returned the model-level quota-cap
// code 6004 (the only code whose body carries an authoritative reset wall clock).
func IsCapLimitBody(body string) bool {
	return code6004Re.MatchString(body)
}

// ParseRateLimitCode extracts a numeric upstream error code (e.g. 6004, 14003)
// from a 429 response body, returning 0 if unavailable.
func ParseRateLimitCode(body string) int {
	m := codeNumRe.FindStringSubmatch(body)
	if len(m) < 2 {
		return 0
	}
	var code int
	for _, ch := range m[1] {
		code = code*10 + int(ch-'0')
	}
	return code
}

func unescapeBody(body string) string {
	if !strings.Contains(body, `\u`) {
		return body
	}
	return unicodeEscRe.ReplaceAllStringFunc(body, func(s string) string {
		var r rune
		if _, err := fmt.Sscanf(s[2:], "%x", &r); err != nil {
			return s
		}
		return string(r)
	})
}

// ParseRateLimitReset extracts an absolute reset epoch (seconds) from an
// upstream 429 body such as:
//   - "... your usage will reset at 2026-09-19 18:29:03 UTC+8 ..."
//   - "您的使用量已超出频率限制，将在 2026-10-02 16:00:34 UTC+8 重置 ..."
// Returns 0 when absent, unparseable, already in the past, or beyond 2100-01-01.
func ParseRateLimitReset(body string) int64 {
	return parseRateLimitResetAt(body, time.Now().Unix())
}

func parseRateLimitResetAt(body string, now int64) int64 {
	if strings.TrimSpace(body) == "" {
		return 0
	}
	text := unescapeBody(body)
	idx := resetWallRe.FindStringSubmatchIndex(text)
	if len(idx) < 4 {
		idx = resetWallTZRe.FindStringSubmatchIndex(text)
	}
	if len(idx) < 4 {
		return 0
	}
	stamp := strings.ReplaceAll(text[idx[2]:idx[3]], "T", " ")

	loc := config.Timezone()
	// Prefer an offset immediately following the matched timestamp so an earlier
	// UTC+0 requestTime in the same JSON body cannot hijack the timezone.
	tailEnd := idx[3] + 24
	if tailEnd > len(text) {
		tailEnd = len(text)
	}
	tz := resetOffsetRe.FindStringSubmatch(text[idx[3]:tailEnd])
	if len(tz) < 2 {
		tz = resetOffsetRe.FindStringSubmatch(text)
	}
	if len(tz) >= 2 {
		var hours, minutes int
		_, _ = fmt.Sscanf(tz[1], "%d", &hours)
		if len(tz) >= 3 && tz[2] != "" {
			_, _ = fmt.Sscanf(tz[2], "%d", &minutes)
		}
		if hours >= -14 && hours <= 14 && minutes >= 0 && minutes < 60 {
			offset := hours*3600 + minutes*60
			if hours < 0 {
				offset = hours*3600 - minutes*60
			}
			loc = time.FixedZone("UTC-parsed", offset)
		}
	}

	t, err := time.ParseInLocation("2006-01-02 15:04:05", stamp, loc)
	if err != nil {
		return 0
	}
	epoch := t.Unix()
	if epoch <= now || epoch > rateLimitMaxTS {
		return 0
	}
	return epoch
}

// ParseRetryAfterBody extracts retry_policy.retry_after (or top-level
// retry_after) seconds from an upstream JSON 429 body (e.g. code 14003).
func ParseRetryAfterBody(body string) (time.Duration, bool) {
	if strings.TrimSpace(body) == "" {
		return 0, false
	}
	var env struct {
		RetryAfter  flexFloat `json:"retry_after"`
		RetryPolicy struct {
			RetryAfter flexFloat `json:"retry_after"`
		} `json:"retry_policy"`
	}
	var sec float64
	if json.Unmarshal([]byte(body), &env) == nil {
		if env.RetryPolicy.RetryAfter.set {
			sec = env.RetryPolicy.RetryAfter.val
		} else if env.RetryAfter.set {
			sec = env.RetryAfter.val
		}
	}
	if sec <= 0 {
		if m := retryAfterRe.FindStringSubmatch(body); len(m) >= 2 {
			var n int
			if _, err := fmt.Sscanf(m[1], "%d", &n); err == nil && n > 0 {
				sec = float64(n)
			}
		}
	}
	if sec <= 0 {
		return 0, false
	}
	if sec > 3600 {
		sec = 3600
	}
	d := time.Duration(math.Ceil(sec)) * time.Second
	return d, true
}

func isRevocationError(status int, body string) string {
	if status != http.StatusBadRequest && status != http.StatusUnauthorized {
		return ""
	}
	low := strings.ToLower(body)
	revoked := revokedRe.MatchString(body) || strings.Contains(low, "externalrevocation")
	if !revoked {
		return ""
	}
	var parts []string
	if code12153Re.MatchString(body) {
		parts = append(parts, "12153")
	}
	if strings.Contains(low, "invalid_grant") {
		parts = append(parts, "invalid_grant")
	}
	if revokedRe.MatchString(body) {
		parts = append(parts, "refresh token revoked")
	}
	if strings.Contains(low, "externalrevocation") {
		parts = append(parts, "externalRevocation")
	}
	return fmt.Sprintf("HTTP %d: %s", status, strings.Join(parts, " "))
}

func (p *Pool) Refresh(ctx context.Context, uid string, force bool) (*Account, error) {
	rt := p.ensureRuntime(uid)
	rt.refreshMu.Lock()
	defer rt.refreshMu.Unlock()

	a, ok := p.Get(uid)
	if !ok {
		return nil, errors.New("账号不存在")
	}
	if a.RefreshRevoked && !force {
		return nil, ErrRevoked
	}
	if a.RefreshToken == "" {
		return nil, errors.New("缺少 refreshToken，请重新导入")
	}
	if !force && a.ExpiresAt > time.Now().Unix()+120 {
		return a, nil
	}

	cfg := p.cfg.Snapshot()
	if a.IsDesktopChannel() {
		url := protocol.DesktopRefreshURLWithOverride(cfg.DesktopUpstream)
		hdr := protocol.BuildDesktopRefreshHeaders(protocol.DesktopRefreshHeaderParams{
			Domain:       a.Domain,
			UID:          a.UID,
			AccessToken:  a.AccessToken,
			RefreshToken: a.RefreshToken,
			EnterpriseID: a.EnterpriseID,
			DeviceID:     a.DeviceID,
			MachineID:    a.MachineID,
		})
		return p.refreshRequest(ctx, uid, a, url, hdr, "")
	}
	devTok, devSrc, devPlat := p.ResolveDeviceTokenWithPlatformContext(ctx, a)
	if devTok == "" && strings.ToLower(strings.TrimSpace(a.Realm)) != "intl" {
		return nil, ErrMissingDeviceToken
	}
	if err := p.CheckDeviceTokenCollision(uid, devTok, devSrc); err != nil {
		p.NoteError(uid, err.Error())
		return nil, err
	}
	dtDiag := fmt.Sprintf("%s %s", devSrc, DeviceTokenFingerprint(devTok))
	effPlat, effOS := protocol.AlignPlatformForDeviceToken(a.ClientPlatform, a.OS, devPlat, devTok != "")
	url := protocol.RefreshBase(a.Realm, a.Domain, cfg.CNChatUpstream) + protocol.RefreshPath
	hdr := protocol.BuildRefreshHeaders(protocol.RefreshHeaderParams{
		Realm:             a.Realm,
		Domain:            a.Domain,
		UID:               a.UID,
		RefreshToken:      a.RefreshToken,
		EnterpriseID:      a.EnterpriseID,
		ClientVersion:     a.ClientVersion,
		ClientPlatform:    effPlat,
		ClientProduct:     a.ClientProduct,
		OS:                effOS,
		AuthRefreshSource: a.AuthRefreshSource,
		DeviceToken:       devTok,
	})
	return p.refreshRequest(ctx, uid, a, url, hdr, dtDiag)
}

func (p *Pool) refreshRequest(ctx context.Context, uid string, a *Account, url string, hdr http.Header, dtDiag string) (*Account, error) {
	rt := p.ensureRuntime(uid)
	resp, err := p.DoRequest(ctx, a, http.MethodPost, url, hdr, []byte("{}"), 30*time.Second, false)
	if err != nil {
		p.NoteError(uid, "刷新失败: "+err.Error())
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := readResponseBody(resp, 1<<20)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		if reason := isRevocationError(resp.StatusCode, string(raw)); reason != "" {
			now := time.Now().Unix()
			p.mu.Lock()
			if live := p.accounts[uid]; live != nil {
				live.RefreshRevoked = true
				live.RevokedAt = now
				live.Enabled = false
				live.LastAuthError = reason
				_ = p.saveAccount(live)
				holdSec := p.cfg.Snapshot().RestrictionHoldSeconds
				if holdSec > 0 {
					p.holdUntil[strings.ToLower(live.Realm)] = now + int64(holdSec)
				}
			}
			p.mu.Unlock()
			p.NoteError(uid, reason)
			return nil, fmt.Errorf("%w (%s | dt=%s)", ErrRevoked, reason, dtDiag)
		}
		msg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, truncate(string(raw), 180))
		p.NoteError(uid, "刷新失败: "+msg)
		return nil, errors.New(msg)
	}

	var envelope struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, err
	}
	var cred struct {
		AccessToken  string          `json:"accessToken"`
		RefreshToken string          `json:"refreshToken"`
		ExpiresAt    json.RawMessage `json:"expiresAt"`
		Data         json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(envelope.Data, &cred)
	if cred.AccessToken == "" && len(cred.Data) > 0 {
		_ = json.Unmarshal(cred.Data, &cred)
	}
	if cred.AccessToken == "" {
		msg := fallbackStr(envelope.Msg, "刷新响应缺少 accessToken")
		p.NoteError(uid, msg)
		return nil, errors.New(msg)
	}

	claims := parseJWTClaims(cred.AccessToken)
	exp := parseEpoch(cred.ExpiresAt)
	if exp == 0 {
		exp = parseEpoch(claims.Exp)
	}

	now := time.Now().Unix()
	p.mu.Lock()
	live := p.accounts[uid]
	if live != nil {
		live.AccessToken = cred.AccessToken
		if cred.RefreshToken != "" {
			live.RefreshToken = cred.RefreshToken
		}
		if exp > 0 {
			live.ExpiresAt = exp
		}
		live.RefreshRevoked = false
		live.RevokedAt = 0
		live.LastAuthError = ""
		live.LastRefreshedAt = now
		_ = p.saveAccount(live)
		cp := *live
		p.mu.Unlock()
		// Token refresh is not a successful chat call: clear the error only, keep LastSuccessAt untouched.
		rt.mu.Lock()
		rt.lastError = ""
		rt.lastErrorAt = 0
		rt.mu.Unlock()
		return &cp, nil
	}
	p.mu.Unlock()
	return a, nil
}

// FetchCredits calls ONLY /billing/meter/get-user-resource-summary with pure CLI headers.
func (p *Pool) FetchCredits(ctx context.Context, uid string) (*CreditSummary, error) {
	a, ok := p.Get(uid)
	if !ok {
		return nil, errors.New("账号不存在")
	}
	if a.Banned {
		return nil, ErrAccountBanned
	}
	now := time.Now().Unix()
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	if rt.lastCreditsAt > 0 {
		elapsed := now - rt.lastCreditsAt
		coolSec := int64(creditsProbeCooldown / time.Second)
		if elapsed < coolSec {
			rem := coolSec - elapsed
			rt.mu.Unlock()
			return nil, fmt.Errorf("%w（剩余 %ds）", ErrCreditsCooldown, rem)
		}
	}
	rt.lastCreditsAt = now
	rt.mu.Unlock()
	cfg := p.cfg.Snapshot()
	desktop := a.IsDesktopChannel()
	url := protocol.UpstreamBase(a.Realm, cfg.CNChatUpstream) + protocol.ResourceSummaryPath
	if desktop {
		url = protocol.DesktopBillingURLWithOverride(cfg.DesktopUpstream)
	}

	doCall := func(tok string) (*http.Response, []byte, error) {
		var hdr http.Header
		if desktop {
			hdr = protocol.BuildDesktopBillingHeaders(protocol.DesktopBillingHeaderParams{
				Domain:       a.Domain,
				UID:          a.UID,
				AccessToken:  tok,
				EnterpriseID: a.EnterpriseID,
				DeviceID:     a.DeviceID,
				MachineID:    a.MachineID,
			})
		} else {
			hdr = protocol.BuildBillingHeaders(protocol.BillingHeaderParams{
				Realm:          a.Realm,
				Domain:         a.Domain,
				UID:            a.UID,
				AccessToken:    tok,
				EnterpriseID:   a.EnterpriseID,
				ClientVersion:  a.ClientVersion,
				ClientPlatform: a.ClientPlatform,
				ClientProduct:  a.ClientProduct,
				OS:             a.OS,
			})
		}
		resp, err := p.DoRequest(ctx, a, http.MethodPost, url, hdr, []byte("{}"), 20*time.Second, false)
		if err != nil {
			return nil, nil, err
		}
		defer resp.Body.Close()
		raw, err := readResponseBody(resp, 1<<20)
		return resp, raw, err
	}

	resp, raw, err := doCall(a.AccessToken)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized && a.RefreshToken != "" {
		refreshed, rErr := p.Refresh(ctx, uid, true)
		if rErr != nil {
			return nil, rErr
		}
		resp, raw, err = doCall(refreshed.AccessToken)
		if err != nil {
			return nil, err
		}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(raw), 180))
	}

	var envelope struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			IsPaidUser   bool      `json:"IsPaidUser"`
			TotalCredits flexFloat `json:"TotalCredits"`
			Packages     []struct {
				CycleTotalCapacity  flexFloat `json:"CycleTotalCapacity"`
				TotalCapacity       flexFloat `json:"TotalCapacity"`
				Total               flexFloat `json:"Total"`
				CycleUsedCapacity   flexFloat `json:"CycleUsedCapacity"`
				UsedCapacity        flexFloat `json:"UsedCapacity"`
				Used                flexFloat `json:"Used"`
				CycleRemainCapacity flexFloat `json:"CycleRemainCapacity"`
				RemainCapacity      flexFloat `json:"RemainCapacity"`
			} `json:"Packages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, err
	}
	if envelope.Code != 0 {
		return nil, errors.New(fallbackStr(envelope.Msg, fmt.Sprintf("code %d", envelope.Code)))
	}
	var total, used, remain float64
	for _, pkg := range envelope.Data.Packages {
		tVal, hasT := firstFlexFloat(pkg.CycleTotalCapacity, pkg.TotalCapacity, pkg.Total)
		uVal, hasU := firstFlexFloat(pkg.CycleUsedCapacity, pkg.UsedCapacity, pkg.Used)
		rVal, hasR := firstFlexFloat(pkg.CycleRemainCapacity, pkg.RemainCapacity)
		if !hasR && hasT && tVal > 0 {
			if uVal < tVal {
				rVal = tVal - uVal
			} else {
				rVal = 0
			}
		}
		if !hasU && hasT && tVal > 0 {
			if rVal < tVal {
				uVal = tVal - rVal
			} else {
				uVal = 0
			}
		}
		total += tVal
		used += uVal
		remain += rVal
	}
	if len(envelope.Data.Packages) == 0 && envelope.Data.TotalCredits.set {
		total = envelope.Data.TotalCredits.val
		remain = envelope.Data.TotalCredits.val
		used = 0
	}
	summary := &CreditSummary{
		Remain:     round2(remain),
		Used:       round2(used),
		Size:       round2(total),
		IsPaidUser: envelope.Data.IsPaidUser,
		UpdatedAt:  time.Now().Unix(),
	}

	const maxCreditHistory = 50
	p.mu.Lock()
	if live := p.accounts[uid]; live != nil {
		prevRemain := 0.0
		hasPrev := false
		if n := len(live.CreditHistory); n > 0 {
			prevRemain = live.CreditHistory[n-1].Remain
			hasPrev = true
		} else if live.Credits != nil {
			prevRemain = live.Credits.Remain
			hasPrev = true
		}
		item := CreditHistoryItem{
			Remain:     summary.Remain,
			Used:       summary.Used,
			Size:       summary.Size,
			IsPaidUser: summary.IsPaidUser,
			At:         summary.UpdatedAt,
		}
		if hasPrev {
			item.Delta = round2Signed(summary.Remain - prevRemain)
		}
		live.Credits = summary
		live.CreditHistory = append(live.CreditHistory, item)
		if len(live.CreditHistory) > maxCreditHistory {
			live.CreditHistory = append([]CreditHistoryItem(nil), live.CreditHistory[len(live.CreditHistory)-maxCreditHistory:]...)
		}
		_ = p.saveAccount(live)
	}
	p.mu.Unlock()
	if summary.Remain > 0 {
		rt := p.ensureRuntime(uid)
		rt.mu.Lock()
		rt.balanceUntil = 0
		rt.mu.Unlock()
	}
	return summary, nil
}

func (p *Pool) Views() []AccountView {
	now := time.Now().Unix()
	p.mu.RLock()
	list := make([]*Account, 0, len(p.accounts))
	for _, a := range p.accounts {
		cp := *a
		if a.Credits != nil {
			c := *a.Credits
			cp.Credits = &c
		}
		list = append(list, &cp)
	}
	p.mu.RUnlock()

	sort.Slice(list, func(i, j int) bool {
		if list[i].Realm != list[j].Realm {
			return list[i].Realm < list[j].Realm
		}
		if list[i].AddedAt != list[j].AddedAt {
			return list[i].AddedAt < list[j].AddedAt
		}
		return list[i].UID < list[j].UID
	})

	views := make([]AccountView, 0, len(list))
	for _, a := range list {
		rt := p.ensureRuntime(a.UID)
		rt.mu.Lock()
		inflight := rt.inflight
		balUntil := rt.balanceUntil
		lastErr := rt.lastError
		lastErrAt := rt.lastErrorAt
		lastSuccAt := rt.lastSuccessAt
		cds := make(map[string]int64)
		var cdDetails []ModelCooldownView
		for m, ts := range rt.modelCooldowns {
			if ts > now {
				cds[m] = ts
				meta := rt.modelCooldownMeta[m]
				meta.Model = m
				meta.ResetAt = ts
				cdDetails = append(cdDetails, meta)
			}
		}
		sort.Slice(cdDetails, func(i, j int) bool {
			if cdDetails[i].IsCap != cdDetails[j].IsCap {
				return cdDetails[i].IsCap
			}
			if cdDetails[i].ResetAt != cdDetails[j].ResetAt {
				return cdDetails[i].ResetAt < cdDetails[j].ResetAt
			}
			return cdDetails[i].Model < cdDetails[j].Model
		})
		rt.mu.Unlock()
		if a.LastSuccessAt > lastSuccAt {
			lastSuccAt = a.LastSuccessAt
		}

		status := "ready"
		switch {
		case a.Banned:
			status = "banned"
		case a.RefreshRevoked:
			status = "revoked"
		case !a.Enabled:
			status = "disabled"
		case balUntil > now:
			status = "empty"
		case len(cds) > 0:
			status = "cooling"
		case a.ExpiresAt > 0 && a.ExpiresAt <= now:
			status = "expired"
		}

		devTok, devTokSrc, devPlat := p.ResolveDeviceTokenCached(a)
		effPlat, effOS := protocol.AlignPlatformForDeviceToken(a.ClientPlatform, a.OS, devPlat, devTok != "")
		turingMode := "linux_none"
		switch {
		case devTokSrc == "pushed_account" || devTokSrc == "file_token" || devTokSrc == "pushed_global" || devTokSrc == "own_token" || strings.HasPrefix(devTokSrc, "feeder:"):
			turingMode = devTokSrc
		case strings.HasPrefix(devTokSrc, "feeder_unavailable:"):
			turingMode = "feeder_pending"
		case strings.ToLower(strings.TrimSpace(a.Realm)) != "intl":
			turingMode = "blocked_no_token"
		case a.ClientPlatform == "windows" || a.ClientPlatform == "macos":
			turingMode = "error_100005"
		}

		adapter := protocol.AdapterFor(a.AuthChannel, a.ProtocolRev, a.TuringChannel)
		chanProf := adapter.Profile()
		preview := adapter.PreviewHeaders(protocol.PreviewHeaderParams{
			Realm:          a.Realm,
			Domain:         a.Domain,
			UID:            a.UID,
			AccessToken:    a.AccessToken,
			EnterpriseID:   a.EnterpriseID,
			ClientVersion:  a.ClientVersion,
			ClientPlatform: effPlat,
			ClientProduct:  a.ClientProduct,
			OS:             effOS,
			Arch:           a.Arch,
			NodeVersion:    p.NodeVersion(),
			DeviceID:       a.DeviceID,
			MachineID:      a.MachineID,
			DeviceToken:    devTok,
		})

		eff := maskProxyURL(p.effectiveProxy(a))
		views = append(views, AccountView{
			UID:               a.UID,
			Nickname:          fallbackStr(a.Nickname, truncate(a.UID, 10)),
			Realm:             a.Realm,
			Domain:            a.Domain,
			ExpiresAt:         a.ExpiresAt,
			HasRefreshToken:   a.RefreshToken != "",
			HasDeviceToken:    devTok != "",
			EnterpriseID:      a.EnterpriseID,
			DeviceID:          a.DeviceID,
			DeviceName:        a.DeviceName,
			ClientVersion:     fallbackStr(a.ClientVersion, chanProf.Version),
			ClientPlatform:    protocol.NormalizePlatform(fallbackStr(a.ClientPlatform, chanProf.DefaultClientPlatform)),
			ClientProduct:     fallbackStr(a.ClientProduct, chanProf.ClientProduct),
			AuthRefreshSource: fallbackStr(a.AuthRefreshSource, chanProf.AuthRefreshSource),
			AuthChannel:       a.AuthChannel,
			TuringChannel:     a.TuringChannel,
			IsCLIChannel:      a.IsCLIChannel(),
			OS:                fallbackStr(a.OS, chanProf.DefaultOS),
			Arch:              fallbackStr(a.Arch, chanProf.DefaultArch),
			ProtocolRev:       a.ProtocolRev,
			ProxySlot:         a.ProxySlot,
			ProxyURL:          a.ProxyURL,
			EffectiveProxy:    eff,
			Priority:          a.Priority,
			Enabled:           a.Enabled,
			Banned:            a.Banned,
			BannedAt:          a.BannedAt,
			BannedReason:      a.BannedReason,
			RefreshRevoked:    a.RefreshRevoked,
			RevokedAt:         a.RevokedAt,
			LastAuthError:     a.LastAuthError,
			LastRefreshedAt:   a.LastRefreshedAt,
			LastSuccessAt:     lastSuccAt,
			LastError:         lastErr,
			LastErrorAt:       lastErrAt,
			Credits:           a.Credits,
			CreditHistory:     cloneCreditHistory(a.CreditHistory),
			Note:              a.Note,
			Inflight:             inflight,
			BalanceUntil:         balUntil,
			ModelCooldowns:       cds,
			ModelCooldownDetails: cdDetails,
			Status:               status,
			TuringMode:        turingMode,
			PreviewHeaders:    preview,
			AddedAt:           a.AddedAt,
			LastImportedAt:    a.LastImportedAt,
			UpdatedAt:         a.UpdatedAt,
		})
	}
	return views
}

func maskProxyURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "直连"
	}
	schemeEnd := strings.Index(s, "://")
	if schemeEnd < 0 {
		return s
	}
	rest := s[schemeEnd+3:]
	at := strings.LastIndexByte(rest, '@')
	if at < 0 {
		return s
	}
	return s[:schemeEnd+3] + "***@" + rest[at+1:]
}

func readResponseBody(resp *http.Response, limit int64) ([]byte, error) {
	var reader io.Reader = resp.Body
	if strings.EqualFold(strings.TrimSpace(resp.Header.Get("Content-Encoding")), "gzip") && resp.Body != nil {
		zr, err := gzip.NewReader(resp.Body)
		if err == nil {
			defer zr.Close()
			reader = zr
		}
	}
	return io.ReadAll(io.LimitReader(reader, limit))
}

type flexFloat struct {
	val float64
	set bool
}

func (f *flexFloat) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*f = flexFloat{}
		return nil
	}
	if strings.HasPrefix(s, `"`) {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		if v, ok := parseNonNegFloat(str); ok {
			*f = flexFloat{val: v, set: true}
		} else {
			*f = flexFloat{}
		}
		return nil
	}
	var num json.Number
	if err := json.Unmarshal(data, &num); err != nil {
		return err
	}
	if v, ok := parseNonNegFloat(num); ok {
		*f = flexFloat{val: v, set: true}
	} else {
		*f = flexFloat{}
	}
	return nil
}

func firstFlexFloat(vals ...flexFloat) (float64, bool) {
	for _, v := range vals {
		if v.set {
			return v.val, true
		}
	}
	return 0, false
}

func round2(v float64) float64 {
	if v < 0 {
		return 0
	}
	return float64(int64(v*100+0.5)) / 100
}

func round2Signed(v float64) float64 {
	return math.Round(v*100) / 100
}

func cloneCreditHistory(src []CreditHistoryItem) []CreditHistoryItem {
	if len(src) == 0 {
		return nil
	}
	out := make([]CreditHistoryItem, len(src))
	copy(out, src)
	return out
}

func cloneModelCaps(src map[string]ModelCap) map[string]ModelCap {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]ModelCap, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func truncate(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "…"
}
