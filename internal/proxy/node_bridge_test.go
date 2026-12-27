package proxy

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestNodeBridgeForwardAndGzip(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	bridge, err := StartNodeBridge()
	if err != nil {
		t.Fatalf("StartNodeBridge failed: %v", err)
	}
	defer bridge.Close()

	if !strings.HasPrefix(bridge.NodeVersion(), "v") {
		t.Fatalf("unexpected node version: %q", bridge.NodeVersion())
	}

	var gotUA, gotStainless, gotCE, gotAL, gotSFM, gotBody string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotStainless = r.Header.Get("x-stainless-os")
		gotCE = r.Header.Get("Content-Encoding")
		gotAL = r.Header.Get("accept-language")
		gotSFM = r.Header.Get("sec-fetch-mode")
		if gotCE == "gzip" {
			zr, zErr := gzip.NewReader(r.Body)
			if zErr != nil {
				t.Errorf("bad gzip body: %v", zErr)
				http.Error(w, "bad gzip", 400)
				return
			}
			defer zr.Close()
			b, _ := io.ReadAll(zr)
			gotBody = string(b)
		} else {
			b, _ := io.ReadAll(r.Body)
			gotBody = string(b)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "data: {\"ok\":true}\n\n")
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer up.Close()

	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set("User-Agent", "CLI/2.192.0 CodeBuddy/2.192.0")
	h["x-stainless-os"] = []string{"Linux"}

	plain := []byte(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}]}`)
	resp, err := bridge.DoWithStyle(context.Background(), http.MethodPost, up.URL+"/v2/chat/completions", h, plain, "acct-1", "", 15*time.Second, true, true)
	if err != nil {
		t.Fatalf("bridge.DoWithStyle failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	out, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(out), "[DONE]") {
		t.Fatalf("unexpected SSE body: %q", string(out))
	}
	if gotUA != "CLI/2.192.0 CodeBuddy/2.192.0" || gotStainless != "Linux" {
		t.Fatalf("header mismatch: ua=%q stainless=%q", gotUA, gotStainless)
	}
	if gotAL != "*" || gotSFM != "cors" {
		t.Fatalf("fetch-style header mismatch: accept-language=%q sec-fetch-mode=%q", gotAL, gotSFM)
	}
	if gotCE != "gzip" || !bytes.Equal([]byte(gotBody), plain) {
		t.Fatalf("gzip mismatch: ce=%q body=%q", gotCE, gotBody)
	}
}
