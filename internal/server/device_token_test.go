package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"codebuddy-cli-proxy/internal/config"
	"codebuddy-cli-proxy/internal/store"
)

func TestDeviceTokenEndToEndWithMockUpstream(t *testing.T) {
	var mu sync.Mutex
	var gotChatToken, gotChatPlat, gotChatStainlessOS string
	var gotRefreshToken, gotRefreshPlat string

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		switch r.URL.Path {
		case "/v2/chat/completions":
			gotChatToken = r.Header.Get("X-Device-Token")
			gotChatPlat = r.Header.Get("X-Client-Platform")
			gotChatStainlessOS = r.Header.Get("x-stainless-os")
			mu.Unlock()
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")
		case "/v2/plugin/auth/token/refresh":
			gotRefreshToken = r.Header.Get("X-Device-Token")
			gotRefreshPlat = r.Header.Get("X-Client-Platform")
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"data":{"accessToken":"new-at","refreshToken":"new-rt","expiresIn":3600}}`)
		default:
			mu.Unlock()
			http.NotFound(w, r)
		}
	}))
	defer mockUpstream.Close()

	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	up := mockUpstream.URL
	if _, err := cfg.UpdateSettings(config.SettingsPatch{CNChatUpstream: &up}); err != nil {
		t.Fatalf("set mock upstream: %v", err)
	}
	pool, err := store.NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}
	if _, _, err := pool.Import([]*store.Account{{
		UID:            "u-cn-linux",
		Nickname:       "test-cn",
		Realm:          "cn",
		Domain:         "copilot.tencent.com",
		AccessToken:    "at-1234567890",
		RefreshToken:   "rt-1234567890",
		ExpiresAt:      time.Now().Add(time.Hour).Unix(),
		ClientPlatform: "linux",
		OS:             "linux",
		Arch:           "x64",
		Enabled:        true,
	}}); err != nil {
		t.Fatalf("import account: %v", err)
	}

	rawToken := "v3:super-secret-device-token-9876"
	tokFile := filepath.Join(dir, "device-token.txt")
	if err := os.WriteFile(tokFile, []byte(rawToken+"\n"), 0600); err != nil {
		t.Fatalf("write token file: %v", err)
	}

	srv := New(cfg, pool, nil)
	h := srv.Handler()
	session := srv.createSession()
	cookie := &http.Cookie{Name: sessionCookieName, Value: session}
	apiKey := cfg.Snapshot().APIKeys[0].Key

	// 1) Save deviceTokenFile via admin settings API (verify raw token is never returned).
	patchBody, _ := json.Marshal(map[string]any{
		"deviceTokenFile": tokFile,
		"deviceTokenIntl": false,
	})
	req := httptest.NewRequest(http.MethodPatch, "/api/admin/settings", bytes.NewReader(patchBody))
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH settings code=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), rawToken) {
		t.Fatalf("settings response leaked raw token!")
	}
	var setResp struct {
		DeviceTokenStatus store.DeviceTokenStatus `json:"deviceTokenStatus"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &setResp); err != nil {
		t.Fatalf("decode settings resp: %v", err)
	}
	if !setResp.DeviceTokenStatus.Loaded || !setResp.DeviceTokenStatus.Ready || setResp.DeviceTokenStatus.Length != len(rawToken) {
		t.Fatalf("unexpected deviceTokenStatus: %+v", setResp.DeviceTokenStatus)
	}

	// 2) Verify /api/admin/accounts masks X-Device-Token, marks file_token, and aligns linux -> windows.
	req = httptest.NewRequest(http.MethodGet, "/api/admin/accounts", nil)
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET accounts code=%d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), rawToken) {
		t.Fatalf("accounts response leaked raw token!")
	}
	var acctResp struct {
		Accounts []store.AccountView `json:"accounts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &acctResp); err != nil {
		t.Fatalf("decode accounts: %v", err)
	}
	if len(acctResp.Accounts) != 1 || acctResp.Accounts[0].TuringMode != "file_token" {
		t.Fatalf("expected file_token mode, got %+v", acctResp.Accounts)
	}
	if got := acctResp.Accounts[0].PreviewHeaders["X-Device-Token"]; !strings.Contains(got, "…") {
		t.Fatalf("expected masked preview header, got %q", got)
	}
	if got := acctResp.Accounts[0].PreviewHeaders["X-Client-Platform"]; got != "windows" {
		t.Fatalf("expected aligned preview platform windows, got %q", got)
	}

	// 3) Rotate file and invoke reload endpoint immediately.
	rotatedToken := "v3:rotated-secret-device-token-4321"
	if err := os.WriteFile(tokFile, []byte(rotatedToken+"\n"), 0600); err != nil {
		t.Fatalf("rotate token file: %v", err)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/admin/settings/device-token/reload", nil)
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), rotatedToken) {
		t.Fatalf("reload failed or leaked token: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 4) Chat request sends rotated X-Device-Token and aligns platform linux -> windows.
	chatBody := `{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`
	req = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(chatBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("chat code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 5) Refresh request sends rotated X-Device-Token and aligns platform linux -> windows.
	req = httptest.NewRequest(http.MethodPost, "/api/admin/accounts/u-cn-linux/refresh", nil)
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh code=%d body=%s", rec.Code, rec.Body.String())
	}

	mu.Lock()
	if gotChatToken != rotatedToken || gotChatPlat != "windows" || gotChatStainlessOS != "Windows" {
		mu.Unlock()
		t.Fatalf("chat headers mismatch: tok=%q plat=%q os=%q", gotChatToken, gotChatPlat, gotChatStainlessOS)
	}
	if gotRefreshToken != rotatedToken || gotRefreshPlat != "windows" {
		mu.Unlock()
		t.Fatalf("refresh headers mismatch: tok=%q plat=%q", gotRefreshToken, gotRefreshPlat)
	}
	mu.Unlock()

	// 6) HTTP Push API with API Key (both /api/admin/device-token and /settings/device-token alias).
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/admin/device-token", nil)
	unauthRec := httptest.NewRecorder()
	h.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d", unauthRec.Code)
	}

	acctPushTok := "v3:pushed-macos-account-token-5555"
	pushBody, _ := json.Marshal(map[string]any{
		"token":       acctPushTok,
		"ttl_seconds": 600,
		"platform":    "macos",
	})
	req = httptest.NewRequest(http.MethodPut, "/settings/device-token/accounts/u-cn-linux", bytes.NewReader(pushBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), acctPushTok) {
		t.Fatalf("PUT per-account failed or leaked token: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Next chat must prefer pushed_account and align platform linux -> macos.
	req = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(chatBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("chat after push code=%d body=%s", rec.Code, rec.Body.String())
	}
	mu.Lock()
	if gotChatToken != acctPushTok || gotChatPlat != "macos" || gotChatStainlessOS != "MacOS" {
		mu.Unlock()
		t.Fatalf("chat after macos push mismatch: tok=%q plat=%q os=%q", gotChatToken, gotChatPlat, gotChatStainlessOS)
	}
	mu.Unlock()

	// Delete all pushes.
	req = httptest.NewRequest(http.MethodDelete, "/api/admin/device-token?all=1", nil)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE all failed: code=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestDeviceTokenFailClosedWhenMissingOrExpired(t *testing.T) {
	var upstreamHits atomic.Int32
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamHits.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer mockUpstream.Close()

	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	up := mockUpstream.URL
	if _, err := cfg.UpdateSettings(config.SettingsPatch{CNChatUpstream: &up}); err != nil {
		t.Fatalf("set mock upstream: %v", err)
	}
	pool, err := store.NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}
	if _, _, err := pool.Import([]*store.Account{
		{
			UID:            "u-no-token",
			Nickname:       "no-tok",
			Realm:          "cn",
			Domain:         "copilot.tencent.com",
			AccessToken:    "at-no-tok",
			RefreshToken:   "rt-no-tok",
			ExpiresAt:      time.Now().Add(time.Hour).Unix(),
			ClientPlatform: "linux",
			OS:             "linux",
			Arch:           "x64",
			Enabled:        true,
		},
	}); err != nil {
		t.Fatalf("import account: %v", err)
	}

	srv := New(cfg, pool, nil)
	h := srv.Handler()
	session := srv.createSession()
	cookie := &http.Cookie{Name: sessionCookieName, Value: session}
	apiKey := cfg.Snapshot().APIKeys[0].Key

	// 1) Chat without any Turing token must return 503 and send ZERO upstream requests.
	chatBody := `{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(chatBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 without device token, got %d body=%s", rec.Code, rec.Body.String())
	}
	if upstreamHits.Load() != 0 {
		t.Fatalf("expected 0 upstream hits without device token, got %d", upstreamHits.Load())
	}

	// 2) Refresh without any Turing token must also fail-closed with 0 upstream hits.
	req = httptest.NewRequest(http.MethodPost, "/api/admin/accounts/u-no-token/refresh", nil)
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("expected refresh blocked without device token, got 200 body=%s", rec.Body.String())
	}
	if upstreamHits.Load() != 0 {
		t.Fatalf("expected 0 upstream hits on refresh, got %d", upstreamHits.Load())
	}

	// 3) Account stays enabled and displays blocked_no_token in admin API.
	req = httptest.NewRequest(http.MethodGet, "/api/admin/accounts", nil)
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var acctResp struct {
		Accounts []store.AccountView `json:"accounts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &acctResp); err != nil {
		t.Fatalf("decode accounts: %v", err)
	}
	if len(acctResp.Accounts) != 1 || !acctResp.Accounts[0].Enabled || acctResp.Accounts[0].TuringMode != "blocked_no_token" {
		t.Fatalf("expected enabled blocked_no_token account, got %+v", acctResp.Accounts)
	}

	// 4) Adding a second account with a valid token lets chat fail over cleanly (1 upstream hit total).
	if _, _, err := pool.Import([]*store.Account{{
		UID:            "u-with-token",
		Nickname:       "has-tok",
		Realm:          "cn",
		Domain:         "copilot.tencent.com",
		AccessToken:    "at-has-tok",
		RefreshToken:   "rt-has-tok",
		ExpiresAt:      time.Now().Add(time.Hour).Unix(),
		ClientPlatform: "linux",
		OS:             "linux",
		Arch:           "x64",
		Enabled:        true,
	}}); err != nil {
		t.Fatalf("import second account: %v", err)
	}
	if _, err := pool.PushDeviceToken("u-with-token", "v3:valid-failover-token", 240, "windows"); err != nil {
		t.Fatalf("push token for u-with-token: %v", err)
	}
	req = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(chatBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || upstreamHits.Load() != 1 {
		t.Fatalf("expected failover 200 with exactly 1 upstream hit, got code=%d hits=%d body=%s", rec.Code, upstreamHits.Load(), rec.Body.String())
	}
}

func TestBatchImportFeedersAndAutoBindAccountChannel(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pool, err := store.NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}
	srv := New(cfg, pool, nil)
	h := srv.Handler()
	cookie := &http.Cookie{Name: sessionCookieName, Value: srv.createSession()}

	doReq := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. Batch import {"deviceTokenFeeders": [...]}
	rec := doReq(http.MethodPost, "/api/admin/device-token/feeders/import", `{
		"deviceTokenFeeders": [
			{"name": "hz1", "url": "https://hz.example/token/hz1", "apiKey": "secret-hz-1", "enabled": true, "uids": ["u-existing"]},
			{"name": "sh1", "url": "https://sh.example/token/sh1", "apiKey": "secret-sh-1", "enabled": true}
		]
	}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("batch import failed: code=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "secret-hz-1") || strings.Contains(rec.Body.String(), "secret-sh-1") {
		t.Fatalf("response must redact apiKey: %s", rec.Body.String())
	}
	var res1 struct {
		OK            bool                         `json:"ok"`
		Added         int                          `json:"added"`
		Updated       int                          `json:"updated"`
		Total         int                          `json:"total"`
		DefaultFeeder string                       `json:"defaultFeeder"`
		Feeders       []config.DeviceTokenFeederView `json:"deviceTokenFeeders"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res1); err != nil {
		t.Fatalf("decode res1: %v", err)
	}
	if !res1.OK || res1.Added != 2 || res1.Updated != 0 || res1.Total != 2 || res1.DefaultFeeder != "hz1" {
		t.Fatalf("unexpected res1: %+v", res1)
	}

	// 2. Re-import merge preserves existing uids and apiKey when omitted, and accepts {"channels": [{"api_key": ...}]}
	rec2 := doReq(http.MethodPost, "/api/admin/device-token/feeders/import", `{
		"channels": [
			{"name": "hz1", "url": "https://hz-new.example/token/hz1", "enabled": true},
			{"name": "bj1", "url": "https://bj.example/token/bj1", "api_key": "secret-bj-1", "enabled": true}
		]
	}`)
	if rec2.Code != http.StatusOK {
		t.Fatalf("re-import channels failed: code=%d body=%s", rec2.Code, rec2.Body.String())
	}
	if strings.Contains(rec2.Body.String(), "secret-bj-1") {
		t.Fatalf("response must redact api_key: %s", rec2.Body.String())
	}
	snap := cfg.Snapshot()
	if len(snap.DeviceTokenFeeders) != 3 {
		t.Fatalf("expected 3 feeders after merge, got %d", len(snap.DeviceTokenFeeders))
	}
	for _, f := range snap.DeviceTokenFeeders {
		if f.Name == "hz1" {
			if f.URL != "https://hz-new.example/token/hz1" {
				t.Fatalf("expected hz1 URL updated, got %s", f.URL)
			}
			if f.APIKey != "secret-hz-1" {
				t.Fatalf("expected hz1 apiKey preserved, got %q", f.APIKey)
			}
			if len(f.UIDs) != 1 || f.UIDs[0] != "u-existing" {
				t.Fatalf("expected hz1 uids preserved, got %v", f.UIDs)
			}
		}
		if f.Name == "bj1" && f.APIKey != "secret-bj-1" {
			t.Fatalf("expected bj1 api_key imported, got %q", f.APIKey)
		}
	}

	// 3. Error validation: empty & duplicate names
	if r := doReq(http.MethodPost, "/api/admin/device-token/feeders/import", `{"deviceTokenFeeders": []}`); r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on empty list, got %d", r.Code)
	}
	if r := doReq(http.MethodPost, "/api/admin/device-token/feeders/import", `[{"name":"dup","url":"https://a.example/token"},{"name":"dup","url":"https://b.example/token"}]`); r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on duplicate name, got %d", r.Code)
	}

	// 4. Import accounts with riskMeta.turingChannel auto-binds to matching feeder without overwriting existing binding
	recAcc := doReq(http.MethodPost, "/api/admin/accounts/import", `[
		{"uid": "u-new-sh", "realm": "cn", "accessToken": "ck_test_1.abc", "riskMeta": {"turingChannel": "sh1"}},
		{"uid": "u-existing", "realm": "cn", "accessToken": "ck_test_2.abc", "riskMeta": {"turingChannel": "sh1"}}
	]`)
	if recAcc.Code != http.StatusOK {
		t.Fatalf("import accounts failed: code=%d body=%s", recAcc.Code, recAcc.Body.String())
	}
	var accRes struct {
		OK               bool `json:"ok"`
		AutoBoundFeeders int  `json:"autoBoundFeeders"`
	}
	if err := json.Unmarshal(recAcc.Body.Bytes(), &accRes); err != nil {
		t.Fatalf("decode accRes: %v", err)
	}
	if !accRes.OK || accRes.AutoBoundFeeders != 1 {
		t.Fatalf("expected autoBoundFeeders=1, got %+v", accRes)
	}
	snap = cfg.Snapshot()
	for _, f := range snap.DeviceTokenFeeders {
		if f.Name == "hz1" && (len(f.UIDs) != 1 || f.UIDs[0] != "u-existing") {
			t.Fatalf("existing manual binding on hz1 must not be overwritten: %v", f.UIDs)
		}
		if f.Name == "sh1" && (len(f.UIDs) != 1 || f.UIDs[0] != "u-new-sh") {
			t.Fatalf("expected u-new-sh auto-bound to sh1, got %v", f.UIDs)
		}
	}

	// 5. Importing two accounts from the SAME turingChannel with distinct exclusive turingFeeder URLs
	// binds each account strictly to its own turingFeeder name without overwriting each other.
	recExcl := doReq(http.MethodPost, "/api/admin/accounts/import", `[
		{"uid": "u-excl-1", "realm": "cn", "accessToken": "ck_e1.abc", "turingChannel": "sh1", "turingFeeder": {"name": "sh1-u-excl-1", "url": "https://hub.example/api/dt/tok_excl_1_abcdef", "enabled": true}},
		{"uid": "u-excl-2", "realm": "cn", "accessToken": "ck_e2.abc", "turingChannel": "sh1", "turingFeeder": {"name": "sh1-u-excl-2", "url": "https://hub.example/api/dt/tok_excl_2_abcdef", "enabled": true}}
	]`)
	if recExcl.Code != http.StatusOK {
		t.Fatalf("import exclusive accounts failed: code=%d body=%s", recExcl.Code, recExcl.Body.String())
	}
	snap = cfg.Snapshot()
	boundByName := map[string][]string{}
	for _, f := range snap.DeviceTokenFeeders {
		boundByName[f.Name] = f.UIDs
	}
	if got := boundByName["sh1-u-excl-1"]; len(got) != 1 || got[0] != "u-excl-1" {
		t.Fatalf("expected u-excl-1 bound to sh1-u-excl-1, got %v", got)
	}
	if got := boundByName["sh1-u-excl-2"]; len(got) != 1 || got[0] != "u-excl-2" {
		t.Fatalf("expected u-excl-2 bound to sh1-u-excl-2, got %v", got)
	}

	// 6. Importing an account with top-level deviceTokenUrl (no turingFeeder/turingChannel)
	// auto-creates a dt-<uid8> feeder and binds the account to it.
	recDTURL := doReq(http.MethodPost, "/api/admin/accounts/import", `[
		{"uid": "ab429c2b-75cd-41c1-b9e2-b24009278cb8", "realm": "cn", "accessToken": "ck_dturl.abc", "deviceTokenUrl": "https://hub.example/api/dt/tok_direct_123456"}
	]`)
	if recDTURL.Code != http.StatusOK {
		t.Fatalf("import deviceTokenUrl account failed: code=%d body=%s", recDTURL.Code, recDTURL.Body.String())
	}
	var dtRes struct {
		OK                 bool `json:"ok"`
		AutoCreatedFeeders int  `json:"autoCreatedFeeders"`
		AutoBoundFeeders   int  `json:"autoBoundFeeders"`
	}
	if err := json.Unmarshal(recDTURL.Body.Bytes(), &dtRes); err != nil {
		t.Fatalf("decode dtRes: %v", err)
	}
	if !dtRes.OK || dtRes.AutoCreatedFeeders != 1 || dtRes.AutoBoundFeeders != 1 {
		t.Fatalf("expected autoCreatedFeeders=1 autoBoundFeeders=1, got %+v", dtRes)
	}
	snap = cfg.Snapshot()
	var foundDT *config.DeviceTokenFeeder
	for i := range snap.DeviceTokenFeeders {
		if snap.DeviceTokenFeeders[i].Name == "dt-ab429c2b" {
			foundDT = &snap.DeviceTokenFeeders[i]
			break
		}
	}
	if foundDT == nil {
		t.Fatalf("expected auto-created feeder dt-ab429c2b, got %+v", snap.DeviceTokenFeeders)
	}
	if foundDT.URL != "https://hub.example/api/dt/tok_direct_123456" {
		t.Fatalf("unexpected feeder URL: %q", foundDT.URL)
	}
	if len(foundDT.UIDs) != 1 || foundDT.UIDs[0] != "ab429c2b-75cd-41c1-b9e2-b24009278cb8" {
		t.Fatalf("expected account bound to dt-ab429c2b, got %v", foundDT.UIDs)
	}

	// 7. Importing a JWT account without top-level nickname falls back to JWT nickname claim.
	jwtPayload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"u-jwt-nick","nickname":"测试昵称","iss":"https://www.codebuddy.cn/auth/realms/copilot"}`))
	recNick := doReq(http.MethodPost, "/api/admin/accounts/import", `[
		{"accessToken": "eyJhbGciOiJSUzI1NiJ9.`+jwtPayload+`.sig"}
	]`)
	if recNick.Code != http.StatusOK {
		t.Fatalf("import JWT nickname account failed: code=%d body=%s", recNick.Code, recNick.Body.String())
	}
	var nickFound string
	for _, v := range pool.Views() {
		if v.UID == "u-jwt-nick" {
			nickFound = v.Nickname
			break
		}
	}
	if nickFound != "测试昵称" {
		t.Fatalf("expected JWT nickname fallback '测试昵称', got %q", nickFound)
	}
}
