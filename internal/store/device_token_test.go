package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"codebuddy-cli-proxy/internal/config"
)

func TestDeviceTokenLoaderAndPrecedence(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}

	tokFile := filepath.Join(dir, "device-token.txt")
	if err := os.WriteFile(tokFile, []byte("  v3:file-token-1234567890  \n"), 0600); err != nil {
		t.Fatalf("write token file: %v", err)
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &tokFile}); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	// Deterministic clock for 5s TTL verification.
	cur := time.Unix(1800000000, 0)
	pool.ensureDeviceTokenCache().now = func() time.Time { return cur }

	cnAcc := &Account{UID: "cn-1", Realm: "cn", ClientPlatform: "linux", DeviceToken: "v3:own-cn-token"}
	intlAcc := &Account{UID: "intl-1", Realm: "intl", ClientPlatform: "linux", DeviceToken: "v3:own-intl-token"}
	intlBare := &Account{UID: "intl-2", Realm: "intl", ClientPlatform: "linux"}

	// Precedence: live file > account own token for CN.
	tok, src := pool.ResolveDeviceToken(cnAcc)
	if tok != "v3:file-token-1234567890" || src != "file_token" {
		t.Fatalf("cn got (%q, %q), want file_token", tok, src)
	}
	// Intl defaults to disabled for global file token.
	tok, src = pool.ResolveDeviceToken(intlAcc)
	if tok != "v3:own-intl-token" || src != "own_token" {
		t.Fatalf("intl with own got (%q, %q), want own_token", tok, src)
	}
	tok, src = pool.ResolveDeviceToken(intlBare)
	if tok != "" || src != "none" {
		t.Fatalf("intl bare got (%q, %q), want none", tok, src)
	}

	// Enable Intl opt-in -> global file token applies to Intl too.
	intlOn := true
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenIntl: &intlOn}); err != nil {
		t.Fatalf("enable intl: %v", err)
	}
	tok, src = pool.ResolveDeviceToken(intlBare)
	if tok != "v3:file-token-1234567890" || src != "file_token" {
		t.Fatalf("intl opt-in got (%q, %q), want file_token", tok, src)
	}

	// TTL cache holds old value within 5s, picks up new value after Reload or >5s.
	if err := os.WriteFile(tokFile, []byte("v3:file-token-rotated-9999\n"), 0600); err != nil {
		t.Fatalf("rotate token file: %v", err)
	}
	cur = cur.Add(3 * time.Second)
	tok, _ = pool.ResolveDeviceToken(cnAcc)
	if tok != "v3:file-token-1234567890" {
		t.Fatalf("expected cached token within 5s TTL, got %q", tok)
	}
	st := pool.ReloadDeviceToken()
	if !st.Loaded || !st.Ready || st.Length != len("v3:file-token-rotated-9999") || st.Masked != "v3:fil…9999" {
		t.Fatalf("unexpected reload status: %+v", st)
	}
	if strings.Contains(st.Masked, "rotated") {
		t.Fatalf("masked token must not leak raw middle content: %q", st.Masked)
	}

	// Advance past 5s TTL after updating file again.
	if err := os.WriteFile(tokFile, []byte("v3:file-token-ttl-expired-1111\n"), 0600); err != nil {
		t.Fatalf("update token file: %v", err)
	}
	cur = cur.Add(6 * time.Second)
	tok, _ = pool.ResolveDeviceToken(cnAcc)
	if tok != "v3:file-token-ttl-expired-1111" {
		t.Fatalf("expected refreshed token after TTL expiry, got %q", tok)
	}
}

func TestDeviceTokenSizesAndValidation(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}

	cnAcc := &Account{UID: "cn-1", Realm: "cn", ClientPlatform: "windows", DeviceToken: "v3:fallback-own"}

	// Relative path must be rejected by config validation.
	rel := "relative/device-token.txt"
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &rel}); err == nil {
		t.Fatalf("expected relative deviceTokenFile to be rejected")
	}

	// Real-world sizes (1114B CLI / 38KB Win desktop) must load cleanly.
	for _, size := range []int{1114, 38000} {
		tokVal := "v3:" + strings.Repeat("A", size-3)
		fp := filepath.Join(dir, "tok.txt")
		if err := os.WriteFile(fp, []byte(tokVal+"\n"), 0600); err != nil {
			t.Fatalf("write %dB token: %v", size, err)
		}
		if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &fp}); err != nil {
			t.Fatalf("set path: %v", err)
		}
		st := pool.ReloadDeviceToken()
		if !st.Loaded || st.Length != size {
			t.Fatalf("expected %dB token to load, got %+v", size, st)
		}
	}

	// Missing file -> error status, falls back to account own token.
	missing := filepath.Join(dir, "missing.txt")
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &missing}); err != nil {
		t.Fatalf("set missing path: %v", err)
	}
	st := pool.ReloadDeviceToken()
	if st.Loaded || st.Error == "" {
		t.Fatalf("expected missing file error, got %+v", st)
	}
	tok, src := pool.ResolveDeviceToken(cnAcc)
	if tok != "v3:fallback-own" || src != "own_token" {
		t.Fatalf("expected fallback to own_token, got (%q, %q)", tok, src)
	}

	// File over 128KB limit -> rejected.
	big := filepath.Join(dir, "big.txt")
	if err := os.WriteFile(big, []byte(strings.Repeat("a", DeviceTokenMaxBytes+200)), 0600); err != nil {
		t.Fatalf("write big file: %v", err)
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &big}); err != nil {
		t.Fatalf("set big path: %v", err)
	}
	st = pool.ReloadDeviceToken()
	if st.Loaded || !strings.Contains(st.Error, "128KB") {
		t.Fatalf("expected 128KB limit error, got %+v", st)
	}

	// Non-ASCII and multiline rejected.
	multi := filepath.Join(dir, "multi.txt")
	if err := os.WriteFile(multi, []byte("v3:line1\nv3:line2\n"), 0600); err != nil {
		t.Fatalf("write multi file: %v", err)
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &multi}); err != nil {
		t.Fatalf("set multi path: %v", err)
	}
	st = pool.ReloadDeviceToken()
	if st.Loaded || st.Error == "" {
		t.Fatalf("expected multiline rejection, got %+v", st)
	}
	if _, err := ValidateDeviceToken("v3:bad\x01tok"); err == nil {
		t.Fatalf("expected non-printable ASCII rejection")
	}
}

func TestDeviceTokenDirIsolationAndPushState(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}

	tokDir := filepath.Join(dir, "tokens")
	if err := os.MkdirAll(tokDir, 0700); err != nil {
		t.Fatalf("mkdir tokDir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tokDir, "default.txt"), []byte("v3:default-dir-tok\n"), 0600); err != nil {
		t.Fatalf("write default.txt: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tokDir, "u1.txt"), []byte("v3:dir-u1-tok\n"), 0600); err != nil {
		t.Fatalf("write u1.txt: %v", err)
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &tokDir}); err != nil {
		t.Fatalf("set dir path: %v", err)
	}

	cur := time.Unix(1800000000, 0)
	pool.ensureDeviceTokenCache().now = func() time.Time { return cur }

	// Global push exists, but dir mode with missing account u2 must NOT fall back to default or global.
	if _, err := pool.PushDeviceToken("", "v3:global-pushed-tok", 600, "macos"); err != nil {
		t.Fatalf("push global: %v", err)
	}
	tok, src, _ := pool.ResolveDeviceTokenWithPlatform(&Account{UID: "u1", Realm: "cn"})
	if tok != "v3:dir-u1-tok" || src != "file_token" {
		t.Fatalf("u1 got (%q, %q), want dir file_token", tok, src)
	}
	tok, src, _ = pool.ResolveDeviceTokenWithPlatform(&Account{UID: "u2", Realm: "cn"})
	if tok != "" || src != "none" {
		t.Fatalf("u2 missing in dir mode must not fall back to global, got (%q, %q)", tok, src)
	}

	// Per-account push overrides dir mode and persists platform.
	if _, err := pool.PushDeviceToken("u2", "v3:pushed-u2-tok", 300, "macos"); err != nil {
		t.Fatalf("push u2: %v", err)
	}
	tok, src, plat := pool.ResolveDeviceTokenWithPlatform(&Account{UID: "u2", Realm: "cn"})
	if tok != "v3:pushed-u2-tok" || src != "pushed_account" || plat != "macos" {
		t.Fatalf("u2 pushed got (%q, %q, %q)", tok, src, plat)
	}

	// Reload from disk in a fresh pool instance -> state persists.
	pool2, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("new pool2: %v", err)
	}
	pool2.ensureDeviceTokenCache().now = func() time.Time { return cur }
	tok, src, plat = pool2.ResolveDeviceTokenWithPlatform(&Account{UID: "u2", Realm: "cn"})
	if tok != "v3:pushed-u2-tok" || src != "pushed_account" || plat != "macos" {
		t.Fatalf("pool2 persisted u2 got (%q, %q, %q)", tok, src, plat)
	}

	// Deleting account cleans its pushed token.
	if _, _, err := pool2.Import([]*Account{{
		UID: "u2", Realm: "cn", Domain: "copilot.tencent.com", AccessToken: "at-u2-12345", Enabled: true,
	}}); err != nil {
		t.Fatalf("import u2: %v", err)
	}
	if err := pool2.Delete("u2"); err != nil {
		t.Fatalf("delete u2: %v", err)
	}
	if pool2.DeviceTokenStatus().PushedAccounts != 0 {
		t.Fatalf("expected pushed account token removed after account delete")
	}

	// Global push expires after TTL.
	empty := ""
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &empty}); err != nil {
		t.Fatalf("clear dir path: %v", err)
	}
	cur = cur.Add(601 * time.Second)
	tok, src, _ = pool2.ResolveDeviceTokenWithPlatform(&Account{UID: "u3", Realm: "cn"})
	if tok != "" || src != "none" {
		t.Fatalf("expected expired global push to be pruned, got (%q, %q)", tok, src)
	}
}
