package store

import (
	"context"
	"errors"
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
