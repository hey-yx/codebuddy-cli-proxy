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

	// Deterministic clock for 60s TTL verification.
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

	// TTL cache holds old value within 60s, picks up new value after Reload or 60s.
	if err := os.WriteFile(tokFile, []byte("v3:file-token-rotated-9999\n"), 0600); err != nil {
		t.Fatalf("rotate token file: %v", err)
	}
	cur = cur.Add(30 * time.Second)
	tok, _ = pool.ResolveDeviceToken(cnAcc)
	if tok != "v3:file-token-1234567890" {
		t.Fatalf("expected cached token within 60s TTL, got %q", tok)
	}
	st := pool.ReloadDeviceToken()
	if !st.Loaded || st.Length != len("v3:file-token-rotated-9999") || st.Masked != "v3:fil…9999" {
		t.Fatalf("unexpected reload status: %+v", st)
	}
	if strings.Contains(st.Masked, "rotated") {
		t.Fatalf("masked token must not leak raw middle content: %q", st.Masked)
	}

	// Advance past 60s TTL after updating file again.
	if err := os.WriteFile(tokFile, []byte("v3:file-token-ttl-expired-1111\n"), 0600); err != nil {
		t.Fatalf("update token file: %v", err)
	}
	cur = cur.Add(61 * time.Second)
	tok, _ = pool.ResolveDeviceToken(cnAcc)
	if tok != "v3:file-token-ttl-expired-1111" {
		t.Fatalf("expected refreshed token after TTL expiry, got %q", tok)
	}
}

func TestDeviceTokenValidationAndFallback(t *testing.T) {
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

	// File over 1KB -> rejected.
	big := filepath.Join(dir, "big.txt")
	if err := os.WriteFile(big, []byte(strings.Repeat("a", DeviceTokenMaxBytes+1)), 0600); err != nil {
		t.Fatalf("write big file: %v", err)
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &big}); err != nil {
		t.Fatalf("set big path: %v", err)
	}
	st = pool.ReloadDeviceToken()
	if st.Loaded || !strings.Contains(st.Error, "1KB") {
		t.Fatalf("expected 1KB limit error, got %+v", st)
	}

	// Multiline file -> rejected.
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
}
