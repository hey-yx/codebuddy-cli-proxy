package updater

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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

func buildTarGz(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	hdr := &tar.Header{
		Name: name,
		Mode: 0755,
		Size: int64(len(content)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatalf("write tar header: %v", err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatalf("write tar body: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	return buf.Bytes()
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func waitForTerminal(t *testing.T, m *Manager, timeout time.Duration) Status {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		st := m.Status()
		if st.State == StateRestarting || st.State == StateFailed || st.State == StateIdle {
			return st
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for updater terminal state, last=%+v", m.Status())
	return Status{}
}

func TestSemVerAndIsNewer(t *testing.T) {
	cases := []struct {
		cand string
		cur  string
		want bool
	}{
		{"v0.2.0", "0.1.0", true},
		{"0.1.1", "v0.1.0", true},
		{"1.0.0", "0.99.99", true},
		{"v0.1.0", "0.1.0", false},
		{"v0.0.9", "0.1.0", false},
		{"v0.2.0-rc.1", "0.1.0", false}, // never recommend remote prerelease
		{"v0.2.0", "0.2.0-rc.1", true},  // upgrade local RC to stable
		{"v0.1.0", "dev", true},
		{"nightly", "0.1.0", false},
	}
	for _, tc := range cases {
		if got := IsNewer(tc.cand, tc.cur); got != tc.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", tc.cand, tc.cur, got, tc.want)
		}
	}
}

func TestCheckAPIAndStatePersistence(t *testing.T) {
	dataDir := t.TempDir()
	cfg, _, err := config.Load(dataDir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	var apiSrv *httptest.Server
	apiSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/test/repo/releases" {
			http.NotFound(w, r)
			return
		}
		items := []releaseItem{
			{TagName: "v0.3.0-beta.1", Prerelease: true, HTMLURL: apiSrv.URL + "/releases/tag/v0.3.0-beta.1"},
			{TagName: "v0.2.5", Draft: true, HTMLURL: apiSrv.URL + "/releases/tag/v0.2.5"},
			{TagName: "v0.1.5", HTMLURL: apiSrv.URL + "/releases/tag/v0.1.5"},
			{
				TagName:     "v0.2.0",
				HTMLURL:     apiSrv.URL + "/releases/tag/v0.2.0",
				Body:        "Added updater feature.",
				PublishedAt: "2026-12-29T08:00:00Z",
				Assets: []releaseAsset{
					{Name: "codebuddy-cli-proxy_0.2.0_linux_amd64.tar.gz", BrowserDownloadURL: apiSrv.URL + "/dl/pkg.tar.gz", Size: 1234},
					{Name: "SHA256SUMS.txt", BrowserDownloadURL: apiSrv.URL + "/dl/SHA256SUMS.txt", Size: 100},
				},
			},
		}
		_ = json.NewEncoder(w).Encode(items)
	}))
	defer apiSrv.Close()

	m := NewManager(Options{
		Config:     cfg,
		DataDir:    dataDir,
		Version:    "0.1.0",
		Repo:       "test/repo",
		APIBaseURL: apiSrv.URL,
		WebBaseURL: apiSrv.URL,
		GOOS:       "linux",
		GOARCH:     "amd64",
		ForceEnv:   &RuntimeEnv{DeployMode: "binary", CanSelfUpdate: true},
	})
	st := m.Check(context.Background(), true)
	if !st.UpdateAvailable || st.LatestVersion != "0.2.0" {
		t.Fatalf("expected v0.2.0 update available, got %+v", st)
	}
	if st.AssetName != "codebuddy-cli-proxy_0.2.0_linux_amd64.tar.gz" {
		t.Fatalf("unexpected asset name: %q", st.AssetName)
	}
	if st.ReleaseNotes != "Added updater feature." {
		t.Fatalf("unexpected release notes: %q", st.ReleaseNotes)
	}

	// Reload from persisted update-state.json
	m2 := NewManager(Options{
		Config:     cfg,
		DataDir:    dataDir,
		Version:    "0.1.0",
		Repo:       "test/repo",
		APIBaseURL: apiSrv.URL,
		WebBaseURL: apiSrv.URL,
		ForceEnv:   &RuntimeEnv{DeployMode: "binary", CanSelfUpdate: true},
	})
	st2 := m2.Status()
	if !st2.UpdateAvailable || st2.LatestVersion != "0.2.0" {
		t.Fatalf("expected persisted latest version v0.2.0, got %+v", st2)
	}
}

func TestCheckFallbackToWebRedirect(t *testing.T) {
	dataDir := t.TempDir()
	cfg, _, err := config.Load(dataDir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/repo/releases":
			w.WriteHeader(http.StatusForbidden)
		case "/test/repo/releases/latest":
			http.Redirect(w, r, srv.URL+"/test/repo/releases/tag/v0.2.1", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	m := NewManager(Options{
		Config:     cfg,
		DataDir:    dataDir,
		Version:    "0.1.0",
		Repo:       "test/repo",
		APIBaseURL: srv.URL,
		WebBaseURL: srv.URL,
		GOOS:       "linux",
		GOARCH:     "amd64",
		ForceEnv:   &RuntimeEnv{DeployMode: "binary", CanSelfUpdate: true},
	})
	st := m.Check(context.Background(), true)
	if st.LastError != "" || !st.UpdateAvailable || st.LatestVersion != "0.2.1" {
		t.Fatalf("expected fallback to detect v0.2.1, got %+v", st)
	}
}

func TestInstallSuccessVerifyExtractReplaceAndRestart(t *testing.T) {
	tmpDir := t.TempDir()
	dataDir := filepath.Join(tmpDir, "data")
	exePath := filepath.Join(tmpDir, "codebuddy-cli-proxy")
	if err := os.WriteFile(exePath, []byte("#!/bin/sh\necho 'codebuddy-cli-proxy v0.1.0'\n"), 0755); err != nil {
		t.Fatalf("write old binary: %v", err)
	}
	cfg, _, err := config.Load(dataDir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	newBin := []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo 'codebuddy-cli-proxy v0.2.0 (new)'; exit 0; fi\n")
	assetName := "codebuddy-cli-proxy_0.2.0_linux_amd64.tar.gz"
	archive := buildTarGz(t, "codebuddy-cli-proxy", newBin)
	sums := fmt.Sprintf("%s  %s\n", sha256Hex(archive), assetName)

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/repo/releases":
			_ = json.NewEncoder(w).Encode([]releaseItem{{
				TagName: "v0.2.0",
				HTMLURL: srv.URL + "/test/repo/releases/tag/v0.2.0",
				Assets: []releaseAsset{
					{Name: assetName, BrowserDownloadURL: srv.URL + "/dl/" + assetName, Size: int64(len(archive))},
					{Name: "SHA256SUMS.txt", BrowserDownloadURL: srv.URL + "/dl/SHA256SUMS.txt", Size: int64(len(sums))},
				},
			}})
		case "/dl/" + assetName:
			_, _ = w.Write(archive)
		case "/dl/SHA256SUMS.txt":
			_, _ = w.Write([]byte(sums))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	var restarted atomic.Bool
	m := NewManager(Options{
		Config:      cfg,
		DataDir:     dataDir,
		Version:     "0.1.0",
		Repo:        "test/repo",
		APIBaseURL:  srv.URL,
		WebBaseURL:  srv.URL,
		GOOS:        "linux",
		GOARCH:      "amd64",
		ExePath:     exePath,
		ForceEnv:    &RuntimeEnv{DeployMode: "binary", ExePath: exePath, CanSelfUpdate: true},
		RestartWait: 10 * time.Millisecond,
		RestartFunc: func(p string) error {
			if p != exePath {
				return fmt.Errorf("unexpected restart path %q", p)
			}
			restarted.Store(true)
			return nil
		},
	})

	if _, err := m.StartInstall(context.Background()); err != nil {
		t.Fatalf("StartInstall: %v", err)
	}
	st := waitForTerminal(t, m, 5*time.Second)
	if st.State != StateRestarting {
		t.Fatalf("expected restarting state, got %+v", st)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !restarted.Load() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !restarted.Load() {
		t.Fatalf("expected RestartFunc to be called")
	}
	got, err := os.ReadFile(exePath)
	if err != nil {
		t.Fatalf("read replaced exe: %v", err)
	}
	if !bytes.Equal(got, newBin) {
		t.Fatalf("replaced binary content mismatch")
	}
	if _, err := os.Stat(exePath + ".bak"); err != nil {
		t.Fatalf("expected backup file to exist before restart cleanup: %v", err)
	}
	CleanupBackup(exePath)
	if _, err := os.Stat(exePath + ".bak"); !os.IsNotExist(err) {
		t.Fatalf("expected backup file to be cleaned up")
	}
}

func TestInstallRejectsChecksumMismatchAndBadSmoke(t *testing.T) {
	t.Run("checksum mismatch", func(t *testing.T) {
		tmpDir := t.TempDir()
		exePath := filepath.Join(tmpDir, "codebuddy-cli-proxy")
		orig := []byte("original-binary")
		if err := os.WriteFile(exePath, orig, 0755); err != nil {
			t.Fatal(err)
		}
		assetName := "codebuddy-cli-proxy_0.2.0_linux_amd64.tar.gz"
		archive := buildTarGz(t, "codebuddy-cli-proxy", []byte("#!/bin/sh\necho 'codebuddy-cli-proxy v0.2.0'\n"))
		badSum := strings.Repeat("0", 64)

		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/repos/test/repo/releases":
				_ = json.NewEncoder(w).Encode([]releaseItem{{
					TagName: "v0.2.0",
					Assets: []releaseAsset{
						{Name: assetName, BrowserDownloadURL: srv.URL + "/dl/" + assetName, Size: int64(len(archive))},
						{Name: "SHA256SUMS.txt", BrowserDownloadURL: srv.URL + "/dl/SHA256SUMS.txt"},
					},
				}})
			case "/dl/" + assetName:
				_, _ = w.Write(archive)
			case "/dl/SHA256SUMS.txt":
				_, _ = fmt.Fprintf(w, "%s  %s\n", badSum, assetName)
			}
		}))
		defer srv.Close()

		m := NewManager(Options{
			DataDir:     t.TempDir(),
			Version:     "0.1.0",
			Repo:        "test/repo",
			APIBaseURL:  srv.URL,
			WebBaseURL:  srv.URL,
			GOOS:        "linux",
			GOARCH:      "amd64",
			ExePath:     exePath,
			ForceEnv:    &RuntimeEnv{DeployMode: "binary", ExePath: exePath, CanSelfUpdate: true},
			RestartWait: 10 * time.Millisecond,
		})
		if _, err := m.StartInstall(context.Background()); err != nil {
			t.Fatalf("StartInstall: %v", err)
		}
		st := waitForTerminal(t, m, 5*time.Second)
		if st.State != StateFailed || !strings.Contains(st.LastError, "SHA-256") {
			t.Fatalf("expected SHA-256 failure, got %+v", st)
		}
		got, _ := os.ReadFile(exePath)
		if !bytes.Equal(got, orig) {
			t.Fatalf("original binary must remain intact after checksum failure")
		}
	})

	t.Run("smoke test fails", func(t *testing.T) {
		tmpDir := t.TempDir()
		exePath := filepath.Join(tmpDir, "codebuddy-cli-proxy")
		orig := []byte("original-binary")
		if err := os.WriteFile(exePath, orig, 0755); err != nil {
			t.Fatal(err)
		}
		assetName := "codebuddy-cli-proxy_0.2.0_linux_amd64.tar.gz"
		archive := buildTarGz(t, "codebuddy-cli-proxy", []byte("#!/bin/sh\necho 'wrong binary'\nexit 1\n"))

		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/repos/test/repo/releases":
				_ = json.NewEncoder(w).Encode([]releaseItem{{
					TagName: "v0.2.0",
					Assets: []releaseAsset{
						{Name: assetName, BrowserDownloadURL: srv.URL + "/dl/" + assetName, Size: int64(len(archive))},
						{Name: "SHA256SUMS.txt", BrowserDownloadURL: srv.URL + "/dl/SHA256SUMS.txt"},
					},
				}})
			case "/dl/" + assetName:
				_, _ = w.Write(archive)
			case "/dl/SHA256SUMS.txt":
				_, _ = fmt.Fprintf(w, "%s  %s\n", sha256Hex(archive), assetName)
			}
		}))
		defer srv.Close()

		m := NewManager(Options{
			DataDir:     t.TempDir(),
			Version:     "0.1.0",
			Repo:        "test/repo",
			APIBaseURL:  srv.URL,
			WebBaseURL:  srv.URL,
			GOOS:        "linux",
			GOARCH:      "amd64",
			ExePath:     exePath,
			ForceEnv:    &RuntimeEnv{DeployMode: "binary", ExePath: exePath, CanSelfUpdate: true},
			RestartWait: 10 * time.Millisecond,
		})
		if _, err := m.StartInstall(context.Background()); err != nil {
			t.Fatalf("StartInstall: %v", err)
		}
		st := waitForTerminal(t, m, 5*time.Second)
		if st.State != StateFailed || !strings.Contains(st.LastError, "预检失败") {
			t.Fatalf("expected smoke test failure, got %+v", st)
		}
		got, _ := os.ReadFile(exePath)
		if !bytes.Equal(got, orig) {
			t.Fatalf("original binary must remain intact after smoke failure")
		}
	})
}

func TestInstallBlockedInDocker(t *testing.T) {
	m := NewManager(Options{
		Version: "0.1.0",
		ForceEnv: &RuntimeEnv{
			DeployMode:        "docker",
			CanSelfUpdate:     false,
			SelfUpdateReason:  "docker_container",
			DockerUpgradeHint: DefaultDockerUpgradeHint,
		},
	})
	_, err := m.StartInstall(context.Background())
	if !errors.Is(err, ErrCannotSelf) {
		t.Fatalf("expected ErrCannotSelf, got %v", err)
	}
}

func TestGitHubTokenHeaderAndErrors(t *testing.T) {
	t.Run("configured token sent and reported redacted", func(t *testing.T) {
		dataDir := t.TempDir()
		cfg, _, err := config.Load(dataDir)
		if err != nil {
			t.Fatal(err)
		}
		tok := "ghp_testsecret1234567890"
		if _, err := cfg.UpdateSettings(config.SettingsPatch{UpdateGitHubToken: &tok}); err != nil {
			t.Fatal(err)
		}

		var gotAuth string
		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/repos/test/repo/releases" {
				gotAuth = r.Header.Get("Authorization")
				_ = json.NewEncoder(w).Encode([]releaseItem{{TagName: "v0.2.0", HTMLURL: srv.URL + "/releases/tag/v0.2.0"}})
				return
			}
			http.NotFound(w, r)
		}))
		defer srv.Close()

		m := NewManager(Options{
			Config:     cfg,
			DataDir:    dataDir,
			Version:    "0.1.0",
			Repo:       "test/repo",
			APIBaseURL: srv.URL,
			WebBaseURL: srv.URL,
			ForceEnv:   &RuntimeEnv{DeployMode: "binary", CanSelfUpdate: true},
		})
		st := m.Check(context.Background(), true)
		if gotAuth != "Bearer "+tok {
			t.Fatalf("expected Authorization Bearer token, got %q", gotAuth)
		}
		if !st.HasGitHubToken || st.GitHubTokenSource != "config" {
			t.Fatalf("unexpected token status: %+v", st)
		}
	})

	t.Run("401 with token surfaces invalid token error", func(t *testing.T) {
		dataDir := t.TempDir()
		cfg, _, err := config.Load(dataDir)
		if err != nil {
			t.Fatal(err)
		}
		tok := "ghp_expiredtoken"
		if _, err := cfg.UpdateSettings(config.SettingsPatch{UpdateGitHubToken: &tok}); err != nil {
			t.Fatal(err)
		}

		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/repos/test/repo/releases" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			// Even if web redirect works, 401 with token should not be swallowed.
			http.Redirect(w, r, srv.URL+"/test/repo/releases/tag/v0.2.0", http.StatusFound)
		}))
		defer srv.Close()

		m := NewManager(Options{
			Config:     cfg,
			DataDir:    dataDir,
			Version:    "0.1.0",
			Repo:       "test/repo",
			APIBaseURL: srv.URL,
			WebBaseURL: srv.URL,
			ForceEnv:   &RuntimeEnv{DeployMode: "binary", CanSelfUpdate: true},
		})
		st := m.Check(context.Background(), true)
		if !strings.Contains(st.LastError, "401") || !strings.Contains(st.LastError, "Token") {
			t.Fatalf("expected invalid token error, got %q", st.LastError)
		}
	})

	t.Run("403 without token hints configuring token", func(t *testing.T) {
		t.Setenv("GITHUB_TOKEN", "")
		dataDir := t.TempDir()
		cfg, _, err := config.Load(dataDir)
		if err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/repos/test/repo/releases" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		m := NewManager(Options{
			Config:     cfg,
			DataDir:    dataDir,
			Version:    "0.1.0",
			Repo:       "test/repo",
			APIBaseURL: srv.URL,
			WebBaseURL: srv.URL,
			ForceEnv:   &RuntimeEnv{DeployMode: "binary", CanSelfUpdate: true},
		})
		st := m.Check(context.Background(), true)
		if !strings.Contains(st.LastError, "GitHub Token") {
			t.Fatalf("expected rate-limit hint mentioning GitHub Token, got %q", st.LastError)
		}
	})
}
