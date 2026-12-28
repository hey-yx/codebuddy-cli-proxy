package store

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"codebuddy-cli-proxy/internal/config"
)

func newFeederPool(t *testing.T) (*Pool, *config.Manager, string) {
	t.Helper()
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}
	return pool, cfg, dir
}

func writeFeederFile(t *testing.T, dir, name, tok string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(tok+"\n"), 0600); err != nil {
		t.Fatalf("write feeder token: %v", err)
	}
	return p
}

func TestDeviceTokenFeederAccounts(t *testing.T) {
	pool, cfg, dir := newFeederPool(t)
	fa := writeFeederFile(t, dir, "feeder-a.txt", "v3:feedera-token-111")
	fb := writeFeederFile(t, dir, "feeder-b.txt", "v3:feederb-token-222")
	fd := writeFeederFile(t, dir, "feeder-default.txt", "v3:feederdefault-333")

	feeders := []config.DeviceTokenFeeder{
		{Name: "feeder-a", Path: fa, UIDs: []string{"u-a1", "u-a2"}},
		{Name: "feeder-b", Path: fb, UIDPrefixes: []string{"grp-b-"}},
		{Name: "default", Path: fd},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{
		DeviceTokenFeeders: &feeders,
	}); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	a1 := &Account{UID: "u-a1", Realm: "cn"}
	tok, src := pool.ResolveDeviceToken(a1)
	if tok != "v3:feedera-token-111" || src != "feeder:feeder-a" {
		t.Fatalf("a1 got (%q,%q), want feeder-a token", tok, src)
	}
	b := &Account{UID: "grp-b-9", Realm: "cn"}
	tok, src = pool.ResolveDeviceToken(b)
	if tok != "v3:feederb-token-222" || src != "feeder:feeder-b" {
		t.Fatalf("prefix account got (%q,%q), want feeder-b token", tok, src)
	}
	// Unassigned account falls back to default feeder.
	u := &Account{UID: "u-other", Realm: "cn"}
	tok, src = pool.ResolveDeviceToken(u)
	if tok != "v3:feederdefault-333" || src != "feeder:default" {
		t.Fatalf("unassigned got (%q,%q), want default feeder", tok, src)
	}
	// Per-account push still wins over feeders.
	if _, err := pool.PushDeviceToken("u-a1", "v3:pushed-account-444", 600, "windows"); err != nil {
		t.Fatalf("push account token: %v", err)
	}
	tok, src = pool.ResolveDeviceToken(a1)
	if tok != "v3:pushed-account-444" || src != "pushed_account" {
		t.Fatalf("pushed account got (%q,%q), want pushed_account", tok, src)
	}
}

func TestDeviceTokenFeederDisabledFallsBack(t *testing.T) {
	pool, cfg, dir := newFeederPool(t)
	fa := writeFeederFile(t, dir, "feeder-a.txt", "v3:feedera-token-555")
	disabled := false
	feeders := []config.DeviceTokenFeeder{
		{Name: "feeder-a", Path: fa, UIDs: []string{"u-a1"}, Enabled: &disabled},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFeeders: &feeders}); err != nil {
		t.Fatalf("update settings: %v", err)
	}
	tok, src := pool.ResolveDeviceToken(&Account{UID: "u-a1", Realm: "cn"})
	if tok != "" || src != "none" {
		t.Fatalf("disabled feeder should not resolve, got (%q,%q)", tok, src)
	}
}

func TestDeviceTokenFeederPersists(t *testing.T) {
	pool, cfg, dir := newFeederPool(t)
	fa := writeFeederFile(t, dir, "feeder-a.txt", "v3:persist-feeder-666")
	feeders := []config.DeviceTokenFeeder{{Name: "feeder-a", Path: fa, UIDs: []string{"u-a1"}}}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFeeders: &feeders}); err != nil {
		t.Fatalf("update settings: %v", err)
	}
	// Reload config from disk and check feeders survive restart.
	cfg2, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("reload config: %v", err)
	}
	got := cfg2.Snapshot().DeviceTokenFeeders
	if len(got) != 1 || got[0].Name != "feeder-a" || got[0].Path != fa || len(got[0].UIDs) != 1 || got[0].UIDs[0] != "u-a1" {
		t.Fatalf("feeders not persisted: %+v", got)
	}
	_ = pool
}

func TestDeviceTokenFeederOverridesSingleFileAndReportsStatus(t *testing.T) {
	pool, cfg, dir := newFeederPool(t)
	globalFile := writeFeederFile(t, dir, "global.txt", "v3:global-file-000")
	fa := writeFeederFile(t, dir, "feeder-a.txt", "v3:feedera-token-777")
	fb := writeFeederFile(t, dir, "feeder-b.txt", "v3:feederb-token-888")

	// Prefix feeder-b vs exact UID in feeder-a: exact UID must win across feeders.
	feeders := []config.DeviceTokenFeeder{
		{Name: "feeder-b", Path: fb, UIDPrefixes: []string{"grp-"}},
		{Name: "feeder-a", Path: fa, UIDs: []string{"grp-special"}},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{
		DeviceTokenFile:    &globalFile,
		DeviceTokenFeeders: &feeders,
	}); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	tok, src := pool.ResolveDeviceToken(&Account{UID: "grp-special", Realm: "cn"})
	if tok != "v3:feedera-token-777" || src != "feeder:feeder-a" {
		t.Fatalf("exact uid should beat prefix and global file, got (%q,%q)", tok, src)
	}
	tok, src = pool.ResolveDeviceToken(&Account{UID: "grp-1", Realm: "cn"})
	if tok != "v3:feederb-token-888" || src != "feeder:feeder-b" {
		t.Fatalf("prefix should beat global file, got (%q,%q)", tok, src)
	}
	tok, src = pool.ResolveDeviceToken(&Account{UID: "unassigned", Realm: "cn"})
	if tok != "v3:global-file-000" || src != "file_token" {
		t.Fatalf("unassigned should fall back to deviceTokenFile, got (%q,%q)", tok, src)
	}

	// Clearing deviceTokenFile should still report feeder-only status as configured & ready.
	empty := ""
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFile: &empty}); err != nil {
		t.Fatalf("clear deviceTokenFile: %v", err)
	}
	st := pool.ReloadDeviceToken()
	if !st.Configured || !st.Ready || st.Mode != "feeder" || len(st.Feeders) != 2 {
		t.Fatalf("unexpected feeder-only status: %+v", st)
	}
}

func TestDeviceTokenHTTPFeederAuthAndJSON(t *testing.T) {
	const secret = "my-secret-feeder-key"
	var sawBearer, sawHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawBearer = r.Header.Get("Authorization")
		sawHeader = r.Header.Get("X-Feeder-Key")
		if sawHeader != secret {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"token":"v3:http-feeder-token-999"}`))
	}))
	defer srv.Close()

	pool, cfg, _ := newFeederPool(t)
	feeders := []config.DeviceTokenFeeder{
		{Name: "remote-1", URL: srv.URL + "/token", APIKey: secret, UIDs: []string{"u-http-1"}},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFeeders: &feeders}); err != nil {
		t.Fatalf("update settings: %v", err)
	}
	tok, src := pool.ResolveDeviceToken(&Account{UID: "u-http-1", Realm: "cn"})
	if tok != "v3:http-feeder-token-999" || src != "feeder:remote-1" {
		t.Fatalf("http feeder got (%q,%q), want remote-1 token", tok, src)
	}
	if sawBearer != "Bearer "+secret || sawHeader != secret {
		t.Fatalf("unexpected auth headers: bearer=%q x-feeder-key=%q", sawBearer, sawHeader)
	}
	// Redacted view must not expose raw apiKey.
	redacted := config.RedactedFeeders(cfg.Snapshot().DeviceTokenFeeders)
	if len(redacted) != 1 || !redacted[0].HasAPIKey {
		t.Fatalf("expected redacted hasApiKey=true, got %+v", redacted)
	}
	// Wrong key should fail TestFeeder cleanly.
	bad := config.DeviceTokenFeeder{Name: "bad", URL: srv.URL + "/token", APIKey: "wrong"}
	ts := pool.TestFeeder(bad)
	if ts.Ready || ts.Error == "" {
		t.Fatalf("expected bad key test failure, got %+v", ts)
	}
	// Plain-text HTTP endpoint should also work.
	plainSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("v3:plain-http-token-123\n"))
	}))
	defer plainSrv.Close()
	okTS := pool.TestFeeder(config.DeviceTokenFeeder{Name: "plain", URL: plainSrv.URL})
	if !okTS.Ready || okTS.Mode != "http" || okTS.Length != len("v3:plain-http-token-123") {
		t.Fatalf("expected plain HTTP feeder ready, got %+v", okTS)
	}
	// Updating without apiKey must preserve existing key.
	if _, err := cfg.UpsertDeviceTokenFeeder(config.DeviceTokenFeeder{
		Name: "remote-1",
		URL:  srv.URL + "/token",
		UIDs: []string{"u-http-1", "u-http-2"},
	}, false, true); err != nil {
		t.Fatalf("upsert preserve key: %v", err)
	}
	gotCfg := cfg.Snapshot()
	if gotCfg.DefaultFeeder != "remote-1" || gotCfg.DeviceTokenFeeders[0].APIKey != secret {
		t.Fatalf("expected preserved apiKey and defaultFeeder=remote-1, got %+v", gotCfg)
	}
}

func TestDeviceTokenHTTPFeederUpdatedAtAndExpiry(t *testing.T) {
	if DeviceTokenStaleSeconds != 240 {
		t.Fatalf("expected DeviceTokenStaleSeconds=240, got %d", DeviceTokenStaleSeconds)
	}
	var failReq atomic.Bool
	var issuedAt atomic.Int64
	cur := time.Unix(1800000000, 0)
	issuedAt.Store(cur.Unix() - 10)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failReq.Load() {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"ok":true,"token":"v3:fresh-token-abc","updatedAt":%d}`, issuedAt.Load())
	}))
	defer srv.Close()

	pool, cfg, _ := newFeederPool(t)
	pool.ensureDeviceTokenCache().now = func() time.Time { return cur }

	feeders := []config.DeviceTokenFeeder{
		{Name: "sealos-1", URL: srv.URL + "/token/1", UIDs: []string{"u-1"}},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFeeders: &feeders}); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	// Fresh token accepted and records server updatedAt as mtime.
	tok, src := pool.ResolveDeviceToken(&Account{UID: "u-1", Realm: "cn"})
	if tok != "v3:fresh-token-abc" || src != "feeder:sealos-1" {
		t.Fatalf("expected fresh token, got (%q,%q)", tok, src)
	}
	st := pool.DeviceTokenStatus()
	if st.UpdatedAt != issuedAt.Load() {
		t.Fatalf("expected updatedAt=%d, got %d", issuedAt.Load(), st.UpdatedAt)
	}

	// Transient failure at 200s post-issuance (<=240s): keeps token, surfaces error.
	failReq.Store(true)
	cur = cur.Add(190 * time.Second) // age = 200s
	tok, _ = pool.ResolveDeviceToken(&Account{UID: "u-1", Realm: "cn"})
	if tok != "v3:fresh-token-abc" {
		t.Fatalf("expected token kept within 240s grace window, got %q", tok)
	}
	st = pool.DeviceTokenStatus()
	if len(st.Feeders) != 1 || st.Feeders[0].Error == "" {
		t.Fatalf("expected error surfaced during transient outage, got %+v", st.Feeders)
	}

	// Failure past 240s post-issuance: drops expired token immediately.
	cur = cur.Add(70 * time.Second) // age = 270s
	tok, src = pool.ResolveDeviceToken(&Account{UID: "u-1", Realm: "cn"})
	if tok != "" || src != "none" {
		t.Fatalf("expected expired token dropped past 240s, got (%q,%q)", tok, src)
	}

	// Server recovers but keeps returning a stuck old updatedAt (>240s): must reject.
	failReq.Store(false)
	issuedAt.Store(cur.Unix() - 250)
	ts := pool.TestFeeder(feeders[0])
	if ts.Ready || !strings.Contains(ts.Error, "过期") {
		t.Fatalf("expected stale remote updatedAt rejected, got %+v", ts)
	}
}
