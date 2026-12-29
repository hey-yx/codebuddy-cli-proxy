package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"codebuddy-cli-proxy/internal/config"
	"codebuddy-cli-proxy/internal/store"
	"codebuddy-cli-proxy/internal/updater"
)

func loginAdminForTest(t *testing.T, handler http.Handler) *http.Cookie {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewBufferString(`{"password":"admin"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", w.Code, w.Body.String())
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == sessionCookieName {
			return c
		}
	}
	t.Fatalf("missing session cookie")
	return nil
}

func TestUpdateEndpointsAuthAndSettings(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pool, err := store.NewPool(dir, cfg)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}

	var gh *httptest.Server
	gh = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/test/repo/releases" {
			_ = json.NewEncoder(w).Encode([]map[string]any{{
				"tag_name": "v0.2.0",
				"html_url": gh.URL + "/releases/tag/v0.2.0",
				"body":     "New release",
			}})
			return
		}
		http.NotFound(w, r)
	}))
	defer gh.Close()

	srv := New(cfg, pool, nil)
	upd := updater.NewManager(updater.Options{
		Config:     cfg,
		DataDir:    dir,
		Version:    "0.1.0",
		Commit:     "abc123",
		Repo:       "test/repo",
		APIBaseURL: gh.URL,
		WebBaseURL: gh.URL,
		ForceEnv: &updater.RuntimeEnv{
			DeployMode:        "docker",
			CanSelfUpdate:     false,
			SelfUpdateReason:  "docker_container",
			DockerUpgradeHint: updater.DefaultDockerUpgradeHint,
		},
	})
	srv.SetUpdater(upd)
	h := srv.Handler()

	// Unauthenticated requests must get 401
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/admin/update/status"},
		{http.MethodPost, "/api/admin/update/check"},
		{http.MethodPost, "/api/admin/update/install"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s expected 401, got %d", tc.method, tc.path, w.Code)
		}
	}

	cookie := loginAdminForTest(t, h)

	// /health exposes version, commit, deployMode
	{
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("/health status %d", w.Code)
		}
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["version"] != "0.1.0" || body["commit"] != "abc123" || body["deployMode"] != "docker" {
			t.Fatalf("unexpected /health payload: %+v", body)
		}
	}

	// Update settings: save updateAutoCheck & updateProxySlot
	slot, err := cfg.UpsertProxySlot(config.ProxySlot{Name: "Test Proxy", URL: "http://127.0.0.1:7890", Enabled: true})
	if err != nil {
		t.Fatalf("upsert proxy slot: %v", err)
	}
	{
		payload := `{"updateAutoCheck":true,"updateProxySlot":"` + slot.ID + `"}`
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/settings", bytes.NewBufferString(payload))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("patch settings failed: %d %s", w.Code, w.Body.String())
		}
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["updateAutoCheck"] != true || body["updateProxySlot"] != slot.ID {
			t.Fatalf("unexpected settings response: %+v", body)
		}
	}

	// Deleting the proxy slot clears updateProxySlot
	if err := cfg.DeleteProxySlot(slot.ID); err != nil {
		t.Fatalf("delete proxy slot: %v", err)
	}
	if got := cfg.Snapshot().UpdateProxySlot; got != "" {
		t.Fatalf("expected updateProxySlot cleared on proxy delete, got %q", got)
	}

	// Trigger check -> finds v0.2.0
	{
		req := httptest.NewRequest(http.MethodPost, "/api/admin/update/check", nil)
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("update check failed: %d %s", w.Code, w.Body.String())
		}
		var st updater.Status
		_ = json.Unmarshal(w.Body.Bytes(), &st)
		if !st.UpdateAvailable || st.LatestVersion != "0.2.0" {
			t.Fatalf("expected v0.2.0 available, got %+v", st)
		}
	}

	// Install in docker mode -> 400 self_update_unsupported
	{
		req := httptest.NewRequest(http.MethodPost, "/api/admin/update/install", nil)
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 in docker mode, got %d %s", w.Code, w.Body.String())
		}
	}

	// /api/admin/overview includes update fields
	{
		req := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("overview failed: %d", w.Code)
		}
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["updateAvailable"] != true || body["latestVersion"] != "0.2.0" || body["updateAutoCheck"] != true {
			t.Fatalf("unexpected overview update fields: %+v", body)
		}
	}

	// GitHub Token: save, verify not leaked, keep on unrelated patch, clear
	secretTok := "ghp_supersecretvalue999"
	{
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/settings", bytes.NewBufferString(`{"updateGithubToken":"`+secretTok+`"}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("save github token failed: %d %s", w.Code, w.Body.String())
		}
		if bytes.Contains(w.Body.Bytes(), []byte(secretTok)) {
			t.Fatalf("settings response leaked plaintext GitHub token")
		}
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["hasUpdateGithubToken"] != true || body["updateGithubTokenSource"] != "config" {
			t.Fatalf("unexpected token flags after save: %+v", body)
		}
	}
	{
		req := httptest.NewRequest(http.MethodGet, "/api/admin/update/status", nil)
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if bytes.Contains(w.Body.Bytes(), []byte(secretTok)) {
			t.Fatalf("update status response leaked plaintext GitHub token")
		}
		var st updater.Status
		_ = json.Unmarshal(w.Body.Bytes(), &st)
		if !st.HasGitHubToken || st.GitHubTokenSource != "config" {
			t.Fatalf("unexpected status token fields: %+v", st)
		}
	}
	{
		// Unrelated settings update must preserve token
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/settings", bytes.NewBufferString(`{"updateAutoCheck":false}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("unrelated patch failed: %d %s", w.Code, w.Body.String())
		}
		if cfg.Snapshot().UpdateGitHubToken != secretTok {
			t.Fatalf("unrelated patch unexpectedly cleared GitHub token")
		}
	}
	{
		// Explicit empty string clears token
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/settings", bytes.NewBufferString(`{"updateGithubToken":""}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("clear github token failed: %d %s", w.Code, w.Body.String())
		}
		if cfg.Snapshot().UpdateGitHubToken != "" {
			t.Fatalf("expected GitHub token cleared")
		}
	}
}
