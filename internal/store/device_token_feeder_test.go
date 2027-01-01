package store

import (
	"context"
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

func TestDeviceTokenUIDScopedFeederStatusAndTest(t *testing.T) {
	var sawUID atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("uid") != "u-direct" {
			http.NotFound(w, r)
			return
		}
		sawUID.Store(true)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"token":"v3:uid-scoped-token-777","updatedAt":1800000000}`))
	}))
	defer srv.Close()

	pool, cfg, _ := newFeederPool(t)
	feeders := []config.DeviceTokenFeeder{
		{Name: "uid-scoped", URL: srv.URL + "/api/dt/token", UIDs: []string{"u-direct"}},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFeeders: &feeders}); err != nil {
		t.Fatalf("update settings: %v", err)
	}
	tok, src := pool.ResolveDeviceToken(&Account{UID: "u-direct", Realm: "cn"})
	if tok != "v3:uid-scoped-token-777" || src != "feeder:uid-scoped" {
		t.Fatalf("uid feeder got (%q,%q)", tok, src)
	}
	st := pool.DeviceTokenStatus()
	if len(st.Feeders) != 1 || !st.Feeders[0].Ready || st.Feeders[0].Length != len(tok) {
		t.Fatalf("uid feeder status was not aggregated from account cache: %+v", st.Feeders)
	}
	ts := pool.TestFeeder(feeders[0])
	if !ts.Ready || ts.Error != "" || !sawUID.Load() {
		t.Fatalf("explicit feeder test did not use bound UID: %+v", ts)
	}
}

func TestUnboundFactoryFeederAvoidsEmptyUIDProbe(t *testing.T) {
	var sawEmptyUIDToken atomic.Bool
	var sawOverview atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/overview":
			sawOverview.Store(true)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"machines":[]}`))
		case "/api/dt/token":
			if strings.TrimSpace(r.URL.Query().Get("uid")) == "" {
				sawEmptyUIDToken.Store(true)
				http.Error(w, `{"ok":false,"error":"accountUid required"}`, http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"token":"v3:factory-default-token","updatedAt":1800000000}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	pool, cfg, _ := newFeederPool(t)
	feeders := []config.DeviceTokenFeeder{
		{Name: "turing-device-factory", URL: srv.URL + "/api/dt/token", APIKey: "secret"},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFeeders: &feeders, DefaultFeeder: ptrString("turing-device-factory")}); err != nil {
		t.Fatalf("update settings: %v", err)
	}
	st := pool.DeviceTokenStatus()
	if sawEmptyUIDToken.Load() {
		t.Fatalf("status check must not send empty-UID probe to /api/dt/token")
	}
	if len(st.Feeders) != 1 || st.Feeders[0].Error != "待测试 / 尚未拉取" {
		t.Fatalf("unexpected unbound factory status: %+v", st.Feeders)
	}
	ts := pool.TestFeeder(feeders[0])
	if !sawOverview.Load() || sawEmptyUIDToken.Load() {
		t.Fatalf("expected TestFeeder to probe /api/overview, overview=%v emptyUID=%v", sawOverview.Load(), sawEmptyUIDToken.Load())
	}
	if !ts.Ready || ts.Error != "" || ts.Masked != "factory" {
		t.Fatalf("unexpected TestFeeder result: %+v", ts)
	}
	tok, src := pool.ResolveDeviceToken(&Account{UID: "u-default-1", Realm: "cn"})
	if tok != "v3:factory-default-token" || src != "feeder:turing-device-factory" {
		t.Fatalf("default factory resolve got (%q,%q)", tok, src)
	}
	stAfter := pool.DeviceTokenStatus()
	if len(stAfter.Feeders) != 1 || !stAfter.Feeders[0].Ready || stAfter.Feeders[0].Length != len(tok) {
		t.Fatalf("expected status to reuse latest cached factory token: %+v", stAfter.Feeders)
	}
}

func ptrString(s string) *string { return &s }

func TestDeviceTokenHTTPFeederUpdatedAtAndExpiry(t *testing.T) {
	if DeviceTokenStaleSeconds != 360 {
		t.Fatalf("expected DeviceTokenStaleSeconds=360, got %d", DeviceTokenStaleSeconds)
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

	// Transient failure at 320s post-issuance (<=360s): keeps token, surfaces error.
	failReq.Store(true)
	cur = cur.Add(310 * time.Second) // age = 320s
	tok, _ = pool.ResolveDeviceToken(&Account{UID: "u-1", Realm: "cn"})
	if tok != "v3:fresh-token-abc" {
		t.Fatalf("expected token kept within 360s grace window, got %q", tok)
	}
	st = pool.DeviceTokenStatus()
	if len(st.Feeders) != 1 || st.Feeders[0].Error == "" {
		t.Fatalf("expected error surfaced during transient outage, got %+v", st.Feeders)
	}

	// Failure past 360s post-issuance: drops expired token immediately and stays pinned.
	cur = cur.Add(70 * time.Second) // age = 390s
	tok, src = pool.ResolveDeviceToken(&Account{UID: "u-1", Realm: "cn"})
	if tok != "" || src != "feeder_unavailable:sealos-1" {
		t.Fatalf("expected expired token dropped past 360s, got (%q,%q)", tok, src)
	}

	// Server recovers but keeps returning a stuck old updatedAt (>360s): must reject.
	failReq.Store(false)
	issuedAt.Store(cur.Unix() - 370)
	ts := pool.TestFeeder(feeders[0])
	if ts.Ready || !strings.Contains(ts.Error, "过期") {
		t.Fatalf("expected stale remote updatedAt rejected, got %+v", ts)
	}
}

func TestDeviceTokenDirectAccountLinkSendsUIDCachesPerUIDAndMapsErrors(t *testing.T) {
	var hits atomic.Int64
	var lastUID atomic.Value
	var lastFresh atomic.Value
	var mode atomic.Int32 // 0=ok, 1=403, 2=429
	cur := time.Unix(1800000000, 0)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		lastUID.Store(r.URL.Query().Get("uid"))
		lastFresh.Store(r.URL.Query().Get("fresh"))
		switch mode.Load() {
		case 1:
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		case 2:
			http.Error(w, "too many", http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"ok":true,"token":"v3:direct-%d-xyz","updatedAt":%d}`, n, cur.Unix())
	}))
	defer srv.Close()

	pool, cfg, _ := newFeederPool(t)
	pool.ensureDeviceTokenCache().now = func() time.Time { return cur }
	feeders := []config.DeviceTokenFeeder{
		{Name: "sh1-u1", URL: srv.URL + "/api/dt/secret_link_token_123456", UIDs: []string{"uid-1"}},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFeeders: &feeders}); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	tok1, src1 := pool.ResolveDeviceToken(&Account{UID: "uid-1", Realm: "cn"})
	if tok1 != "v3:direct-1-xyz" || src1 != "feeder:sh1-u1" {
		t.Fatalf("call 1 got (%q,%q)", tok1, src1)
	}
	if gotUID, _ := lastUID.Load().(string); gotUID != "uid-1" {
		t.Fatalf("expected uid=uid-1 query sent, got %q", gotUID)
	}
	if gotFresh, _ := lastFresh.Load().(string); gotFresh != "" {
		t.Fatalf("direct /api/dt/ link should not append fresh=1, got %q", gotFresh)
	}

	// Within 300s, same UID reuses its own cached token to avoid hammering upstream feeders
	cur = cur.Add(240 * time.Second)
	tokCached, _ := pool.ResolveDeviceToken(&Account{UID: "uid-1", Realm: "cn"})
	if tokCached != "v3:direct-1-xyz" || hits.Load() != 1 {
		t.Fatalf("expected same-UID cache reuse within 300s, got tok=%q hits=%d", tokCached, hits.Load())
	}

	// After 301s, fetches a fresh token
	cur = cur.Add(61 * time.Second)
	tok2, _ := pool.ResolveDeviceToken(&Account{UID: "uid-1", Realm: "cn"})
	if tok2 != "v3:direct-2-xyz" || hits.Load() != 2 {
		t.Fatalf("expected refresh after 300s on /api/dt/ link, got tok2=%q hits=%d", tok2, hits.Load())
	}

	// 403 and 429 produce clear error messages
	mode.Store(1)
	ts403 := pool.TestFeeder(feeders[0])
	if !strings.Contains(ts403.Error, "403") || !strings.Contains(ts403.Error, "UID") {
		t.Fatalf("expected 403 error detail, got %q", ts403.Error)
	}
	mode.Store(2)
	ts429 := pool.TestFeeder(feeders[0])
	if !strings.Contains(ts429.Error, "429") || !strings.Contains(ts429.Error, "频率") {
		t.Fatalf("expected 429 error detail, got %q", ts429.Error)
	}
}

func TestFeederContextCancelAbortsImmediately(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			select {
			case <-time.After(5 * time.Second):
				_, _ = w.Write([]byte(`{"ok":true,"token":"v3:slow-token"}`))
			case <-r.Context().Done():
			}
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"token":"v3:recovered-token"}`))
	}))
	defer srv.Close()

	pool, cfg, _ := newFeederPool(t)
	feeders := []config.DeviceTokenFeeder{
		{Name: "slow-fc", URL: srv.URL + "/token/sz1", UIDs: []string{"uid-slow"}},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFeeders: &feeders}); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	tok, src, _ := pool.ResolveDeviceTokenWithPlatformContext(ctx, &Account{UID: "uid-slow", Realm: "cn"})
	elapsed := time.Since(start)
	if tok != "" || src != "feeder_unavailable:slow-fc" {
		t.Fatalf("expected canceled empty result, got tok=%q src=%q", tok, src)
	}
	if elapsed > time.Second {
		t.Fatalf("expected prompt cancellation, took %v", elapsed)
	}

	// Cancellation must not poison the cache: the very next call retries immediately and succeeds.
	tok2, src2, _ := pool.ResolveDeviceTokenWithPlatformContext(context.Background(), &Account{UID: "uid-slow", Realm: "cn"})
	if tok2 != "v3:recovered-token" || src2 != "feeder:slow-fc" {
		t.Fatalf("expected immediate retry after cancel, got tok=%q src=%q", tok2, src2)
	}
}

func TestViewsAndResolveCachedNeverHitHTTPFeeder(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"ok":false,"error":"rate limit exceeded (2/min)"}`))
	}))
	defer srv.Close()

	pool, cfg, _ := newFeederPool(t)
	acc := &Account{UID: "c2ac5d93-2df8-4d4e-a3d4-b589b4f0c074", Realm: "cn", AccessToken: "ck_tok", Enabled: true}
	if _, _, err := pool.Import([]*Account{acc}); err != nil {
		t.Fatalf("import: %v", err)
	}
	feeders := []config.DeviceTokenFeeder{
		{Name: "dt-c2ac5d93", URL: srv.URL + "/api/dt/link_tok", UIDs: []string{acc.UID}},
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{DeviceTokenFeeders: &feeders}); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	// Repeated Views() and ResolveDeviceTokenCached() must not trigger any outbound HTTP request.
	for i := 0; i < 3; i++ {
		views := pool.Views()
		if len(views) != 1 || views[0].TuringMode != "feeder_pending" {
			t.Fatalf("expected feeder_pending for bound unfetched feeder, got %+v", views)
		}
		tok, _, _ := pool.ResolveDeviceTokenCached(acc)
		if tok != "" {
			t.Fatalf("expected empty cached token before fetch, got %q", tok)
		}
	}
	if got := hits.Load(); got != 0 {
		t.Fatalf("expected 0 HTTP hits from Views/ResolveDeviceTokenCached, got %d", got)
	}

	// Active TestFeeder must surface upstream 429 JSON error message.
	ts := pool.TestFeeder(feeders[0])
	if !strings.Contains(ts.Error, "429") || !strings.Contains(ts.Error, "rate limit exceeded (2/min)") {
		t.Fatalf("expected upstream 429 detail to be surfaced, got %q", ts.Error)
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("expected exactly 1 HTTP hit from TestFeeder, got %d", got)
	}

	// Even after error cache expires, Views() still must NOT re-fetch.
	pool.ensureDeviceTokenCache().now = func() time.Time { return time.Now().Add(10 * time.Second) }
	_ = pool.Views()
	if got := hits.Load(); got != 1 {
		t.Fatalf("expected Views() not to retry after error cache TTL, got %d hits", got)
	}
}
