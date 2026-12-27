package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"codebuddy-cli-proxy/internal/config"
	"codebuddy-cli-proxy/internal/store"
)

func TestDeviceTokenEndToEndWithMockUpstream(t *testing.T) {
	var mu sync.Mutex
	var gotChatToken string
	var gotRefreshToken string

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		switch r.URL.Path {
		case "/v2/chat/completions":
			gotChatToken = r.Header.Get("X-Device-Token")
			mu.Unlock()
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")
		case "/v2/plugin/auth/token/refresh":
			gotRefreshToken = r.Header.Get("X-Device-Token")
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
	if !setResp.DeviceTokenStatus.Loaded || setResp.DeviceTokenStatus.Length != len(rawToken) {
		t.Fatalf("unexpected deviceTokenStatus: %+v", setResp.DeviceTokenStatus)
	}

	// 2) Verify /api/admin/accounts masks X-Device-Token and marks turingMode=file_token.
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

	// 4) Chat request sends rotated X-Device-Token to mock upstream.
	chatBody := `{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`
	req = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(chatBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("chat code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 5) Refresh request sends rotated X-Device-Token to mock upstream.
	req = httptest.NewRequest(http.MethodPost, "/api/admin/accounts/u-cn-linux/refresh", nil)
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh code=%d body=%s", rec.Code, rec.Body.String())
	}

	mu.Lock()
	defer mu.Unlock()
	if gotChatToken != rotatedToken {
		t.Fatalf("chat X-Device-Token=%q, want %q", gotChatToken, rotatedToken)
	}
	if gotRefreshToken != rotatedToken {
		t.Fatalf("refresh X-Device-Token=%q, want %q", gotRefreshToken, rotatedToken)
	}
}
