package store

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"workbuddy2api-pure/internal/config"
	"workbuddy2api-pure/internal/protocol"
)

const testJWT = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ1aWRfMSIsImV4cCI6MTk5OTk5OTk5OX0.sig"

func TestParseImportPayloadCleanAnd86JSON(t *testing.T) {
	cleanJSON := []byte(`{
		"uid": "uid_clean",
		"realm": "cn",
		"accessToken": "` + testJWT + `",
		"refreshToken": "rt-1",
		"deviceId": "dev-1",
		"deviceName": "ubuntu-abc",
		"protocolRev": "cli-clean-v4"
	}`)
	accs, warns, err := ParseImportPayload(cleanJSON)
	if err != nil || len(accs) != 1 || len(warns) != 0 {
		t.Fatalf("clean import failed: accs=%d warns=%v err=%v", len(accs), warns, err)
	}
	if accs[0].ClientPlatform != "linux" || accs[0].ClientVersion != "2.192.0" || accs[0].DeviceID != "dev-1" {
		t.Fatalf("unexpected clean account: %+v", accs[0])
	}

	nestedJSON := []byte(`{"accounts":[{
		"accessToken": "` + testJWT + `",
		"refreshToken": "rt-2",
		"deviceProfile": {"clientPlatform": "windows", "os": "win32", "arch": "x64", "clientVersion": "2.192.0"}
	}]}`)
	accs2, _, err := ParseImportPayload(nestedJSON)
	if err != nil || len(accs2) != 1 {
		t.Fatalf("nested import failed: %v", err)
	}
	if accs2[0].UID != "uid_1" || accs2[0].ClientPlatform != "windows" {
		t.Fatalf("unexpected nested account: %+v", accs2[0])
	}

	mixedJSON := []byte(`[
		{"provider": "trae-cn", "uid": "t1", "accessToken": "` + testJWT + `"},
		{"provider": "raccoon", "uid": "r1", "accessToken": "` + testJWT + `"},
		{"provider": "workbuddy", "uid": "w1", "accessToken": "` + testJWT + `"}
	]`)
	accs3, warns3, err := ParseImportPayload(mixedJSON)
	if err != nil || len(accs3) != 1 || accs3[0].UID != "w1" || len(warns3) != 2 {
		t.Fatalf("mixed provider import failed: accs=%d warns=%v err=%v", len(accs3), warns3, err)
	}
}

func TestPoolPickAndBanHold(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = pool.Import([]*Account{
		{UID: "a1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "a2", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	if err != nil {
		t.Fatal(err)
	}
	acc, rel, err := pool.Pick("cn", "deepseek-v4.1-flash", "sess-1", nil)
	if err != nil || acc == nil {
		t.Fatalf("expected account, got err=%v", err)
	}
	rel()

	// Hitting 11140 bans the account AND pauses the realm to prevent chain bans.
	pool.NoteBanned(acc.UID, `{"code":11140}`)
	if pool.HoldRemaining("cn") <= 0 {
		t.Fatalf("expected realm hold after 11140")
	}
	if _, _, err := pool.Pick("cn", "deepseek-v4.1-flash", "sess-2", nil); err == nil {
		t.Fatalf("expected ErrPoolHold after 11140")
	}
	pool.ClearHold("cn")
	acc2, rel2, err := pool.Pick("cn", "deepseek-v4.1-flash", "sess-2", nil)
	if err != nil || acc2.UID == acc.UID {
		t.Fatalf("expected healthy peer after clearing hold, got %v err=%v", acc2, err)
	}
	rel2()
}

func TestFetchCreditsCooldown(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = pool.Import([]*Account{
		{UID: "c1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	if err != nil {
		t.Fatal(err)
	}
	rt := pool.ensureRuntime("c1")
	rt.mu.Lock()
	rt.lastCreditsAt = time.Now().Unix()
	rt.mu.Unlock()

	_, err = pool.FetchCredits(context.Background(), "c1")
	if err == nil {
		t.Fatalf("expected cooldown error")
	}
	if !errors.Is(err, ErrCreditsCooldown) {
		t.Fatalf("expected ErrCreditsCooldown, got %v", err)
	}
}

func TestSingleActiveModeAndSwitchCooldown(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	mode := "single_active"
	cool := 60
	if _, err := cfg.UpdateSettings(config.SettingsPatch{
		ScheduleMode:          &mode,
		SwitchCooldownSeconds: &cool,
	}); err != nil {
		t.Fatal(err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := pool.Import([]*Account{
		{UID: "s1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "s2", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	}); err != nil {
		t.Fatal(err)
	}

	// Two different sessions must still stick to the same single active account.
	a1, rel1, err := pool.Pick("cn", "deepseek-v4.1-flash", "sess-a", nil)
	if err != nil {
		t.Fatal(err)
	}
	rel1()
	a2, rel2, err := pool.Pick("cn", "deepseek-v4.1-flash", "sess-b", nil)
	if err != nil {
		t.Fatal(err)
	}
	rel2()
	if a1.UID != a2.UID {
		t.Fatalf("single_active must reuse %s for different sessions, got %s", a1.UID, a2.UID)
	}

	// When the active account is exhausted, switching inside cooldown must return ErrSwitchCooldown.
	pool.NoteBalanceExhausted(a1.UID, "402")
	if _, _, err := pool.Pick("cn", "deepseek-v4.1-flash", "sess-c", nil); !errors.Is(err, ErrSwitchCooldown) {
		t.Fatalf("expected ErrSwitchCooldown, got %v", err)
	}
}

func TestAccountLifecycleTimestampsAndReasons(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	firstAdded := time.Now().Unix() - 7200
	if _, _, err := pool.Import([]*Account{
		{UID: "lc1", Realm: "cn", AccessToken: testJWT, Enabled: true, AddedAt: firstAdded, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	}); err != nil {
		t.Fatal(err)
	}

	// Re-import must preserve AddedAt and bump LastImportedAt.
	if _, _, err := pool.Import([]*Account{
		{UID: "lc1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: time.Now().Unix() + 7200, ClientPlatform: "linux"},
	}); err != nil {
		t.Fatal(err)
	}
	views := pool.Views()
	if len(views) != 1 {
		t.Fatalf("expected 1 view, got %d", len(views))
	}
	if views[0].AddedAt != firstAdded {
		t.Fatalf("expected AddedAt=%d preserved, got %d", firstAdded, views[0].AddedAt)
	}
	if views[0].LastImportedAt <= firstAdded {
		t.Fatalf("expected LastImportedAt updated past %d, got %d", firstAdded, views[0].LastImportedAt)
	}

	// NoteSuccess sets LastSuccessAt; NoteError sets LastErrorAt & LastError.
	pool.NoteSuccess("lc1", "deepseek-v4.1-flash")
	views = pool.Views()
	if views[0].LastSuccessAt == 0 {
		t.Fatalf("expected LastSuccessAt recorded")
	}
	pool.NoteError("lc1", "upstream timeout")
	views = pool.Views()
	if views[0].LastErrorAt == 0 || views[0].LastError != "upstream timeout" {
		t.Fatalf("expected LastErrorAt & LastError recorded, got at=%d err=%q", views[0].LastErrorAt, views[0].LastError)
	}

	// NoteBanned persists BannedAt & BannedReason; Unban clears both.
	pool.NoteBanned("lc1", `{"code":11140,"msg":"unusual activity"}`)
	views = pool.Views()
	if !views[0].Banned || views[0].BannedAt == 0 || views[0].BannedReason == "" {
		t.Fatalf("expected banned metadata persisted, got %+v", views[0])
	}
	enableTrue := true
	if _, err := pool.Update("lc1", AccountPatch{Enabled: &enableTrue}); err == nil {
		t.Fatalf("expected enabling a banned account without unban to fail")
	}
	unban := true
	if _, err := pool.Update("lc1", AccountPatch{Unban: &unban}); err != nil {
		t.Fatal(err)
	}
	views = pool.Views()
	if views[0].Banned || views[0].BannedAt != 0 || views[0].BannedReason != "" {
		t.Fatalf("expected banned metadata cleared on unban, got %+v", views[0])
	}

	// Revoked accounts cannot be re-enabled directly without re-import/refresh.
	pool.mu.Lock()
	pool.accounts["lc1"].RefreshRevoked = true
	pool.accounts["lc1"].RevokedAt = time.Now().Unix()
	pool.accounts["lc1"].Enabled = false
	pool.mu.Unlock()
	if _, err := pool.Update("lc1", AccountPatch{Enabled: &enableTrue}); err == nil {
		t.Fatalf("expected enabling a revoked account to fail")
	}

	// Re-importing the SAME revoked refresh token must not resurrect the account.
	pool.mu.Lock()
	pool.accounts["lc1"].RefreshToken = "rt-dead"
	pool.mu.Unlock()
	if _, _, err := pool.Import([]*Account{{UID: "lc1", Realm: "cn", AccessToken: testJWT, RefreshToken: "rt-dead", Enabled: true}}); err != nil {
		t.Fatal(err)
	}
	if v := pool.Views()[0]; !v.RefreshRevoked || v.Enabled {
		t.Fatalf("same revoked token re-import must stay revoked+disabled, got %+v", v)
	}
	// A fresh refresh token clears the revocation.
	if _, _, err := pool.Import([]*Account{{UID: "lc1", Realm: "cn", AccessToken: testJWT, RefreshToken: "rt-new", Enabled: true}}); err != nil {
		t.Fatal(err)
	}
	if v := pool.Views()[0]; v.RefreshRevoked || !v.Enabled {
		t.Fatalf("new refresh token should recover account, got %+v", v)
	}

	// A manually disabled account stays disabled across re-import.
	off := false
	if _, err := pool.Update("lc1", AccountPatch{Enabled: &off}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := pool.Import([]*Account{{UID: "lc1", Realm: "cn", AccessToken: testJWT, RefreshToken: "rt-new", Enabled: true}}); err != nil {
		t.Fatal(err)
	}
	if v := pool.Views()[0]; v.Enabled {
		t.Fatalf("manual disable must survive re-import, got %+v", v)
	}
}

func TestParseImportPayloadArchAndRiskCodes(t *testing.T) {
	macJSON := []byte(`{
		"uid": "u_mac",
		"accessToken": "` + testJWT + `",
		"deviceProfile": {
			"clientPlatform": "macos",
			"os": "darwin",
			"arch": "aarch64",
			"deviceId": "dev-mac",
			"deviceName": "MacBook-Air-1",
			"protocolRev": "cli-clean-v3"
		}
	}`)
	accs, _, err := ParseImportPayload(macJSON)
	if err != nil || len(accs) != 1 {
		t.Fatalf("mac import failed: %v", err)
	}
	a := accs[0]
	if a.ClientPlatform != "macos" || a.OS != "darwin" || a.Arch != "arm64" || a.DeviceID != "dev-mac" || a.DeviceName != "MacBook-Air-1" || a.ProtocolRev != "cli-clean-v3" {
		t.Fatalf("unexpected mac profile: %+v", a)
	}

	winJSON := []byte(`{
		"uid": "u_win",
		"accessToken": "` + testJWT + `",
		"deviceProfile": {
			"clientPlatform": "windows",
			"os": "win32",
			"arch": "x86_64",
			"protocolRev": "cli-clean-v3"
		}
	}`)
	accsW, _, err := ParseImportPayload(winJSON)
	if err != nil || len(accsW) != 1 {
		t.Fatalf("win import failed: %v", err)
	}
	if accsW[0].ClientPlatform != "windows" || accsW[0].OS != "win32" || accsW[0].Arch != "x64" {
		t.Fatalf("unexpected win profile: %+v", accsW[0])
	}

	// Risk code checks: 11140/11142/17271..17276 are bans; 11141 is NOT a ban.
	for _, code := range []string{"11140", "11142", "17271", "17276"} {
		if !IsBannedBody(403, `{"code":`+code+`,"msg":"denied"}`) {
			t.Fatalf("expected code %s to be treated as ban", code)
		}
	}
	if IsBannedBody(403, `{"code":11141,"msg":"model_behavior_error"}`) {
		t.Fatalf("11141 must not be treated as account ban")
	}
	if !IsChannelError(400, `{"code":"11-128","msg":"Illegal API invocation from an unapproved channel"}`) {
		t.Fatalf("expected 400 / 11-128 to be detected as channel error")
	}
	if IsChannelError(403, `{"code":"11-128"}`) {
		t.Fatalf("403 must not match IsChannelError")
	}
}

func TestDeleteByStatuses(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	now := time.Now().Unix()
	_, _, err = p.Import([]*Account{
		{UID: "ok-1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: now + 3600, ClientPlatform: "linux"},
		{UID: "rev-1", Realm: "cn", AccessToken: testJWT, Enabled: false, RefreshRevoked: true, ExpiresAt: now + 3600, ClientPlatform: "linux"},
		{UID: "exp-1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: now - 10, ClientPlatform: "linux"},
		{UID: "ban-1", Realm: "cn", AccessToken: testJWT, Enabled: false, Banned: true, ExpiresAt: now - 10, ClientPlatform: "linux"},
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	removed := p.DeleteByStatuses([]string{"revoked", "expired"})
	if len(removed) != 2 {
		t.Fatalf("expected 2 removed (revoked+expired), got %v", removed)
	}
	if _, ok := p.Get("ok-1"); !ok {
		t.Fatalf("ok-1 should remain")
	}
	if _, ok := p.Get("ban-1"); !ok {
		t.Fatalf("ban-1 should remain when only cleaning revoked/expired")
	}
	if _, ok := p.Get("rev-1"); ok {
		t.Fatalf("rev-1 should be deleted")
	}
	if _, ok := p.Get("exp-1"); ok {
		t.Fatalf("exp-1 should be deleted")
	}
}

func TestPresenceBeatReportAndHeartbeat(t *testing.T) {
	var paths []string
	var repDevID, repChDevID, repDevName, repDomain string
	var hbDevID, hbChDevID, hbDevName, hbDomain string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/v3/config":
			if r.Method != http.MethodGet {
				t.Errorf("/v3/config must be GET, got %s", r.Method)
			}
			if r.Header.Get("X-Device-Id") != "" {
				t.Errorf("/v3/config must not send X-Device-Id")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
		case "/v2/plugin/auth/sessions/report":
			repDevID = r.Header.Get("X-Device-Id")
			repChDevID = r.Header.Get("X-Channel-Device-Id")
			repDevName = r.Header.Get("X-Device-Name")
			repDomain = r.Header.Get("X-Domain")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":0}`))
		case "/v2/plugin/auth/sessions/heartbeat":
			hbDevID = r.Header.Get("X-Device-Id")
			hbChDevID = r.Header.Get("X-Channel-Device-Id")
			hbDevName = r.Header.Get("X-Device-Name")
			hbDomain = r.Header.Get("X-Domain")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"next_heartbeat_seconds":120}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{CNChatUpstream: &srv.URL}); err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = p.Import([]*Account{
		{UID: "hb-1", Realm: "cn", Domain: "www.codebuddy.cn", AccessToken: testJWT, Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	if err != nil {
		t.Fatal(err)
	}

	next, err := p.PresenceBeat(context.Background(), "hb-1")
	if err != nil {
		t.Fatalf("PresenceBeat #1 failed: %v", err)
	}
	if next != 120*time.Second {
		t.Fatalf("expected 120s interval, got %v", next)
	}
	if len(paths) != 3 || paths[0] != "/v3/config" || paths[1] != "/v2/plugin/auth/sessions/report" || paths[2] != "/v2/plugin/auth/sessions/heartbeat" {
		t.Fatalf("unexpected call sequence: %v", paths)
	}
	if repDevID == "" || repChDevID != repDevID || repDevName == "" || repDomain != "www.codebuddy.cn" {
		t.Fatalf("bad report headers: devId=%q ch=%q name=%q domain=%q", repDevID, repChDevID, repDevName, repDomain)
	}
	if hbDevID != "" || hbChDevID != "" || hbDevName != "" || hbDomain != "www.codebuddy.cn" {
		t.Fatalf("heartbeat must strip device headers and keep domain: devId=%q ch=%q name=%q domain=%q", hbDevID, hbChDevID, hbDevName, hbDomain)
	}

	// Second beat must skip report for the same device fingerprint.
	paths = nil
	if _, err := p.PresenceBeat(context.Background(), "hb-1"); err != nil {
		t.Fatalf("PresenceBeat #2 failed: %v", err)
	}
	if len(paths) != 1 || paths[0] != "/v2/plugin/auth/sessions/heartbeat" {
		t.Fatalf("expected only heartbeat on 2nd beat, got %v", paths)
	}
}

func TestPoolPriorityScheduling(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	exp := time.Now().Unix() + 3600
	_, _, err = p.Import([]*Account{
		{UID: "a-low", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux", Priority: 0},
		{UID: "b-high1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux", Priority: 10},
		{UID: "c-high2", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux", Priority: 10},
		{UID: "d-neg", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux", Priority: -5},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Views keep a stable order (Realm ASC, AddedAt ASC, UID ASC) so editing priority does not reorder rows.
	views := p.Views()
	wantOrder := []string{"a-low", "b-high1", "c-high2", "d-neg"}
	for i, w := range wantOrder {
		if views[i].UID != w {
			t.Fatalf("views[%d] = %s, want %s", i, views[i].UID, w)
		}
	}

	// Highest tier rotates fairly without touching lower tiers.
	a1, r1, err := p.Pick("cn", "m", "s1", nil)
	if err != nil {
		t.Fatal(err)
	}
	r1()
	a2, r2, err := p.Pick("cn", "m", "s2", nil)
	if err != nil {
		t.Fatal(err)
	}
	r2()
	if (a1.UID != "b-high1" && a1.UID != "c-high2") || (a2.UID != "b-high1" && a2.UID != "c-high2") || a1.UID == a2.UID {
		t.Fatalf("expected rotation inside high tier, got %s then %s", a1.UID, a2.UID)
	}

	// Fallback to lower tier when higher tier is excluded.
	a3, r3, err := p.Pick("cn", "m", "s3", map[string]bool{"b-high1": true, "c-high2": true})
	if err != nil || a3.UID != "a-low" {
		t.Fatalf("expected fallback to a-low, got %v err=%v", a3, err)
	}
	r3()

	// Sticky session on a-low moves up to higher priority when available.
	a4, r4, err := p.Pick("cn", "m", "s3", nil)
	if err != nil || (a4.UID != "b-high1" && a4.UID != "c-high2") {
		t.Fatalf("expected sticky session to promote to high tier, got %v err=%v", a4, err)
	}
	r4()

	// Update validates bounds and re-import preserves manually configured priority.
	bad := 101
	if _, err := p.Update("a-low", AccountPatch{Priority: &bad}); err == nil {
		t.Fatalf("expected out-of-range priority error")
	}
	hi := 50
	if _, err := p.Update("a-low", AccountPatch{Priority: &hi}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Import([]*Account{
		{UID: "a-low", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux"},
	}); err != nil {
		t.Fatal(err)
	}
	got, ok := p.Get("a-low")
	if !ok || got.Priority != 50 {
		t.Fatalf("expected priority 50 preserved across re-import, got %+v", got)
	}

	// Single-active mode also prefers the higher-priority account.
	sm := "single_active"
	sc := 0
	if _, err := cfg.UpdateSettings(config.SettingsPatch{ScheduleMode: &sm, SwitchCooldownSeconds: &sc}); err != nil {
		t.Fatal(err)
	}
	sa, sr, err := p.Pick("cn", "m", "s4", nil)
	if err != nil || sa.UID != "a-low" {
		t.Fatalf("expected single_active to pick highest priority a-low (50), got %v err=%v", sa, err)
	}
	sr()

	// ParseImportPayload reads and clamps priority.
	parsed, _, err := ParseImportPayload([]byte(`{"uid":"imp-p","realm":"cn","accessToken":"` + testJWT + `","priority":150}`))
	if err != nil || len(parsed) != 1 || parsed[0].Priority != 100 {
		t.Fatalf("expected clamped imported priority 100, got %+v err=%v", parsed, err)
	}
}

func TestPickWaitSingleActiveQueuesSequentially(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	mode := "single_active"
	maxConc := 1
	qw := 5
	qm := 10
	if _, err := cfg.UpdateSettings(config.SettingsPatch{
		ScheduleMode:            &mode,
		MaxConcurrentPerAccount: &maxConc,
		QueueWaitSeconds:        &qw,
		QueueMaxSize:            &qm,
	}); err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	exp := time.Now().Unix() + 3600
	if _, _, err := p.Import([]*Account{
		{UID: "q1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux"},
		{UID: "q2", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux"},
	}); err != nil {
		t.Fatal(err)
	}

	var active, maxActive atomic.Int32
	var waitedCount atomic.Int32
	var mu sync.Mutex
	usedUIDs := make(map[string]int)
	errs := make([]error, 4)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			acc, rel, waited, err := p.PickWait(context.Background(), "cn", "deepseek-v4.1-flash", "s", nil)
			if err != nil {
				errs[idx] = err
				return
			}
			if waited > 0 {
				waitedCount.Add(1)
			}
			cur := active.Add(1)
			for {
				prev := maxActive.Load()
				if cur <= prev || maxActive.CompareAndSwap(prev, cur) {
					break
				}
			}
			mu.Lock()
			usedUIDs[acc.UID]++
			mu.Unlock()
			time.Sleep(25 * time.Millisecond)
			active.Add(-1)
			rel()
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("caller %d failed: %v", i, err)
		}
	}
	if maxActive.Load() != 1 {
		t.Fatalf("expected max concurrent holders == 1, got %d", maxActive.Load())
	}
	if len(usedUIDs) != 1 {
		t.Fatalf("expected all 4 callers to stay on single active account, got %+v", usedUIDs)
	}
	if waitedCount.Load() == 0 {
		t.Fatalf("expected at least one caller to wait in queue")
	}
}

func TestPickWaitQueueFullTimeoutCancelAndNoQueue(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	mode := "single_active"
	maxConc := 1
	qw := 1
	qm := 1
	if _, err := cfg.UpdateSettings(config.SettingsPatch{
		ScheduleMode:            &mode,
		MaxConcurrentPerAccount: &maxConc,
		QueueWaitSeconds:        &qw,
		QueueMaxSize:            &qm,
	}); err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Import([]*Account{
		{UID: "u1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	}); err != nil {
		t.Fatal(err)
	}

	// Hold the only slot.
	_, rel1, _, err := p.PickWait(context.Background(), "cn", "m", "s1", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Queue waiter #1 (occupies queueMax=1) and confirm it eventually times out if slot is not released.
	waiterDone := make(chan error, 1)
	go func() {
		_, r, _, e := p.PickWait(context.Background(), "cn", "m", "s2", nil)
		if r != nil {
			r()
		}
		waiterDone <- e
	}()
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		_, queued, _ := p.QueueStats()
		if queued == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, queued, _ := p.QueueStats(); queued != 1 {
		rel1()
		t.Fatalf("expected 1 queued waiter, got %d", queued)
	}

	// Waiter #2 hits queueMax=1 and must immediately return ErrQueueFull.
	if _, _, _, err := p.PickWait(context.Background(), "cn", "m", "s3", nil); !errors.Is(err, ErrQueueFull) {
		rel1()
		t.Fatalf("expected ErrQueueFull, got %v", err)
	}

	// Waiter #1 must return ErrQueueTimeout after ~1s.
	select {
	case err := <-waiterDone:
		if !errors.Is(err, ErrQueueTimeout) {
			rel1()
			t.Fatalf("expected ErrQueueTimeout, got %v", err)
		}
	case <-time.After(3 * time.Second):
		rel1()
		t.Fatalf("timed out waiting for ErrQueueTimeout")
	}

	// Test context cancellation + baton-pass: expand queueMax=2, queue C (cancel) and D (keep), release holder -> D succeeds.
	qm2 := 2
	qw2 := 3
	if _, err := cfg.UpdateSettings(config.SettingsPatch{QueueMaxSize: &qm2, QueueWaitSeconds: &qw2}); err != nil {
		rel1()
		t.Fatal(err)
	}
	ctxC, cancelC := context.WithCancel(context.Background())
	errC := make(chan error, 1)
	go func() {
		_, r, _, e := p.PickWait(ctxC, "cn", "m", "sC", nil)
		if r != nil {
			r()
		}
		errC <- e
	}()
	deadline = time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		_, queued, _ := p.QueueStats()
		if queued == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	errD := make(chan error, 1)
	go func() {
		_, r, _, e := p.PickWait(context.Background(), "cn", "m", "sD", nil)
		if r != nil {
			r()
		}
		errD <- e
	}()
	deadline = time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		_, queued, _ := p.QueueStats()
		if queued == 2 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancelC()
	select {
	case e := <-errC:
		if !errors.Is(e, context.Canceled) {
			rel1()
			t.Fatalf("expected context.Canceled for waiter C, got %v", e)
		}
	case <-time.After(time.Second):
		rel1()
		t.Fatalf("waiter C did not cancel promptly")
	}
	rel1()
	select {
	case e := <-errD:
		if e != nil {
			t.Fatalf("expected waiter D to succeed after C canceled, got %v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("waiter D was starved after C canceled")
	}

	// Test NoQueue mode (queueWaitSeconds=0) returns ErrAllBusy immediately.
	qw0 := 0
	if _, err := cfg.UpdateSettings(config.SettingsPatch{QueueWaitSeconds: &qw0}); err != nil {
		t.Fatal(err)
	}
	_, relHold, _, err := p.PickWait(context.Background(), "cn", "m", "h", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer relHold()
	if _, _, _, err := p.PickWait(context.Background(), "cn", "m", "noq", nil); !errors.Is(err, ErrAllBusy) {
		t.Fatalf("expected ErrAllBusy with queueWait=0, got %v", err)
	}
}

func TestRoundRobinPrefersLeastInflight(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	mode := "round_robin"
	maxConc := 3
	if _, err := cfg.UpdateSettings(config.SettingsPatch{
		ScheduleMode:            &mode,
		MaxConcurrentPerAccount: &maxConc,
	}); err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	exp := time.Now().Unix() + 3600
	if _, _, err := p.Import([]*Account{
		{UID: "rr1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux"},
		{UID: "rr2", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux"},
	}); err != nil {
		t.Fatal(err)
	}

	a1, r1, err := p.Pick("cn", "m", "s1", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r1()
	a2, r2, err := p.Pick("cn", "m", "s2", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r2()
	if a1.UID == a2.UID {
		t.Fatalf("expected round_robin to pick distinct idle accounts, both got %s", a1.UID)
	}
}

func TestIsQueueFullBodyAndCooldownBackoff(t *testing.T) {
	if !IsQueueFullBody(http.StatusTooManyRequests, `{"code":6021,"msg":"queue.full.title"}`) {
		t.Fatalf("expected 429/6021 to be detected as queue full")
	}
	if !IsQueueFullBody(http.StatusTooManyRequests, `{"code":"6021","msg":"busy"}`) {
		t.Fatalf("expected 429 string code 6021 to be detected as queue full")
	}
	if !IsQueueFullBody(http.StatusServiceUnavailable, `{"msg":"queue.full"}`) {
		t.Fatalf("expected 503 queue.full to be detected as queue full")
	}
	if IsQueueFullBody(http.StatusTooManyRequests, `{"code":429,"msg":"rate limit exceeded"}`) {
		t.Fatalf("regular 429 must not match IsQueueFullBody")
	}
	if IsQueueFullBody(http.StatusBadRequest, `{"code":6021}`) {
		t.Fatalf("400 must not match IsQueueFullBody")
	}

	// Verify exponential backoff curve (with midpoint jitter 0.5 -> factor 1.0).
	cases := []struct {
		strikes int
		want    time.Duration
	}{
		{1, 30 * time.Second},
		{2, 60 * time.Second},
		{3, 120 * time.Second},
		{4, 240 * time.Second},
		{5, 480 * time.Second},
		{6, 600 * time.Second},
		{10, 600 * time.Second},
	}
	for _, tc := range cases {
		if got := cooldownBackoffDuration(tc.strikes, 0.5); got != tc.want {
			t.Fatalf("strikes=%d midpoint backoff = %v, want %v", tc.strikes, got, tc.want)
		}
	}
	// Verify ±20% jitter bounds.
	if lo := cooldownBackoffDuration(1, 0.0); lo != 24*time.Second {
		t.Fatalf("expected lower jitter bound 24s, got %v", lo)
	}
	if hi := cooldownBackoffDuration(1, 1.0); hi != 36*time.Second {
		t.Fatalf("expected upper jitter bound 36s, got %v", hi)
	}

	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	exp := time.Now().Unix() + 3600
	if _, _, err := p.Import([]*Account{
		{UID: "cd1", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux"},
		{UID: "cd2", Realm: "cn", AccessToken: testJWT, Enabled: true, ExpiresAt: exp, ClientPlatform: "linux"},
	}); err != nil {
		t.Fatal(err)
	}

	// Explicit Retry-After is honored verbatim.
	p.NoteModelCooldownWithBackoff("cd1", "m", 45*time.Second, true, "429")
	p.NoteModelCooldownWithBackoff("cd2", "m", 15*time.Second, true, "429")
	if rem := p.MinModelCooldownRemaining("cn", "m"); rem < 13 || rem > 16 {
		t.Fatalf("expected shortest remaining cooldown ~15s, got %ds", rem)
	}

	// NoteSuccess clears strikes and cooldown for that model.
	p.NoteSuccess("cd1", "m")
	rt := p.ensureRuntime("cd1")
	rt.mu.Lock()
	s := rt.modelCooldownStrikes["m"]
	_, stillCooling := rt.modelCooldowns["m"]
	rt.mu.Unlock()
	if s != 0 || stillCooling {
		t.Fatalf("NoteSuccess must clear strikes and cooldown, got strikes=%d cooling=%v", s, stillCooling)
	}
}

func TestParseImportPayloadCreditsAndChannel(t *testing.T) {
	payload := []byte(`[
		{
			"uid": "only-rem",
			"realm": "cn",
			"accessToken": "` + testJWT + `",
			"platform": "CLI",
			"creditsRemain": 420.5
		},
		{
			"uid": "rem-total",
			"realm": "cn",
			"accessToken": "` + testJWT + `",
			"platform": "WorkBuddy",
			"creditsRemain": 1800,
			"creditsTotal": 2500
		},
		{
			"uid": "nested-credits",
			"realm": "cn",
			"accessToken": "` + testJWT + `",
			"platform": "linux",
			"protocolRev": "cli-clean-v4",
			"credits": {"remain": "300.25", "used": "199.75", "total": "500", "isPaidUser": true}
		},
		{
			"uid": "rem-used",
			"realm": "cn",
			"accessToken": "` + testJWT + `",
			"creditsRemain": 100,
			"creditsUsed": 400
		},
		{
			"uid": "total-used",
			"realm": "cn",
			"accessToken": "` + testJWT + `",
			"creditsTotal": 1000,
			"creditsUsed": 250
		},
		{
			"uid": "bad-credits",
			"realm": "cn",
			"accessToken": "` + testJWT + `",
			"creditsRemain": -5,
			"creditsTotal": "NaN"
		}
	]`)
	accs, _, err := ParseImportPayload(payload)
	if err != nil {
		t.Fatalf("ParseImportPayload failed: %v", err)
	}
	byUID := map[string]*Account{}
	for _, a := range accs {
		byUID[a.UID] = a
	}

	// Only creditsRemain must NOT fabricate Size == Remain.
	a1 := byUID["only-rem"]
	if a1.Credits == nil || a1.Credits.Remain != 420.5 || a1.Credits.Size != 0 || a1.Credits.Used != 0 {
		t.Fatalf("only-rem credits mismatch: %+v", a1.Credits)
	}
	if a1.AuthChannel != "CLI" || !a1.IsCLIChannel() {
		t.Fatalf("only-rem expected CLI channel, got authChannel=%q isCLI=%v", a1.AuthChannel, a1.IsCLIChannel())
	}

	// creditsRemain + creditsTotal derives Used.
	a2 := byUID["rem-total"]
	if a2.Credits == nil || a2.Credits.Remain != 1800 || a2.Credits.Size != 2500 || a2.Credits.Used != 700 {
		t.Fatalf("rem-total credits mismatch: %+v", a2.Credits)
	}
	if a2.AuthChannel != "WorkBuddy" || a2.IsCLIChannel() {
		t.Fatalf("rem-total expected WorkBuddy non-CLI channel, got authChannel=%q isCLI=%v", a2.AuthChannel, a2.IsCLIChannel())
	}

	// OS platform "linux" must not become AuthChannel; protocolRev cli-clean-v4 marks CLI.
	a3 := byUID["nested-credits"]
	if a3.Credits == nil || a3.Credits.Remain != 300.25 || a3.Credits.Used != 199.75 || a3.Credits.Size != 500 || !a3.Credits.IsPaidUser {
		t.Fatalf("nested-credits mismatch: %+v", a3.Credits)
	}
	if a3.AuthChannel != "CLI" || !a3.IsCLIChannel() {
		t.Fatalf("nested-credits expected CLI channel from protocolRev, got authChannel=%q isCLI=%v", a3.AuthChannel, a3.IsCLIChannel())
	}

	// creditsRemain + creditsUsed derives Size.
	a4 := byUID["rem-used"]
	if a4.Credits == nil || a4.Credits.Remain != 100 || a4.Credits.Used != 400 || a4.Credits.Size != 500 {
		t.Fatalf("rem-used credits mismatch: %+v", a4.Credits)
	}

	// creditsTotal + creditsUsed derives Remain.
	a5 := byUID["total-used"]
	if a5.Credits == nil || a5.Credits.Remain != 750 || a5.Credits.Used != 250 || a5.Credits.Size != 1000 {
		t.Fatalf("total-used credits mismatch: %+v", a5.Credits)
	}

	// Negative / NaN values are rejected.
	a6 := byUID["bad-credits"]
	if a6.Credits != nil {
		t.Fatalf("bad-credits expected nil, got %+v", a6.Credits)
	}
}

func TestImportCreditsMergePreservesLiveFetchTotal(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Now().Unix() - 100

	// 1. Legacy import fabricated Size == Remain with UpdatedAt == AddedAt == LastImportedAt.
	if _, _, err := p.Import([]*Account{{
		UID:            "m-legacy",
		Realm:          "cn",
		AccessToken:    testJWT,
		Enabled:        true,
		ClientPlatform: "linux",
		Credits:        &CreditSummary{Remain: 2000, Used: 0, Size: 2000, UpdatedAt: t0},
	}}); err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	p.accounts["m-legacy"].AddedAt = t0
	p.accounts["m-legacy"].LastImportedAt = t0
	p.mu.Unlock()

	if _, _, err := p.Import([]*Account{{
		UID:            "m-legacy",
		Realm:          "cn",
		AccessToken:    testJWT,
		Enabled:        true,
		ClientPlatform: "linux",
		Credits:        &CreditSummary{Remain: 1500, Used: 0, Size: 0, UpdatedAt: t0 + 10},
	}}); err != nil {
		t.Fatal(err)
	}
	gotLegacy, _ := p.Get("m-legacy")
	if gotLegacy.Credits == nil || gotLegacy.Credits.Size != 0 || gotLegacy.Credits.Remain != 1500 || gotLegacy.Credits.Used != 0 {
		t.Fatalf("legacy fabricated size should not be inherited, got %+v", gotLegacy.Credits)
	}

	// 2. Real FetchCredits has UpdatedAt > AddedAt and LastImportedAt: inherit Size and recompute Used.
	if _, _, err := p.Import([]*Account{{
		UID:            "m-live",
		Realm:          "cn",
		AccessToken:    testJWT,
		Enabled:        true,
		ClientPlatform: "linux",
		Credits:        &CreditSummary{Remain: 2000, Used: 500, Size: 2500, IsPaidUser: true, UpdatedAt: t0 + 50},
	}}); err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	p.accounts["m-live"].AddedAt = t0
	p.accounts["m-live"].LastImportedAt = t0
	p.mu.Unlock()

	if _, _, err := p.Import([]*Account{{
		UID:            "m-live",
		Realm:          "cn",
		AccessToken:    testJWT,
		Enabled:        true,
		ClientPlatform: "linux",
		Credits:        &CreditSummary{Remain: 1800, Used: 0, Size: 0, UpdatedAt: t0 + 60},
	}}); err != nil {
		t.Fatal(err)
	}
	gotLive, _ := p.Get("m-live")
	if gotLive.Credits == nil || gotLive.Credits.Size != 2500 || gotLive.Credits.Remain != 1800 || gotLive.Credits.Used != 700 || !gotLive.Credits.IsPaidUser {
		t.Fatalf("live FetchCredits size should be preserved and Used recomputed, got %+v", gotLive.Credits)
	}
}

func TestImportNewRefreshTokenResetsDevicePresence(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	first := &Account{
		UID:          "reauth-presence",
		Realm:        "cn",
		AccessToken:  testJWT,
		RefreshToken: "rt-old",
		DeviceID:     "dev-1",
		DeviceName:   "DESKTOP-1",
		DeviceReportedFP: deviceReportFingerprint(&Account{
			UID:        "reauth-presence",
			DeviceID:   "dev-1",
			DeviceName: "DESKTOP-1",
		}),
		Enabled: true,
	}
	if _, _, err := p.Import([]*Account{first}); err != nil {
		t.Fatalf("initial import: %v", err)
	}
	rt := p.ensureRuntime(first.UID)
	rt.nextHeartbeat = time.Now().Add(time.Hour).Unix()
	rt.configFetchedAt = time.Now().Unix()

	second := *first
	second.RefreshToken = "rt-new"
	second.DeviceReportedFP = ""
	if _, _, err := p.Import([]*Account{&second}); err != nil {
		t.Fatalf("reauth import: %v", err)
	}
	got, _ := p.Get(first.UID)
	if got.DeviceReportedFP != "" {
		t.Fatalf("new credentials must require a fresh presence report, got %q", got.DeviceReportedFP)
	}
	if rt.nextHeartbeat != 0 || rt.configFetchedAt != 0 {
		t.Fatalf("new credentials must make presence/config due immediately: next=%d cfg=%d", rt.nextHeartbeat, rt.configFetchedAt)
	}
}

func TestImportPreservesBoundDeviceTokenFeeder(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	enabled := true
	first := &Account{
		UID:          "reauth-feeder",
		Realm:        "cn",
		AccessToken:  testJWT,
		RefreshToken: "rt-old",
		DeviceToken:  "v3:" + strings.Repeat("a", 80),
		TuringFeeder: &config.DeviceTokenFeeder{
			Name:    "dt-reauth-feeder",
			URL:     "https://hub.example/api/dt/abc",
			Enabled: &enabled,
		},
		Enabled: true,
	}
	if _, _, err := p.Import([]*Account{first}); err != nil {
		t.Fatalf("initial import: %v", err)
	}
	second := *first
	second.RefreshToken = "rt-new"
	second.DeviceToken = "v3:" + strings.Repeat("b", 80)
	second.TuringFeeder = nil
	if _, _, err := p.Import([]*Account{&second}); err != nil {
		t.Fatalf("reauth import: %v", err)
	}
	got, _ := p.Get(first.UID)
	if got.TuringFeeder == nil || got.TuringFeeder.Name != "dt-reauth-feeder" || got.TuringFeeder.URL != "https://hub.example/api/dt/abc" {
		t.Fatalf("new credentials must keep the bound feeder, got %+v", got.TuringFeeder)
	}
}

func TestFetchCreditsParsesStringAndNumberCapacities(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != protocol.ResourceSummaryPath {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"code": 0,
			"data": {
				"IsPaidUser": true,
				"Packages": [
					{"CycleTotalCapacity": "500", "CycleRemainCapacity": "496.9"},
					{"CycleTotalCapacity": 100, "CycleUsedCapacity": "25.5"}
				]
			}
		}`))
	}))
	defer srv.Close()

	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{
		CNChatUpstream: &srv.URL,
	}); err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Import([]*Account{{
		UID:            "str-cap",
		Realm:          "cn",
		AccessToken:    testJWT,
		Enabled:        true,
		ExpiresAt:      time.Now().Unix() + 3600,
		ClientPlatform: "linux",
	}}); err != nil {
		t.Fatal(err)
	}

	got, err := p.FetchCredits(context.Background(), "str-cap")
	if err != nil {
		t.Fatalf("FetchCredits failed: %v", err)
	}
	if got.Size != 600 || got.Remain != 571.4 || got.Used != 28.6 || !got.IsPaidUser {
		t.Fatalf("unexpected credits summary: %+v", got)
	}
	views := p.Views()
	if len(views) != 1 || len(views[0].CreditHistory) != 1 {
		t.Fatalf("expected 1 creditHistory entry, got %+v", views)
	}
	if views[0].CreditHistory[0].Remain != 571.4 || views[0].CreditHistory[0].Delta != 0 {
		t.Fatalf("unexpected first creditHistory entry: %+v", views[0].CreditHistory[0])
	}
}

func TestFetchCreditsRecordsHistoryDelta(t *testing.T) {
	remain := "480.25"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != protocol.ResourceSummaryPath {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"IsPaidUser":false,"Packages":[{"CycleTotalCapacity":"500","CycleRemainCapacity":"` + remain + `"}]}}`))
	}))
	defer srv.Close()

	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{
		CNChatUpstream: &srv.URL,
	}); err != nil {
		t.Fatal(err)
	}
	p, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Import([]*Account{{
		UID:            "hist-acc",
		Realm:          "cn",
		AccessToken:    testJWT,
		Enabled:        true,
		ExpiresAt:      time.Now().Unix() + 3600,
		ClientPlatform: "linux",
	}}); err != nil {
		t.Fatal(err)
	}

	if _, err := p.FetchCredits(context.Background(), "hist-acc"); err != nil {
		t.Fatalf("first FetchCredits failed: %v", err)
	}
	// Reset cooldown to simulate a later manual refresh.
	rt := p.ensureRuntime("hist-acc")
	rt.mu.Lock()
	rt.lastCreditsAt = 0
	rt.mu.Unlock()
	remain = "470"
	if _, err := p.FetchCredits(context.Background(), "hist-acc"); err != nil {
		t.Fatalf("second FetchCredits failed: %v", err)
	}

	views := p.Views()
	if len(views) != 1 || len(views[0].CreditHistory) != 2 {
		t.Fatalf("expected 2 creditHistory entries, got %+v", views)
	}
	last := views[0].CreditHistory[1]
	if last.Remain != 470 || last.Delta != -10.25 {
		t.Fatalf("expected remain=470 delta=-10.25, got %+v", last)
	}
}

func TestParseRateLimitResetAndRetryAfterBody(t *testing.T) {
	now := time.Date(2027, 1, 1, 13, 30, 0, 0, time.UTC).Unix() // 2027-01-01 21:30:00 UTC+8
	want := time.Date(2027, 1, 2, 3, 52, 0, 0, time.UTC).Unix() // 2027-01-02 11:52:00 UTC+8

	cases := []struct {
		name string
		body string
		want int64
	}{
		{
			name: "zh 6004",
			body: `{"code":6004,"msg":"您的使用量已超出频率限制，将在 2027-01-02 11:52:00 UTC+8 重置"}`,
			want: want,
		},
		{
			name: "en 6004",
			body: `{"code":6004,"msg":"usage exceeds frequency limit, your usage will reset at 2027-01-02 11:52:00 UTC+8"}`,
			want: want,
		},
		{
			name: "unicode escaped zh",
			body: `{"code":"6004","msg":"\u5c06\u5728 2027-01-02 11:52:00 UTC+8 \u91cd\u7f6e"}`,
			want: want,
		},
		{
			name: "negative offset",
			body: `{"code":6004,"msg":"reset at 2027-01-01 22:52:00 UTC-5"}`,
			want: want,
		},
		{
			name: "half hour offset",
			body: `{"code":6004,"msg":"reset at 2027-01-02 09:22:00 UTC+5:30"}`,
			want: want,
		},
		{
			name: "past ignored",
			body: `{"code":6004,"msg":"将在 2027-01-01 21:29:59 UTC+8 重置"}`,
			want: 0,
		},
		{
			name: "far future ignored",
			body: `{"code":6004,"msg":"reset at 2150-01-01 00:00:00 UTC+0"}`,
			want: 0,
		},
		{
			name: "14003 no wall clock",
			body: `{"code":14003,"msg":"too many requests","retry_policy":{"retry":true,"retry_after":30}}`,
			want: 0,
		},
	}
	for _, tc := range cases {
		if got := parseRateLimitResetAt(tc.body, now); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}

	if !IsCapLimitBody(`{"code":6004,"msg":"cap"}`) || !IsCapLimitBody(`{"code":"6004"}`) {
		t.Fatalf("expected 6004 to match IsCapLimitBody")
	}
	if IsCapLimitBody(`{"code":14003,"msg":"too many requests"}`) {
		t.Fatalf("14003 must not match IsCapLimitBody")
	}
	if got := ParseRateLimitCode(`{"code":14003,"msg":"too many"}`); got != 14003 {
		t.Fatalf("expected code 14003, got %d", got)
	}
	if d, ok := ParseRetryAfterBody(`{"code":14003,"retry_policy":{"retry":true,"retry_after":30}}`); !ok || d != 30*time.Second {
		t.Fatalf("expected (30s, true), got (%v, %v)", d, ok)
	}
	if d, ok := ParseRetryAfterBody(`{"retry_after":"9999"}`); !ok || d != 3600*time.Second {
		t.Fatalf("expected cap at 3600s, got (%v, %v)", d, ok)
	}
	if d, ok := ParseRetryAfterBody(`{"code":14003}`); ok || d != 0 {
		t.Fatalf("expected (0, false), got (%v, %v)", d, ok)
	}
}

func TestModelCapPersistenceAcrossReload(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	acc := &Account{UID: "cap-u1", Realm: "cn", AccessToken: "t1", Enabled: true}
	if _, _, err := pool.Import([]*Account{acc}); err != nil {
		t.Fatal(err)
	}

	resetAt := time.Now().Unix() + 14*3600
	pool.NoteModelCapCooldown("cap-u1", "deepseek-v4.1-flash", resetAt, 6004, true, "将在明天重置")

	// Reload from disk to simulate restart.
	reloaded, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := reloaded.Pick("cn", "deepseek-v4.1-flash", "s1", nil); !errors.Is(err, ErrNoAccount) {
		t.Fatalf("expected capped model to stay paused after reload, got %v", err)
	}
	// Sibling model stays available on the same account.
	picked, release, err := reloaded.Pick("cn", "glm-5.3-flash", "s1", nil)
	if err != nil || picked.UID != "cap-u1" {
		t.Fatalf("expected sibling model to stay available, got acc=%v err=%v", picked, err)
	}
	release()

	// Re-importing the account must keep unexpired modelCaps.
	if _, _, err := reloaded.Import([]*Account{{UID: "cap-u1", Realm: "cn", AccessToken: "t2", Enabled: true}}); err != nil {
		t.Fatal(err)
	}
	views := reloaded.Views()
	if len(views) != 1 || views[0].Status != "cooling" {
		t.Fatalf("expected cooling status after re-import, got %+v", views)
	}
	if len(views[0].ModelCooldownDetails) != 1 {
		t.Fatalf("expected 1 ModelCooldownDetail, got %+v", views[0].ModelCooldownDetails)
	}
	det := views[0].ModelCooldownDetails[0]
	if det.Model != "deepseek-v4.1-flash" || det.Code != 6004 || !det.IsCap || det.ResetAt != resetAt {
		t.Fatalf("unexpected ModelCooldownDetail: %+v", det)
	}

	// NoteSuccess clears persisted cap.
	reloaded.NoteSuccess("cap-u1", "deepseek-v4.1-flash")
	reloaded2, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	picked2, rel2, err := reloaded2.Pick("cn", "deepseek-v4.1-flash", "s1", nil)
	if err != nil || picked2.UID != "cap-u1" {
		t.Fatalf("expected model available after NoteSuccess and reload, got acc=%v err=%v", picked2, err)
	}
	rel2()
}

func TestParseRateLimitResetPrefersAdjacentOffset(t *testing.T) {
	now := time.Date(2027, 1, 1, 13, 30, 0, 0, time.UTC).Unix()
	want := time.Date(2027, 1, 2, 3, 52, 0, 0, time.UTC).Unix() // 2027-01-02 11:52:00 UTC+8
	body := `{"requestTime":"2027-01-01 13:30:00 UTC+0","code":6004,"msg":"您的使用量已超出频率限制，将在 2027-01-02 11:52:00 UTC+8 重置"}`
	if got := parseRateLimitResetAt(body, now); got != want {
		t.Fatalf("expected UTC+8 adjacent offset epoch %d, got %d", want, got)
	}
}

func TestClearModelCooldown(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := pool.Import([]*Account{{UID: "clr-u1", Realm: "cn", AccessToken: "t1", Enabled: true}}); err != nil {
		t.Fatal(err)
	}
	resetAt := time.Now().Unix() + 3600
	pool.NoteModelCapCooldown("clr-u1", "m1", resetAt, 6004, true, "cap")
	pool.NoteModelCapCooldown("clr-u1", "m2", resetAt, 6004, true, "cap")

	cleared, err := pool.ClearModelCooldown("clr-u1", "m1")
	if err != nil || cleared != 1 {
		t.Fatalf("expected cleared=1 err=nil, got %d %v", cleared, err)
	}
	if _, rel, err := pool.Pick("cn", "m1", "s1", nil); err != nil {
		t.Fatalf("expected m1 available after clear, got %v", err)
	} else {
		rel()
	}
	if _, _, err := pool.Pick("cn", "m2", "s1", nil); !errors.Is(err, ErrNoAccount) {
		t.Fatalf("expected m2 still paused, got %v", err)
	}

	// Clearing m1 must persist across reload; clearing all removes m2 too.
	clearedAll, err := pool.ClearModelCooldown("clr-u1", "")
	if err != nil || clearedAll != 1 {
		t.Fatalf("expected clearedAll=1 err=nil, got %d %v", clearedAll, err)
	}
	reloaded, err := NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, rel, err := reloaded.Pick("cn", "m2", "s1", nil); err != nil {
		t.Fatalf("expected m2 available after reload, got %v", err)
	} else {
		rel()
	}
}
