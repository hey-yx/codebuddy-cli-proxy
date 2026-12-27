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
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	DefaultListenAddr             = "127.0.0.1:8790"
	DefaultRealm                  = "cn"
	DefaultScheduleMode           = "round_robin"
	DefaultSwitchCooldownSeconds  = 60
	DefaultMaxConcurrentPerAcct   = 1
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

type Config struct {
	ListenAddr              string      `json:"listenAddr"`
	DefaultRealm            string      `json:"defaultRealm"`
	ScheduleMode            string      `json:"scheduleMode"`
	SwitchCooldownSeconds   int         `json:"switchCooldownSeconds"`
	PanelPasswordHash       string      `json:"panelPasswordHash"`
	PanelPasswordDefault    bool        `json:"panelPasswordDefault"`
	APIKeys                 []APIKey    `json:"apiKeys"`
	ProxySlots              []ProxySlot `json:"proxySlots"`
	MaxConcurrentPerAccount int         `json:"maxConcurrentPerAccount"`
	RestrictionHoldSeconds  int         `json:"restrictionHoldSeconds"`
	CNChatUpstream          string      `json:"cnChatUpstream,omitempty"`
	DeviceTokenFile         string      `json:"deviceTokenFile,omitempty"`
	DeviceTokenIntl         bool        `json:"deviceTokenIntl,omitempty"`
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
		m.cfg = normalizeConfig(cfg)
	}

	if envAddr := strings.TrimSpace(os.Getenv("CCP_LISTEN_ADDR")); envAddr != "" {
		m.cfg.ListenAddr = envAddr
	}
	if envPass := strings.TrimSpace(os.Getenv("CCP_PANEL_PASSWORD")); envPass != "" {
		h, err := HashPassword(envPass)
		if err != nil {
			return nil, false, err
		}
		m.cfg.PanelPasswordHash = h
		m.cfg.PanelPasswordDefault = false
	}
	if envCN := strings.TrimSpace(os.Getenv("CCP_CN_CHAT_UPSTREAM")); envCN != "" {
		m.cfg.CNChatUpstream = strings.TrimRight(envCN, "/")
	}
	if envDTFile := strings.TrimSpace(os.Getenv("CCP_DEVICE_TOKEN_FILE")); envDTFile != "" {
		m.cfg.DeviceTokenFile = envDTFile
	}
	if envDTIntl := strings.ToLower(strings.TrimSpace(os.Getenv("CCP_DEVICE_TOKEN_INTL"))); envDTIntl == "1" || envDTIntl == "true" || envDTIntl == "yes" {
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
	cfg.DeviceTokenFile = strings.TrimSpace(cfg.DeviceTokenFile)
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

func (m *Manager) Snapshot() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := m.cfg
	cp.APIKeys = append([]APIKey(nil), m.cfg.APIKeys...)
	cp.ProxySlots = append([]ProxySlot(nil), m.cfg.ProxySlots...)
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
	m.cfg.ProxySlots = append(m.cfg.ProxySlots[:idx], m.cfg.ProxySlots[idx+1:]...)
	if err := m.saveLocked(); err != nil {
		m.cfg.ProxySlots = prev
		return err
	}
	return nil
}

type SettingsPatch struct {
	DefaultRealm            *string `json:"defaultRealm,omitempty"`
	ScheduleMode            *string `json:"scheduleMode,omitempty"`
	SwitchCooldownSeconds   *int    `json:"switchCooldownSeconds,omitempty"`
	MaxConcurrentPerAccount *int    `json:"maxConcurrentPerAccount,omitempty"`
	RestrictionHoldSeconds  *int    `json:"restrictionHoldSeconds,omitempty"`
	CNChatUpstream          *string `json:"cnChatUpstream,omitempty"`
	DeviceTokenFile         *string `json:"deviceTokenFile,omitempty"`
	DeviceTokenIntl         *bool   `json:"deviceTokenIntl,omitempty"`
	NewPanelPassword        *string `json:"newPanelPassword,omitempty"`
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
	return cp, nil
}
