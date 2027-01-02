package config

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	DefaultListenAddr             = "127.0.0.1:8790"
	DefaultRealm                  = "cn"
	DefaultScheduleMode           = "round_robin"
	DefaultSwitchCooldownSeconds  = 60
	// 实测高并发易触发上游掉线（2027-01-01 运营实测：1 最稳），默认设为 1。
	DefaultMaxConcurrentPerAcct   = 1
	DefaultQueueWaitSeconds       = 30
	DefaultQueueMaxSize           = 32
	DefaultRestrictionHoldSeconds = 300
	passwordHashRounds            = 12000
	pbkdf2Rounds                  = 120000
	pbkdf2Prefix                  = "pbkdf2_sha256"
)

type APIKey struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Key       string `json:"key"`
	Realm     string `json:"realm,omitempty"`
	Enabled   bool   `json:"enabled"`
	CreatedAt int64  `json:"createdAt"`
}

type ProxySlot struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
}

// DeviceTokenFeeder points at one feeder source: either an HTTP endpoint
// (recommended for remote containers, optional apiKey sent as Bearer and
// X-Feeder-Key) or a local token file / directory path.
type DeviceTokenFeeder struct {
	Name        string   `json:"name"`
	URL         string   `json:"url,omitempty"`
	APIKey      string   `json:"apiKey,omitempty"`
	Path        string   `json:"path,omitempty"`
	UIDs        []string `json:"uids,omitempty"`
	UIDPrefixes []string `json:"uidPrefixes,omitempty"`
	Enabled     *bool    `json:"enabled,omitempty"`
}

// DeviceTokenFeederView is the redacted view returned by admin APIs (no raw apiKey).
type DeviceTokenFeederView struct {
	Name        string   `json:"name"`
	URL         string   `json:"url,omitempty"`
	HasAPIKey   bool     `json:"hasApiKey"`
	Path        string   `json:"path,omitempty"`
	UIDs        []string `json:"uids,omitempty"`
	UIDPrefixes []string `json:"uidPrefixes,omitempty"`
	Enabled     bool     `json:"enabled"`
}

type Config struct {
	ListenAddr              string              `json:"listenAddr"`
	DefaultRealm            string              `json:"defaultRealm"`
	ScheduleMode            string              `json:"scheduleMode"`
	SwitchCooldownSeconds   int                 `json:"switchCooldownSeconds"`
	PanelPasswordHash       string              `json:"panelPasswordHash"`
	PanelPasswordDefault    bool                `json:"panelPasswordDefault"`
	APIKeys                 []APIKey            `json:"apiKeys"`
	ProxySlots              []ProxySlot         `json:"proxySlots"`
	MaxConcurrentPerAccount int                 `json:"maxConcurrentPerAccount"`
	QueueWaitSeconds        int                 `json:"queueWaitSeconds"`
	QueueMaxSize            int                 `json:"queueMaxSize"`
	RestrictionHoldSeconds  int                 `json:"restrictionHoldSeconds"`
	CNChatUpstream          string              `json:"cnChatUpstream,omitempty"`
	DesktopUpstream         string              `json:"desktopUpstream,omitempty"`
	DeviceTokenFile         string              `json:"deviceTokenFile,omitempty"`
	DeviceTokenIntl         bool                `json:"deviceTokenIntl,omitempty"`
	DeviceTokenFeeders      []DeviceTokenFeeder `json:"deviceTokenFeeders,omitempty"`
	DefaultFeeder           string              `json:"defaultFeeder,omitempty"`
	UpdateAutoCheck         bool                `json:"updateAutoCheck,omitempty"`
	UpdateProxySlot         string              `json:"updateProxySlot,omitempty"`
	UpdateGitHubToken       string              `json:"updateGithubToken,omitempty"`
}

type Manager struct {
	mu   sync.RWMutex
	path string
	cfg  Config
}

func Load(dataDir string) (*Manager, bool, error) {
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, false, fmt.Errorf("create data dir: %w", err)
	}
	path := filepath.Join(dataDir, "config.json")
	m := &Manager{path: path}
	created := false

	raw, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, false, fmt.Errorf("read config: %w", err)
		}
		created = true
		cfg, err := defaultConfig()
		if err != nil {
			return nil, false, err
		}
		m.cfg = cfg
	} else {
		var cfg Config
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return nil, false, fmt.Errorf("parse config: %w", err)
		}
		var rawKeys map[string]json.RawMessage
		_ = json.Unmarshal(raw, &rawKeys)
		if _, ok := rawKeys["queueWaitSeconds"]; !ok {
			cfg.QueueWaitSeconds = DefaultQueueWaitSeconds
		}
		if _, ok := rawKeys["queueMaxSize"]; !ok {
			cfg.QueueMaxSize = DefaultQueueMaxSize
		}
		m.cfg = normalizeConfig(cfg)
	}

	if envAddr := Env("WBP_LISTEN_ADDR", "CCP_LISTEN_ADDR"); envAddr != "" {
		m.cfg.ListenAddr = envAddr
	}
	if envPass := Env("WBP_PANEL_PASSWORD", "CCP_PANEL_PASSWORD"); envPass != "" {
		h, err := HashPassword(envPass)
		if err != nil {
			return nil, false, err
		}
		m.cfg.PanelPasswordHash = h
		m.cfg.PanelPasswordDefault = false
	}
	if envCN := Env("WBP_CN_CHAT_UPSTREAM", "CCP_CN_CHAT_UPSTREAM"); envCN != "" {
		m.cfg.CNChatUpstream = strings.TrimRight(envCN, "/")
	}
	if envDesktop := Env("WBP_DESKTOP_UPSTREAM", "CCP_DESKTOP_UPSTREAM"); envDesktop != "" {
		m.cfg.DesktopUpstream = strings.TrimRight(envDesktop, "/")
	}
	if envDTFile := Env("WBP_DEVICE_TOKEN_FILE", "CCP_DEVICE_TOKEN_FILE"); envDTFile != "" {
		m.cfg.DeviceTokenFile = envDTFile
	}
	if envDTIntl := strings.ToLower(Env("WBP_DEVICE_TOKEN_INTL", "CCP_DEVICE_TOKEN_INTL")); envDTIntl == "1" || envDTIntl == "true" || envDTIntl == "yes" {
		m.cfg.DeviceTokenIntl = true
	}

	if created || len(m.cfg.APIKeys) == 0 || m.cfg.PanelPasswordHash == "" {
		if m.cfg.PanelPasswordHash == "" {
			h, err := HashPassword("admin")
			if err != nil {
				return nil, false, err
			}
			m.cfg.PanelPasswordHash = h
			m.cfg.PanelPasswordDefault = true
		}
		if len(m.cfg.APIKeys) == 0 {
			m.cfg.APIKeys = []APIKey{newAPIKey("默认密钥", "")}
		}
		if err := m.saveLocked(); err != nil {
			return nil, false, err
		}
	}
	return m, created, nil
}

func defaultConfig() (Config, error) {
	hash, err := HashPassword("admin")
	if err != nil {
		return Config{}, err
	}
	return Config{
		ListenAddr:              DefaultListenAddr,
		DefaultRealm:            DefaultRealm,
		ScheduleMode:            DefaultScheduleMode,
		SwitchCooldownSeconds:   DefaultSwitchCooldownSeconds,
		PanelPasswordHash:       hash,
		PanelPasswordDefault:    true,
		APIKeys:                 []APIKey{newAPIKey("默认密钥", "")},
		ProxySlots:              []ProxySlot{},
		MaxConcurrentPerAccount: DefaultMaxConcurrentPerAcct,
		QueueWaitSeconds:        DefaultQueueWaitSeconds,
		QueueMaxSize:            DefaultQueueMaxSize,
		RestrictionHoldSeconds:  DefaultRestrictionHoldSeconds,
	}, nil
}

func normalizeConfig(cfg Config) Config {
	if strings.TrimSpace(cfg.ListenAddr) == "" {
		cfg.ListenAddr = DefaultListenAddr
	}
	r := strings.ToLower(strings.TrimSpace(cfg.DefaultRealm))
	if r != "cn" && r != "intl" {
		r = DefaultRealm
	}
	cfg.DefaultRealm = r
	sm := strings.ToLower(strings.TrimSpace(cfg.ScheduleMode))
	if sm != "single_active" && sm != "round_robin" {
		sm = DefaultScheduleMode
	}
	cfg.ScheduleMode = sm
	if cfg.SwitchCooldownSeconds < 0 || cfg.SwitchCooldownSeconds > 3600 {
		cfg.SwitchCooldownSeconds = DefaultSwitchCooldownSeconds
	}
	if cfg.MaxConcurrentPerAccount <= 0 || cfg.MaxConcurrentPerAccount > 10 {
		cfg.MaxConcurrentPerAccount = DefaultMaxConcurrentPerAcct
	}
	if cfg.QueueWaitSeconds < 0 || cfg.QueueWaitSeconds > 300 {
		cfg.QueueWaitSeconds = DefaultQueueWaitSeconds
	}
	if cfg.QueueMaxSize < 0 || cfg.QueueMaxSize > 200 {
		cfg.QueueMaxSize = DefaultQueueMaxSize
	}
	if cfg.RestrictionHoldSeconds < 0 || cfg.RestrictionHoldSeconds > 86400 {
		cfg.RestrictionHoldSeconds = DefaultRestrictionHoldSeconds
	}
	if cfg.APIKeys == nil {
		cfg.APIKeys = []APIKey{}
	}
	if cfg.ProxySlots == nil {
		cfg.ProxySlots = []ProxySlot{}
	}
	cfg.CNChatUpstream = strings.TrimRight(strings.TrimSpace(cfg.CNChatUpstream), "/")
	cfg.DesktopUpstream = strings.TrimRight(strings.TrimSpace(cfg.DesktopUpstream), "/")
	cfg.DeviceTokenFile = strings.TrimSpace(cfg.DeviceTokenFile)
	cfg.DefaultFeeder = strings.TrimSpace(cfg.DefaultFeeder)
	cfg.UpdateProxySlot = strings.TrimSpace(cfg.UpdateProxySlot)
	cfg.UpdateGitHubToken = strings.TrimSpace(cfg.UpdateGitHubToken)
	return cfg
}

func newAPIKey(name, realm string) APIKey {
	id := randomHex(6)
	secret := randomHex(18)
	r := strings.ToLower(strings.TrimSpace(realm))
	if r != "cn" && r != "intl" {
		r = ""
	}
	return APIKey{
		ID:        id,
		Name:      strings.TrimSpace(name),
		Key:       "sk-ccp-" + secret,
		Realm:     r,
		Enabled:   true,
		CreatedAt: time.Now().Unix(),
	}
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	digest := pbkdf2HMACSHA256([]byte(password), salt, pbkdf2Rounds, 32)
	return fmt.Sprintf("%s$%d$%s$%s", pbkdf2Prefix, pbkdf2Rounds, hex.EncodeToString(salt), hex.EncodeToString(digest)), nil
}

func VerifyPassword(stored, password string) bool {
	s := strings.TrimSpace(stored)
	if strings.HasPrefix(s, pbkdf2Prefix+"$") {
		parts := strings.Split(s, "$")
		if len(parts) != 4 {
			return false
		}
		var rounds int
		if _, err := fmt.Sscanf(parts[1], "%d", &rounds); err != nil || rounds < 10000 || rounds > 2000000 {
			return false
		}
		salt, err := hex.DecodeString(parts[2])
		if err != nil || len(salt) == 0 {
			return false
		}
		want, err := hex.DecodeString(parts[3])
		if err != nil || len(want) == 0 {
			return false
		}
		got := pbkdf2HMACSHA256([]byte(password), salt, rounds, len(want))
		return subtle.ConstantTimeCompare(got, want) == 1
	}
	// Legacy format fallback (transparently upgraded on login)
	saltHex, hashHex, ok := strings.Cut(s, ":")
	if !ok {
		return false
	}
	salt, err := hex.DecodeString(saltHex)
	if err != nil || len(salt) == 0 {
		return false
	}
	want, err := hex.DecodeString(hashHex)
	if err != nil || len(want) == 0 {
		return false
	}
	got := derivePassword(salt, password)
	return subtle.ConstantTimeCompare(got, want) == 1
}

func NeedsPasswordRehash(stored string) bool {
	return !strings.HasPrefix(strings.TrimSpace(stored), pbkdf2Prefix+"$")
}

// RFC 2898 PBKDF2-HMAC-SHA256 (stdlib-only, zero external deps).
func pbkdf2HMACSHA256(password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hashLen := prf.Size()
	numBlocks := (keyLen + hashLen - 1) / hashLen
	var buf [4]byte
	dk := make([]byte, 0, numBlocks*hashLen)
	u := make([]byte, hashLen)
	for block := 1; block <= numBlocks; block++ {
		prf.Reset()
		prf.Write(salt)
		buf[0] = byte(block >> 24)
		buf[1] = byte(block >> 16)
		buf[2] = byte(block >> 8)
		buf[3] = byte(block)
		prf.Write(buf[:4])
		dk = prf.Sum(dk)
		t := dk[len(dk)-hashLen:]
		copy(u, t)
		for n := 2; n <= iter; n++ {
			prf.Reset()
			prf.Write(u)
			u = u[:0]
			u = prf.Sum(u)
			for x := range u {
				t[x] ^= u[x]
			}
		}
	}
	return dk[:keyLen]
}

func derivePassword(salt []byte, password string) []byte {
	mac := hmac.New(sha256.New, salt)
	mac.Write([]byte(password))
	sum := mac.Sum(nil)
	for i := 1; i < passwordHashRounds; i++ {
		h := hmac.New(sha256.New, sum)
		h.Write(salt)
		h.Write([]byte(password))
		sum = h.Sum(nil)
	}
	return sum
}

func cloneFeeders(src []DeviceTokenFeeder) []DeviceTokenFeeder {
	if len(src) == 0 {
		return nil
	}
	out := make([]DeviceTokenFeeder, len(src))
	for i, f := range src {
		cp := f
		if len(f.UIDs) > 0 {
			cp.UIDs = append([]string(nil), f.UIDs...)
		}
		if len(f.UIDPrefixes) > 0 {
			cp.UIDPrefixes = append([]string(nil), f.UIDPrefixes...)
		}
		if f.Enabled != nil {
			b := *f.Enabled
			cp.Enabled = &b
		}
		out[i] = cp
	}
	return out
}

func (m *Manager) Snapshot() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := m.cfg
	cp.APIKeys = append([]APIKey(nil), m.cfg.APIKeys...)
	cp.ProxySlots = append([]ProxySlot(nil), m.cfg.ProxySlots...)
	cp.DeviceTokenFeeders = cloneFeeders(m.cfg.DeviceTokenFeeders)
	return cp
}

func (m *Manager) saveLocked() error {
	data, err := json.MarshalIndent(m.cfg, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWriteFile(m.path, append(data, '\n'), 0600)
}

func AtomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func (m *Manager) CheckPanelPassword(password string) bool {
	m.mu.RLock()
	stored := m.cfg.PanelPasswordHash
	m.mu.RUnlock()
	ok := VerifyPassword(stored, password)
	if ok && NeedsPasswordRehash(stored) {
		if h, err := HashPassword(password); err == nil {
			m.mu.Lock()
			m.cfg.PanelPasswordHash = h
			_ = m.saveLocked()
			m.mu.Unlock()
		}
	}
	return ok
}

func (m *Manager) MatchAPIKey(raw string) (APIKey, bool) {
	token := strings.TrimSpace(raw)
	if token == "" {
		return APIKey{}, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, k := range m.cfg.APIKeys {
		if !k.Enabled || k.Key == "" {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(k.Key), []byte(token)) == 1 {
			return k, true
		}
	}
	return APIKey{}, false
}

func (m *Manager) AddAPIKey(name, realm string) (APIKey, error) {
	if strings.TrimSpace(name) == "" {
		return APIKey{}, errors.New("密钥名称不能为空")
	}
	k := newAPIKey(name, realm)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg.APIKeys = append(m.cfg.APIKeys, k)
	if err := m.saveLocked(); err != nil {
		m.cfg.APIKeys = m.cfg.APIKeys[:len(m.cfg.APIKeys)-1]
		return APIKey{}, err
	}
	return k, nil
}

func (m *Manager) SetAPIKeyEnabled(id string, enabled bool) (APIKey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.cfg.APIKeys {
		if m.cfg.APIKeys[i].ID == id {
			prev := m.cfg.APIKeys[i].Enabled
			m.cfg.APIKeys[i].Enabled = enabled
			if err := m.saveLocked(); err != nil {
				m.cfg.APIKeys[i].Enabled = prev
				return APIKey{}, err
			}
			return m.cfg.APIKeys[i], nil
		}
	}
	return APIKey{}, errors.New("未找到指定密钥")
}

func (m *Manager) DeleteAPIKey(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx := -1
	for i := range m.cfg.APIKeys {
		if m.cfg.APIKeys[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errors.New("未找到指定密钥")
	}
	prev := append([]APIKey(nil), m.cfg.APIKeys...)
	m.cfg.APIKeys = append(m.cfg.APIKeys[:idx], m.cfg.APIKeys[idx+1:]...)
	if err := m.saveLocked(); err != nil {
		m.cfg.APIKeys = prev
		return err
	}
	return nil
}

func (m *Manager) ResolveProxySlot(id string) (ProxySlot, bool) {
	target := strings.TrimSpace(id)
	if target == "" {
		return ProxySlot{}, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.cfg.ProxySlots {
		if s.ID == target && s.Enabled && strings.TrimSpace(s.URL) != "" {
			return s, true
		}
	}
	return ProxySlot{}, false
}

func (m *Manager) UpsertProxySlot(slot ProxySlot) (ProxySlot, error) {
	slot.URL = strings.TrimSpace(slot.URL)
	if slot.URL == "" {
		return ProxySlot{}, errors.New("代理地址不能为空")
	}
	if strings.TrimSpace(slot.Name) == "" {
		slot.Name = slot.URL
	} else {
		slot.Name = strings.TrimSpace(slot.Name)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := append([]ProxySlot(nil), m.cfg.ProxySlots...)
	if strings.TrimSpace(slot.ID) == "" {
		slot.ID = "slot-" + randomHex(4)
		m.cfg.ProxySlots = append(m.cfg.ProxySlots, slot)
	} else {
		found := false
		for i := range m.cfg.ProxySlots {
			if m.cfg.ProxySlots[i].ID == slot.ID {
				m.cfg.ProxySlots[i] = slot
				found = true
				break
			}
		}
		if !found {
			m.cfg.ProxySlots = append(m.cfg.ProxySlots, slot)
		}
	}
	if err := m.saveLocked(); err != nil {
		m.cfg.ProxySlots = prev
		return ProxySlot{}, err
	}
	return slot, nil
}

func (m *Manager) DeleteProxySlot(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx := -1
	for i := range m.cfg.ProxySlots {
		if m.cfg.ProxySlots[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errors.New("未找到指定代理槽")
	}
	prev := append([]ProxySlot(nil), m.cfg.ProxySlots...)
	prevUpdateProxy := m.cfg.UpdateProxySlot
	m.cfg.ProxySlots = append(m.cfg.ProxySlots[:idx], m.cfg.ProxySlots[idx+1:]...)
	if m.cfg.UpdateProxySlot == id {
		m.cfg.UpdateProxySlot = ""
	}
	if err := m.saveLocked(); err != nil {
		m.cfg.ProxySlots = prev
		m.cfg.UpdateProxySlot = prevUpdateProxy
		return err
	}
	return nil
}

type SettingsPatch struct {
	DefaultRealm            *string              `json:"defaultRealm,omitempty"`
	ScheduleMode            *string              `json:"scheduleMode,omitempty"`
	SwitchCooldownSeconds   *int                 `json:"switchCooldownSeconds,omitempty"`
	MaxConcurrentPerAccount *int                 `json:"maxConcurrentPerAccount,omitempty"`
	QueueWaitSeconds        *int                 `json:"queueWaitSeconds,omitempty"`
	QueueMaxSize            *int                 `json:"queueMaxSize,omitempty"`
	RestrictionHoldSeconds  *int                 `json:"restrictionHoldSeconds,omitempty"`
	CNChatUpstream          *string              `json:"cnChatUpstream,omitempty"`
	DesktopUpstream         *string              `json:"desktopUpstream,omitempty"`
	DeviceTokenFile         *string              `json:"deviceTokenFile,omitempty"`
	DeviceTokenIntl         *bool                `json:"deviceTokenIntl,omitempty"`
	DeviceTokenFeeders      *[]DeviceTokenFeeder `json:"deviceTokenFeeders,omitempty"`
	DefaultFeeder           *string              `json:"defaultFeeder,omitempty"`
	UpdateAutoCheck         *bool                `json:"updateAutoCheck,omitempty"`
	UpdateProxySlot         *string              `json:"updateProxySlot,omitempty"`
	UpdateGitHubToken       *string              `json:"updateGithubToken,omitempty"`
	NewPanelPassword        *string              `json:"newPanelPassword,omitempty"`
}

func (m *Manager) UpdateSettings(p SettingsPatch) (Config, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := m.cfg
	if p.DefaultRealm != nil {
		r := strings.ToLower(strings.TrimSpace(*p.DefaultRealm))
		if r != "cn" && r != "intl" {
			return Config{}, errors.New("defaultRealm 必须是 cn 或 intl")
		}
		m.cfg.DefaultRealm = r
	}
	if p.ScheduleMode != nil {
		sm := strings.ToLower(strings.TrimSpace(*p.ScheduleMode))
		if sm != "round_robin" && sm != "single_active" {
			return Config{}, errors.New("scheduleMode 必须是 round_robin 或 single_active")
		}
		m.cfg.ScheduleMode = sm
	}
	if p.SwitchCooldownSeconds != nil {
		n := *p.SwitchCooldownSeconds
		if n < 0 || n > 3600 {
			return Config{}, errors.New("切号冷却时长范围 0..3600 秒")
		}
		m.cfg.SwitchCooldownSeconds = n
	}
	if p.MaxConcurrentPerAccount != nil {
		n := *p.MaxConcurrentPerAccount
		if n < 1 || n > 10 {
			return Config{}, errors.New("单号并发上限范围 1..10")
		}
		m.cfg.MaxConcurrentPerAccount = n
	}
	if p.QueueWaitSeconds != nil {
		n := *p.QueueWaitSeconds
		if n < 0 || n > 300 {
			return Config{}, errors.New("排队超时范围 0..300 秒")
		}
		m.cfg.QueueWaitSeconds = n
	}
	if p.QueueMaxSize != nil {
		n := *p.QueueMaxSize
		if n < 0 || n > 200 {
			return Config{}, errors.New("最大排队数范围 0..200")
		}
		m.cfg.QueueMaxSize = n
	}
	if p.RestrictionHoldSeconds != nil {
		n := *p.RestrictionHoldSeconds
		if n < 0 || n > 86400 {
			return Config{}, errors.New("连坐急停时长范围 0..86400 秒")
		}
		m.cfg.RestrictionHoldSeconds = n
	}
	if p.CNChatUpstream != nil {
		u := strings.TrimRight(strings.TrimSpace(*p.CNChatUpstream), "/")
		if u != "" && !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://127.0.0.1") && !strings.HasPrefix(u, "http://localhost") {
			return Config{}, errors.New("CNChatUpstream 须为 https:// 地址")
		}
		m.cfg.CNChatUpstream = u
	}
	if p.DesktopUpstream != nil {
		u := strings.TrimRight(strings.TrimSpace(*p.DesktopUpstream), "/")
		if u != "" && !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://127.0.0.1") && !strings.HasPrefix(u, "http://localhost") {
			return Config{}, errors.New("DesktopUpstream 须为 https:// 地址")
		}
		m.cfg.DesktopUpstream = u
	}
	if p.DeviceTokenFile != nil {
		fp := strings.TrimSpace(*p.DeviceTokenFile)
		if fp != "" {
			if len(fp) > 512 || strings.ContainsAny(fp, "\r\n\x00") {
				return Config{}, errors.New("deviceTokenFile 路径格式非法")
			}
			if !filepath.IsAbs(fp) {
				return Config{}, errors.New("deviceTokenFile 须为绝对路径")
			}
		}
		m.cfg.DeviceTokenFile = fp
	}
	if p.DeviceTokenIntl != nil {
		m.cfg.DeviceTokenIntl = *p.DeviceTokenIntl
	}
	if p.DeviceTokenFeeders != nil {
		prevKeys := map[string]string{}
		for _, old := range m.cfg.DeviceTokenFeeders {
			prevKeys[old.Name] = old.APIKey
		}
		feeders := make([]DeviceTokenFeeder, 0, len(*p.DeviceTokenFeeders))
		seen := map[string]bool{}
		for _, f := range *p.DeviceTokenFeeders {
			clean, err := validateAndNormalizeFeeder(f, prevKeys[strings.TrimSpace(f.Name)], false)
			if err != nil {
				m.cfg = prev
				return Config{}, err
			}
			if seen[clean.Name] {
				m.cfg = prev
				return Config{}, fmt.Errorf("feeder 名称重复: %s", clean.Name)
			}
			seen[clean.Name] = true
			feeders = append(feeders, clean)
		}
		m.cfg.DeviceTokenFeeders = feeders
	}
	if p.DefaultFeeder != nil {
		m.cfg.DefaultFeeder = strings.TrimSpace(*p.DefaultFeeder)
	}
	if p.UpdateAutoCheck != nil {
		m.cfg.UpdateAutoCheck = *p.UpdateAutoCheck
	}
	if p.UpdateProxySlot != nil {
		slotID := strings.TrimSpace(*p.UpdateProxySlot)
		if slotID != "" && slotID != "system" {
			found := false
			for _, s := range m.cfg.ProxySlots {
				if s.ID == slotID {
					found = true
					break
				}
			}
			if !found {
				m.cfg = prev
				return Config{}, fmt.Errorf("未找到指定的更新代理槽: %s", slotID)
			}
		}
		m.cfg.UpdateProxySlot = slotID
	}
	if p.UpdateGitHubToken != nil {
		tok := strings.TrimSpace(*p.UpdateGitHubToken)
		if len(tok) > 512 || strings.ContainsAny(tok, "\r\n\x00") {
			m.cfg = prev
			return Config{}, errors.New("GitHub Token 格式非法")
		}
		m.cfg.UpdateGitHubToken = tok
	}
	if p.NewPanelPassword != nil {
		pw := strings.TrimSpace(*p.NewPanelPassword)
		if len(pw) < 8 {
			return Config{}, errors.New("新密码长度至少 8 位")
		}
		h, err := HashPassword(pw)
		if err != nil {
			m.cfg = prev
			return Config{}, err
		}
		m.cfg.PanelPasswordHash = h
		m.cfg.PanelPasswordDefault = false
	}
	if err := m.saveLocked(); err != nil {
		m.cfg = prev
		return Config{}, err
	}
	cp := m.cfg
	cp.APIKeys = append([]APIKey(nil), m.cfg.APIKeys...)
	cp.ProxySlots = append([]ProxySlot(nil), m.cfg.ProxySlots...)
	cp.DeviceTokenFeeders = cloneFeeders(m.cfg.DeviceTokenFeeders)
	return cp, nil
}

func validateAndNormalizeFeeder(f DeviceTokenFeeder, prevKey string, clearKey bool) (DeviceTokenFeeder, error) {
	nm := strings.TrimSpace(f.Name)
	rawURL := strings.TrimSpace(f.URL)
	path := strings.TrimSpace(f.Path)
	apiKey := strings.TrimSpace(f.APIKey)

	if nm == "" || len(nm) > 64 {
		return DeviceTokenFeeder{}, errors.New("feeder 名称长度须为 1..64")
	}
	for _, ch := range nm {
		if !(ch == '.' || ch == '_' || ch == '-' || (ch >= '0' && ch <= '9') ||
			(ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')) {
			return DeviceTokenFeeder{}, errors.New("feeder 名称仅允许字母、数字、点、下划线和短横线")
		}
	}
	if rawURL == "" && path == "" {
		return DeviceTokenFeeder{}, fmt.Errorf("feeder %s 至少须填写 HTTP 接口地址或本地文件路径", nm)
	}
	if rawURL != "" {
		if len(rawURL) > 512 || strings.ContainsAny(rawURL, "\r\n\x00") {
			return DeviceTokenFeeder{}, fmt.Errorf("feeder %s 的 HTTP 地址格式非法", nm)
		}
		parsed, err := url.Parse(rawURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return DeviceTokenFeeder{}, fmt.Errorf("feeder %s 的 HTTP 地址须以 http:// 或 https:// 开头", nm)
		}
	}
	if path != "" {
		if !filepath.IsAbs(path) || len(path) > 512 || strings.ContainsAny(path, "\r\n\x00") {
			return DeviceTokenFeeder{}, fmt.Errorf("feeder %s 的本地路径须为绝对路径", nm)
		}
	}
	if len(apiKey) > 512 || strings.ContainsAny(apiKey, "\r\n\x00") {
		return DeviceTokenFeeder{}, fmt.Errorf("feeder %s 的密钥格式非法", nm)
	}
	if clearKey {
		apiKey = ""
	} else if apiKey == "" {
		apiKey = prevKey
	}
	enabled := true
	if f.Enabled != nil {
		enabled = *f.Enabled
	}
	clean := DeviceTokenFeeder{
		Name:    nm,
		URL:     rawURL,
		APIKey:  apiKey,
		Path:    path,
		Enabled: &enabled,
	}
	seenUID := map[string]bool{}
	for _, u := range f.UIDs {
		u = strings.TrimSpace(u)
		if u != "" && !seenUID[u] {
			seenUID[u] = true
			clean.UIDs = append(clean.UIDs, u)
		}
	}
	seenPfx := map[string]bool{}
	for _, pfx := range f.UIDPrefixes {
		pfx = strings.TrimSpace(pfx)
		if pfx != "" && !seenPfx[pfx] {
			seenPfx[pfx] = true
			clean.UIDPrefixes = append(clean.UIDPrefixes, pfx)
		}
	}
	return clean, nil
}

// ValidateFeederSpec validates an ad-hoc feeder spec (for test-before-save).
func ValidateFeederSpec(f DeviceTokenFeeder) (DeviceTokenFeeder, error) {
	return validateAndNormalizeFeeder(f, "", false)
}

// RedactedFeeders returns feeder configs without raw API keys.
func RedactedFeeders(src []DeviceTokenFeeder) []DeviceTokenFeederView {
	out := make([]DeviceTokenFeederView, 0, len(src))
	for _, f := range src {
		en := true
		if f.Enabled != nil {
			en = *f.Enabled
		}
		out = append(out, DeviceTokenFeederView{
			Name:        f.Name,
			URL:         f.URL,
			HasAPIKey:   strings.TrimSpace(f.APIKey) != "",
			Path:        f.Path,
			UIDs:        append([]string(nil), f.UIDs...),
			UIDPrefixes: append([]string(nil), f.UIDPrefixes...),
			Enabled:     en,
		})
	}
	return out
}

// UpsertDeviceTokenFeeder adds or updates a single feeder atomically.
// When clearKey is false and f.APIKey is empty, the existing key is preserved.
func (m *Manager) UpsertDeviceTokenFeeder(f DeviceTokenFeeder, clearKey bool, setDefault bool) (Config, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := m.cfg
	prevFeeders := cloneFeeders(m.cfg.DeviceTokenFeeders)

	idx := -1
	prevKey := ""
	nm := strings.TrimSpace(f.Name)
	for i, old := range m.cfg.DeviceTokenFeeders {
		if old.Name == nm {
			idx = i
			prevKey = old.APIKey
			break
		}
	}
	clean, err := validateAndNormalizeFeeder(f, prevKey, clearKey)
	if err != nil {
		return Config{}, err
	}
	if idx >= 0 {
		m.cfg.DeviceTokenFeeders[idx] = clean
	} else {
		m.cfg.DeviceTokenFeeders = append(m.cfg.DeviceTokenFeeders, clean)
	}
	if setDefault {
		m.cfg.DefaultFeeder = clean.Name
	}
	if err := m.saveLocked(); err != nil {
		m.cfg = prev
		m.cfg.DeviceTokenFeeders = prevFeeders
		return Config{}, err
	}
	cp := m.cfg
	cp.APIKeys = append([]APIKey(nil), m.cfg.APIKeys...)
	cp.ProxySlots = append([]ProxySlot(nil), m.cfg.ProxySlots...)
	cp.DeviceTokenFeeders = cloneFeeders(m.cfg.DeviceTokenFeeders)
	return cp, nil
}

// DeleteDeviceTokenFeeder removes a feeder by name.
func (m *Manager) DeleteDeviceTokenFeeder(name string) (Config, error) {
	nm := strings.TrimSpace(name)
	if nm == "" {
		return Config{}, errors.New("缺少 feeder 名称")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := m.cfg
	prevFeeders := cloneFeeders(m.cfg.DeviceTokenFeeders)

	next := make([]DeviceTokenFeeder, 0, len(m.cfg.DeviceTokenFeeders))
	found := false
	for _, f := range m.cfg.DeviceTokenFeeders {
		if f.Name == nm {
			found = true
			continue
		}
		next = append(next, f)
	}
	if !found {
		return Config{}, fmt.Errorf("未找到 feeder: %s", nm)
	}
	m.cfg.DeviceTokenFeeders = next
	if m.cfg.DefaultFeeder == nm {
		m.cfg.DefaultFeeder = ""
	}
	if err := m.saveLocked(); err != nil {
		m.cfg = prev
		m.cfg.DeviceTokenFeeders = prevFeeders
		return Config{}, err
	}
	cp := m.cfg
	cp.APIKeys = append([]APIKey(nil), m.cfg.APIKeys...)
	cp.ProxySlots = append([]ProxySlot(nil), m.cfg.ProxySlots...)
	cp.DeviceTokenFeeders = cloneFeeders(m.cfg.DeviceTokenFeeders)
	return cp, nil
}

// SetDefaultFeeder updates defaultFeeder ("" clears it).
func (m *Manager) SetDefaultFeeder(name string) (Config, error) {
	nm := strings.TrimSpace(name)
	m.mu.Lock()
	defer m.mu.Unlock()
	if nm != "" {
		found := false
		for _, f := range m.cfg.DeviceTokenFeeders {
			if f.Name == nm {
				found = true
				break
			}
		}
		if !found {
			return Config{}, fmt.Errorf("未找到 feeder: %s", nm)
		}
	}
	prev := m.cfg
	m.cfg.DefaultFeeder = nm
	if err := m.saveLocked(); err != nil {
		m.cfg = prev
		return Config{}, err
	}
	cp := m.cfg
	cp.APIKeys = append([]APIKey(nil), m.cfg.APIKeys...)
	cp.ProxySlots = append([]ProxySlot(nil), m.cfg.ProxySlots...)
	cp.DeviceTokenFeeders = cloneFeeders(m.cfg.DeviceTokenFeeders)
	return cp, nil
}

// ImportDeviceTokenFeeders batch-imports feeders atomically.
// When replace is false (default merge mode), existing feeders with the same name
// preserve their APIKey (when omitted) as well as their UIDs / UIDPrefixes (when omitted).
func (m *Manager) ImportDeviceTokenFeeders(items []DeviceTokenFeeder, replace bool) (Config, int, int, error) {
	if len(items) == 0 {
		return Config{}, 0, 0, errors.New("未找到任何取票源记录")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := m.cfg
	prevFeeders := cloneFeeders(m.cfg.DeviceTokenFeeders)

	prevByName := make(map[string]DeviceTokenFeeder, len(prevFeeders))
	for _, old := range prevFeeders {
		prevByName[old.Name] = old
	}

	var next []DeviceTokenFeeder
	idxByName := map[string]int{}
	if !replace {
		next = cloneFeeders(prevFeeders)
		for i, old := range next {
			idxByName[old.Name] = i
		}
	}

	seenInBatch := make(map[string]bool, len(items))
	added, updated := 0, 0
	for _, item := range items {
		nm := strings.TrimSpace(item.Name)
		if nm != "" && seenInBatch[nm] {
			return Config{}, 0, 0, fmt.Errorf("导入列表中 feeder 名称重复: %s", nm)
		}
		if nm != "" {
			seenInBatch[nm] = true
		}
		old, existed := prevByName[nm]
		clean, err := validateAndNormalizeFeeder(item, old.APIKey, false)
		if err != nil {
			return Config{}, 0, 0, err
		}
		if !replace && existed {
			if len(clean.UIDs) == 0 && len(old.UIDs) > 0 {
				clean.UIDs = append([]string(nil), old.UIDs...)
			}
			if len(clean.UIDPrefixes) == 0 && len(old.UIDPrefixes) > 0 {
				clean.UIDPrefixes = append([]string(nil), old.UIDPrefixes...)
			}
			next[idxByName[clean.Name]] = clean
			updated++
		} else if replace && existed {
			next = append(next, clean)
			idxByName[clean.Name] = len(next) - 1
			updated++
		} else {
			next = append(next, clean)
			idxByName[clean.Name] = len(next) - 1
			added++
		}
	}

	m.cfg.DeviceTokenFeeders = next
	defaultValid := false
	if m.cfg.DefaultFeeder != "" {
		if _, ok := idxByName[m.cfg.DefaultFeeder]; ok {
			defaultValid = true
		}
	}
	if !defaultValid {
		m.cfg.DefaultFeeder = ""
		for _, f := range m.cfg.DeviceTokenFeeders {
			if f.Enabled == nil || *f.Enabled {
				m.cfg.DefaultFeeder = f.Name
				break
			}
		}
	}
	if err := m.saveLocked(); err != nil {
		m.cfg = prev
		m.cfg.DeviceTokenFeeders = prevFeeders
		return Config{}, 0, 0, err
	}
	cp := m.cfg
	cp.APIKeys = append([]APIKey(nil), m.cfg.APIKeys...)
	cp.ProxySlots = append([]ProxySlot(nil), m.cfg.ProxySlots...)
	cp.DeviceTokenFeeders = cloneFeeders(m.cfg.DeviceTokenFeeders)
	return cp, added, updated, nil
}

// AutoBindAccountFeeders binds imported accounts to matching feeders by channel name
// without overwriting any account that is already bound to a feeder.
func (m *Manager) AutoBindAccountFeeders(channelByUID map[string]string) (Config, int, error) {
	cfg, _, bound, err := m.AutoBindAccountFeedersWithSpecs(channelByUID, nil)
	return cfg, bound, err
}

// AutoBindAccountFeedersWithSpecs ensures any declared feeder specs missing locally are
// created first (preserving existing apiKeys when omitted), then binds imported accounts
// to their declared turingChannel feeder without overwriting already-bound accounts.
func (m *Manager) AutoBindAccountFeedersWithSpecs(channelByUID map[string]string, feederSpecs map[string]DeviceTokenFeeder) (Config, int, int, error) {
	if len(channelByUID) == 0 && len(feederSpecs) == 0 {
		return m.Snapshot(), 0, 0, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := m.cfg
	prevFeeders := cloneFeeders(m.cfg.DeviceTokenFeeders)

	alreadyBound := map[string]bool{}
	idxByName := make(map[string]int, len(m.cfg.DeviceTokenFeeders))
	for i, f := range m.cfg.DeviceTokenFeeders {
		idxByName[f.Name] = i
		for _, u := range f.UIDs {
			u = strings.TrimSpace(u)
			if u != "" {
				alreadyBound[u] = true
			}
		}
	}

	created := 0
	updatedKeys := 0
	specNames := make([]string, 0, len(feederSpecs))
	for n := range feederSpecs {
		specNames = append(specNames, n)
	}
	sort.Strings(specNames)
	for _, rawName := range specNames {
		spec := feederSpecs[rawName]
		name := strings.TrimSpace(spec.Name)
		if name == "" {
			name = strings.TrimSpace(rawName)
		}
		url := strings.TrimSpace(spec.URL)
		if name == "" || url == "" {
			continue
		}
		if idx, exists := idxByName[name]; exists {
			if m.cfg.DeviceTokenFeeders[idx].APIKey == "" && strings.TrimSpace(spec.APIKey) != "" {
				m.cfg.DeviceTokenFeeders[idx].APIKey = strings.TrimSpace(spec.APIKey)
				updatedKeys++
			}
			continue
		}
		enabled := true
		if spec.Enabled != nil {
			enabled = *spec.Enabled
		}
		m.cfg.DeviceTokenFeeders = append(m.cfg.DeviceTokenFeeders, DeviceTokenFeeder{
			Name:    name,
			URL:     url,
			APIKey:  strings.TrimSpace(spec.APIKey),
			Enabled: &enabled,
		})
		idxByName[name] = len(m.cfg.DeviceTokenFeeders) - 1
		created++
	}

	uids := make([]string, 0, len(channelByUID))
	for u := range channelByUID {
		uids = append(uids, u)
	}
	sort.Strings(uids)

	bound := 0
	for _, uid := range uids {
		u := strings.TrimSpace(uid)
		ch := strings.TrimSpace(channelByUID[uid])
		if u == "" || ch == "" || alreadyBound[u] {
			continue
		}
		idx, ok := idxByName[ch]
		if !ok {
			continue
		}
		m.cfg.DeviceTokenFeeders[idx].UIDs = append(m.cfg.DeviceTokenFeeders[idx].UIDs, u)
		alreadyBound[u] = true
		bound++
	}
	if created > 0 || updatedKeys > 0 || bound > 0 {
		if err := m.saveLocked(); err != nil {
			m.cfg = prev
			m.cfg.DeviceTokenFeeders = prevFeeders
			return Config{}, 0, 0, err
		}
	}
	cp := m.cfg
	cp.APIKeys = append([]APIKey(nil), m.cfg.APIKeys...)
	cp.ProxySlots = append([]ProxySlot(nil), m.cfg.ProxySlots...)
	cp.DeviceTokenFeeders = cloneFeeders(m.cfg.DeviceTokenFeeders)
	return cp, created, bound, nil
}
