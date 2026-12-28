package store

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"codebuddy-cli-proxy/internal/config"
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

	// Views sorted by Priority DESC, UID ASC.
	views := p.Views()
	wantOrder := []string{"b-high1", "c-high2", "a-low", "d-neg"}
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
