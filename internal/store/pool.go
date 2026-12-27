package store

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"codebuddy-cli-proxy/internal/config"
	"codebuddy-cli-proxy/internal/protocol"
	"codebuddy-cli-proxy/internal/proxy"
)

var (
	ErrNoAccount       = errors.New("当前没有可用账号")
	ErrPoolHold        = errors.New("该区域因命中 11140 风控暂停派发")
	ErrAccountBanned   = errors.New("账号已被上游封禁 (11140)")
	ErrRevoked         = errors.New("refresh token 已被上游吊销")
	ErrCreditsCooldown = errors.New("单号余额查询冷却中，避免高频调用非 CLI 计费接口")
	ErrSwitchCooldown  = errors.New("单号独占模式下正在切号冷却，避免同 IP 秒级切换账号")

	creditsProbeCooldown = 10 * time.Minute

	revokedRe       = regexp.MustCompile(`(?i)\brefresh[ _]token[ _]revoked\b`)
	code12153Re     = regexp.MustCompile(`\b12153\b`)
	code11140Re     = regexp.MustCompile(`"code"\s*:\s*"?11140"?`)
	cnTZ            = time.FixedZone("CST", 8*3600)
)

type runtimeState struct {
	mu             sync.Mutex
	refreshMu      sync.Mutex
	client         *http.Client
	clientProxyURL string
	inflight       int
	balanceUntil   int64
	lastCreditsAt  int64
	modelCooldowns map[string]int64
	lastError      string
}

type Pool struct {
	mu        sync.RWMutex
	dir       string
	cfg       *config.Manager
	accounts  map[string]*Account
	runtime   map[string]*runtimeState
	affinity     map[string]string
	activeUID    map[string]string
	lastSwitchAt map[string]int64
	holdUntil    map[string]int64
	cursor       int
}

func NewPool(dataDir string, cfg *config.Manager) (*Pool, error) {
	acctDir := filepath.Join(dataDir, "accounts")
	if err := os.MkdirAll(acctDir, 0700); err != nil {
		return nil, err
	}
	p := &Pool{
		dir:       acctDir,
		cfg:       cfg,
		accounts:  make(map[string]*Account),
		runtime:   make(map[string]*runtimeState),
		affinity:     make(map[string]string),
		activeUID:    make(map[string]string),
		lastSwitchAt: make(map[string]int64),
		holdUntil:    make(map[string]int64),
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
		if a.Arch == "" {
			a.Arch = "x64"
		}
		if a.ClientProduct == "" {
			a.ClientProduct = protocol.ClientProduct
		}
		if a.AuthRefreshSource == "" {
			a.AuthRefreshSource = "plugin"
		}
		if a.Domain == "" {
			a.Domain = protocol.DefaultDomain(a.Realm)
		}
		p.accounts[a.UID] = &a
		p.runtime[a.UID] = &runtimeState{modelCooldowns: make(map[string]int64)}
	}
	return nil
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
		rt = &runtimeState{modelCooldowns: make(map[string]int64)}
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
	return &cp, true
}

func (p *Pool) Import(accounts []*Account) (added, updated int, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, incoming := range accounts {
		if incoming.UID == "" {
			continue
		}
		if prev, exists := p.accounts[incoming.UID]; exists {
			incoming.AddedAt = prev.AddedAt
			if incoming.ProxySlot == "" {
				incoming.ProxySlot = prev.ProxySlot
			}
			if incoming.ProxyURL == "" {
				incoming.ProxyURL = prev.ProxyURL
			}
			if incoming.Note == "" {
				incoming.Note = prev.Note
			}
			if incoming.Credits == nil {
				incoming.Credits = prev.Credits
			}
			if prev.Banned {
				incoming.Banned = true
				incoming.BannedAt = prev.BannedAt
				incoming.Enabled = false
			}
			incoming.RefreshRevoked = false
			incoming.LastAuthError = ""
			p.accounts[incoming.UID] = incoming
			if err := p.saveAccount(incoming); err != nil {
				return added, updated, err
			}
			updated++
		} else {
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
	Note      *string `json:"note,omitempty"`
	Unban     *bool   `json:"unban,omitempty"`
}

func (p *Pool) Update(uid string, patch AccountPatch) (*Account, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	a, ok := p.accounts[uid]
	if !ok {
		return nil, errors.New("账号不存在")
	}
	prev := *a
	if patch.Enabled != nil {
		a.Enabled = *patch.Enabled
	}
	if patch.ProxySlot != nil {
		a.ProxySlot = strings.TrimSpace(*patch.ProxySlot)
	}
	if patch.ProxyURL != nil {
		a.ProxyURL = strings.TrimSpace(*patch.ProxyURL)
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
		a.Enabled = true
	}
	if err := p.saveAccount(a); err != nil {
		*a = prev
		return nil, err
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
	return nil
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
	defer p.mu.Unlock()
	if realm == "" {
		clear(p.holdUntil)
		return
	}
	delete(p.holdUntil, strings.ToLower(realm))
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
	sort.Strings(uids)
	if len(uids) == 0 {
		p.mu.Unlock()
		return nil, nil, ErrNoAccount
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
			rt = &runtimeState{modelCooldowns: make(map[string]int64)}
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
			})
		}
		return &cp, release
	}

	// Single-active mode (recommended without proxy IPs): keep all traffic on one active
	// account per realm and enforce a cooldown before rotating to a different account.
	if singleActive {
		prevActive := p.activeUID[r]
		if prevActive != "" {
			if acc, rel := tryAcquire(prevActive); acc != nil {
				p.mu.Unlock()
				return acc, rel, nil
			}
			// If the active account is simply busy (not excluded/banned/disabled/empty),
			// do not fan out to a second account on the same exit IP.
			if a := p.accounts[prevActive]; a != nil && !exclude[prevActive] && a.Enabled && !a.Banned && !a.RefreshRevoked && a.AccessToken != "" {
				if rt := p.runtime[prevActive]; rt != nil {
					rt.mu.Lock()
					busyOnly := rt.balanceUntil <= now && (model == "" || rt.modelCooldowns[model] <= now) && rt.inflight >= maxConc
					rt.mu.Unlock()
					if busyOnly {
						p.mu.Unlock()
						return nil, nil, ErrNoAccount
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
		start := p.cursor % len(uids)
		for off := 0; off < len(uids); off++ {
			idx := (start + off) % len(uids)
			uid := uids[idx]
			if acc, rel := tryAcquire(uid); acc != nil {
				p.cursor = (idx + 1) % len(uids)
				if prevActive != uid {
					p.activeUID[r] = uid
					p.lastSwitchAt[r] = now
				}
				p.mu.Unlock()
				return acc, rel, nil
			}
		}
		p.mu.Unlock()
		return nil, nil, ErrNoAccount
	}

	// Prefer sticky session account to maximize upstream prefix cache hits.
	if sk := strings.TrimSpace(sessionKey); sk != "" {
		if affUID := p.affinity[r+"|"+sk]; affUID != "" {
			if acc, rel := tryAcquire(affUID); acc != nil {
				p.mu.Unlock()
				return acc, rel, nil
			}
		}
	}

	start := p.cursor % len(uids)
	for off := 0; off < len(uids); off++ {
		idx := (start + off) % len(uids)
		uid := uids[idx]
		if acc, rel := tryAcquire(uid); acc != nil {
			p.cursor = (idx + 1) % len(uids)
			if sk := strings.TrimSpace(sessionKey); sk != "" {
				p.affinity[r+"|"+sk] = uid
				if len(p.affinity) > 2048 {
					clear(p.affinity)
				}
			}
			p.mu.Unlock()
			return acc, rel, nil
		}
	}
	p.mu.Unlock()
	return nil, nil, ErrNoAccount
}

func (p *Pool) NoteSuccess(uid, model string) {
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.lastError = ""
	if model != "" {
		delete(rt.modelCooldowns, model)
	}
}

func (p *Pool) NoteModelCooldown(uid, model string, wait time.Duration, reason string) {
	if wait <= 0 {
		wait = 60 * time.Second
	}
	until := time.Now().Add(wait).Unix()
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if model != "" && until > rt.modelCooldowns[model] {
		rt.modelCooldowns[model] = until
	}
	rt.lastError = truncate(reason, 200)
}

func nextCN4AM() int64 {
	now := time.Now().In(cnTZ)
	target := time.Date(now.Year(), now.Month(), now.Day(), 4, 0, 0, 0, cnTZ)
	if !target.After(now) {
		target = target.Add(24 * time.Hour)
	}
	return target.Unix()
}

func (p *Pool) NoteBalanceExhausted(uid, detail string) {
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	defer rt.mu.Unlock()
	until := nextCN4AM()
	if until > rt.balanceUntil {
		rt.balanceUntil = until
	}
	rt.lastError = "积分耗尽 (402/14018): " + truncate(detail, 140)
}

func (p *Pool) NoteBanned(uid, detail string) {
	p.mu.Lock()
	a, ok := p.accounts[uid]
	if ok {
		a.Banned = true
		a.BannedAt = time.Now().Unix()
		a.Enabled = false
		_ = p.saveAccount(a)
		holdSec := p.cfg.Snapshot().RestrictionHoldSeconds
		if holdSec > 0 {
			p.holdUntil[strings.ToLower(a.Realm)] = time.Now().Unix() + int64(holdSec)
		}
	}
	p.mu.Unlock()
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	rt.lastError = "上游风控封禁 (11140): " + truncate(detail, 140)
	rt.mu.Unlock()
}

func (p *Pool) NoteError(uid, msg string) {
	rt := p.ensureRuntime(uid)
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.lastError = truncate(msg, 200)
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

	cl, err := p.ClientFor(a, 30*time.Second)
	if err != nil {
		return nil, err
	}
	cfg := p.cfg.Snapshot()
	url := protocol.UpstreamBase(a.Realm, cfg.CNChatUpstream) + protocol.RefreshPath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader([]byte("{}")))
	if err != nil {
		return nil, err
	}
	req.Header = protocol.BuildRefreshHeaders(protocol.RefreshHeaderParams{
		Realm:             a.Realm,
		Domain:            a.Domain,
		UID:               a.UID,
		RefreshToken:      a.RefreshToken,
		EnterpriseID:      a.EnterpriseID,
		ClientVersion:     a.ClientVersion,
		ClientPlatform:    a.ClientPlatform,
		ClientProduct:     a.ClientProduct,
		OS:                a.OS,
		AuthRefreshSource: a.AuthRefreshSource,
		DeviceToken:       a.DeviceToken,
	})

	resp, err := cl.Do(req)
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
			p.mu.Lock()
			if live := p.accounts[uid]; live != nil {
				live.RefreshRevoked = true
				live.Enabled = false
				live.LastAuthError = reason
				_ = p.saveAccount(live)
				holdSec := p.cfg.Snapshot().RestrictionHoldSeconds
				if holdSec > 0 {
					p.holdUntil[strings.ToLower(live.Realm)] = time.Now().Unix() + int64(holdSec)
				}
			}
			p.mu.Unlock()
			p.NoteError(uid, reason)
			return nil, fmt.Errorf("%w (%s)", ErrRevoked, reason)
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
		live.LastAuthError = ""
		_ = p.saveAccount(live)
		cp := *live
		p.mu.Unlock()
		p.NoteSuccess(uid, "")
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
	cl, err := p.ClientFor(a, 20*time.Second)
	if err != nil {
		return nil, err
	}
	cfg := p.cfg.Snapshot()
	url := protocol.UpstreamBase(a.Realm, cfg.CNChatUpstream) + protocol.ResourceSummaryPath

	doCall := func(tok string) (*http.Response, []byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader([]byte("{}")))
		if err != nil {
			return nil, nil, err
		}
		req.Header = protocol.BuildBillingHeaders(protocol.BillingHeaderParams{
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
		resp, err := cl.Do(req)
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
			IsPaidUser bool `json:"IsPaidUser"`
			Packages   []struct {
				CycleTotalCapacity  float64 `json:"CycleTotalCapacity"`
				CycleUsedCapacity   float64 `json:"CycleUsedCapacity"`
				CycleRemainCapacity float64 `json:"CycleRemainCapacity"`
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
		total += pkg.CycleTotalCapacity
		used += pkg.CycleUsedCapacity
		remain += pkg.CycleRemainCapacity
	}
	summary := &CreditSummary{
		Remain:     round2(remain),
		Used:       round2(used),
		Size:       round2(total),
		IsPaidUser: envelope.Data.IsPaidUser,
		UpdatedAt:  time.Now().Unix(),
	}

	p.mu.Lock()
	if live := p.accounts[uid]; live != nil {
		live.Credits = summary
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
		return list[i].UID < list[j].UID
	})

	views := make([]AccountView, 0, len(list))
	for _, a := range list {
		rt := p.ensureRuntime(a.UID)
		rt.mu.Lock()
		inflight := rt.inflight
		balUntil := rt.balanceUntil
		lastErr := rt.lastError
		cds := make(map[string]int64)
		for m, ts := range rt.modelCooldowns {
			if ts > now {
				cds[m] = ts
			}
		}
		rt.mu.Unlock()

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

		turingMode := "linux_none"
		if a.DeviceToken != "" {
			turingMode = "own_token"
		} else if a.ClientPlatform == "windows" || a.ClientPlatform == "macos" {
			turingMode = "error_100005"
		}

		preview := protocol.PreviewHeaders(protocol.ChatHeaderParams{
			Realm:          a.Realm,
			Domain:         a.Domain,
			UID:            a.UID,
			AccessToken:    a.AccessToken,
			EnterpriseID:   a.EnterpriseID,
			ClientVersion:  a.ClientVersion,
			ClientPlatform: a.ClientPlatform,
			ClientProduct:  a.ClientProduct,
			OS:             a.OS,
			Arch:           a.Arch,
			DeviceToken:    a.DeviceToken,
		})

		eff := maskProxyURL(p.effectiveProxy(a))
		views = append(views, AccountView{
			UID:               a.UID,
			Nickname:          fallbackStr(a.Nickname, truncate(a.UID, 10)),
			Realm:             a.Realm,
			Domain:            a.Domain,
			ExpiresAt:         a.ExpiresAt,
			HasRefreshToken:   a.RefreshToken != "",
			HasDeviceToken:    a.DeviceToken != "",
			EnterpriseID:      a.EnterpriseID,
			DeviceID:          a.DeviceID,
			DeviceName:        a.DeviceName,
			ClientVersion:     fallbackStr(a.ClientVersion, protocol.CLIVersion),
			ClientPlatform:    protocol.NormalizePlatform(a.ClientPlatform),
			ClientProduct:     fallbackStr(a.ClientProduct, protocol.ClientProduct),
			AuthRefreshSource: fallbackStr(a.AuthRefreshSource, "plugin"),
			OS:                fallbackStr(a.OS, "linux"),
			Arch:              fallbackStr(a.Arch, "x64"),
			ProtocolRev:       a.ProtocolRev,
			ProxySlot:         a.ProxySlot,
			ProxyURL:          a.ProxyURL,
			EffectiveProxy:    eff,
			Enabled:           a.Enabled,
			Banned:            a.Banned,
			BannedAt:          a.BannedAt,
			RefreshRevoked:    a.RefreshRevoked,
			LastAuthError:     a.LastAuthError,
			LastError:         lastErr,
			Credits:           a.Credits,
			Note:              a.Note,
			Inflight:          inflight,
			BalanceUntil:      balUntil,
			ModelCooldowns:    cds,
			Status:            status,
			TuringMode:        turingMode,
			PreviewHeaders:    preview,
			AddedAt:           a.AddedAt,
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

func round2(v float64) float64 {
	if v < 0 {
		return 0
	}
	return float64(int64(v*100+0.5)) / 100
}

func truncate(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "…"
}
