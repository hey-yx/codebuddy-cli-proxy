package protocol

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"strings"
	"testing"
)

func TestBuildChatHeadersCLI2192(t *testing.T) {
	h := BuildChatHeaders(ChatHeaderParams{
		Realm:       "cn",
		UID:         "u-linux",
		AccessToken: "tok-123",
	})
	if h.Get("User-Agent") != "CLI/2.192.0 CodeBuddy/2.192.0" {
		t.Fatalf("bad UA: %q", h.Get("User-Agent"))
	}
	if h.Get("Accept-Encoding") != "gzip" {
		t.Fatalf("chat header must request Accept-Encoding: gzip, got %q", h.Get("Accept-Encoding"))
	}
	if h.Get("X-Feature-Module") != "cli_local" || h.Get("X-Agent-Core") != "agent-cli" {
		t.Fatalf("missing cli feature headers")
	}
	if h.Get("X-Client-Platform") != "linux" || h.Get("X-Client-Product") != "CodeBuddy" || h.Get("X-Client-Version") != "2.192.0" {
		t.Fatalf("bad X-Client-* headers")
	}
	if h.Get("X-Private-Data") != "false" {
		t.Fatalf("personal account should default X-Private-Data=false")
	}
	if got := h["x-stainless-os"]; len(got) != 1 || got[0] != "Linux" {
		t.Fatalf("expected wire lowercase x-stainless-os=Linux, got %v", got)
	}
	if h.Get("X-Device-Token") != "" || h.Get("X-Device-Token-Error") != "" {
		t.Fatalf("linux profile must emit neither Turing header")
	}
	for _, forbidden := range []string{"Origin", "Referer", "X-Requested-With", "X-Device-Id", "X-Channel-Device-Id", "X-Device-Name"} {
		if h.Get(forbidden) != "" {
			t.Fatalf("chat header must not contain %s", forbidden)
		}
	}

	hWin := BuildChatHeaders(ChatHeaderParams{
		Realm:          "cn",
		UID:            "u-win",
		AccessToken:    "tok-w",
		ClientPlatform: "windows",
		EnterpriseID:   "ent-1",
	})
	if hWin.Get("X-Client-Platform") != "windows" || hWin.Get("X-Device-Token-Error") != "-100005" {
		t.Fatalf("windows without own token must send -100005")
	}
	if hWin.Get("X-Private-Data") != "true" {
		t.Fatalf("enterprise account should set X-Private-Data=true")
	}
}

func TestBuildRefreshAndBillingHeaders(t *testing.T) {
	rh := BuildRefreshHeaders(RefreshHeaderParams{
		Realm:          "cn",
		UID:            "u-1",
		RefreshToken:   "rt-1",
		ClientPlatform: "macos",
	})
	if rh.Get("User-Agent") != "CLI/2.192.0" || rh.Get("X-Client-Platform") != "macos" || rh.Get("X-Device-Token-Error") != "-100005" {
		t.Fatalf("bad macos refresh headers: %v", rh)
	}
	if rh.Get("Accept-Encoding") != "gzip" {
		t.Fatalf("refresh header must request Accept-Encoding: gzip, got %q", rh.Get("Accept-Encoding"))
	}
	for _, forbidden := range []string{"Origin", "Referer", "X-Requested-With", "X-Device-Id", "X-Channel-Device-Id"} {
		if rh.Get(forbidden) != "" {
			t.Fatalf("refresh must not send %s", forbidden)
		}
	}

	bh := BuildBillingHeaders(BillingHeaderParams{
		Realm:          "cn",
		UID:            "u-1",
		AccessToken:    "tok-1",
		ClientPlatform: "linux",
	})
	if bh.Get("User-Agent") != "CLI/2.192.0" || bh.Get("X-Client-Platform") != "linux" {
		t.Fatalf("bad billing headers")
	}
	if bh.Get("Accept-Encoding") != "gzip" {
		t.Fatalf("billing header must request Accept-Encoding: gzip, got %q", bh.Get("Accept-Encoding"))
	}
	if bh.Get("X-Device-Id") != "" || bh.Get("Origin") != "" {
		t.Fatalf("billing must not carry X-Device-Id or Origin")
	}
}

func TestBuildChatBodyGzipAndStrip(t *testing.T) {
	raw, err := BuildChatBody(map[string]any{
		"model":                  "deepseek-v4.1-flash",
		"messages":               []any{map[string]any{"role": "user", "content": "hi"}},
		"store":                  false,
		"prompt_cache_retention": "24h",
		"metadata":               map[string]any{"a": 1},
		"reasoning_effort":       "high",
	}, "2.192.0", "conv-1")
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	var out map[string]any
	if err := json.NewDecoder(zr).Decode(&out); err != nil {
		t.Fatal(err)
	}
	for _, dropped := range []string{"store", "prompt_cache_retention", "metadata"} {
		if _, exists := out[dropped]; exists {
			t.Fatalf("field %s should be stripped", dropped)
		}
	}
	if out["cache_retention"] != "long" || out["reasoning_summary"] != "auto" {
		t.Fatalf("unexpected injected fields: %v", out)
	}
	ev, _ := out["extra_vars"].(map[string]any)
	hm, _ := ev["harnessMetadata"].(string)
	if !strings.Contains(hm, `"harnessVersion":"2.192.0"`) {
		t.Fatalf("missing harnessVersion in %s", hm)
	}
}

func TestModelsRoutingAndDedup(t *testing.T) {
	all := ListModels("")
	seen := make(map[string]bool, len(all))
	for _, m := range all {
		key := strings.ToLower(m.ID)
		if seen[key] {
			t.Fatalf("duplicate model id in ListModels(\"\"): %s", m.ID)
		}
		seen[key] = true
	}

	cases := []struct {
		model    string
		fallback string
		want     string
	}{
		{"deepseek-v4-pro", "intl", "cn"},
		{"glm-5.2", "intl", "cn"},
		{"grok-4.7", "cn", "intl"},
		{"gpt-6.3-astra", "cn", "intl"},
		{"gemini-4-neon", "cn", "intl"},
		{"deepseek-v4.1-flash-sg", "cn", "intl"},
		{"auto", "cn", "intl"},
		{"glm-5.4", "cn", "cn"},
		{"glm-5.4", "intl", "intl"},
		{"minimax-m4", "intl", "intl"},
		{"cn:grok-4.7", "intl", "cn"},
		{"intl:deepseek-v4-pro", "cn", "intl"},
		{"global:hy4std", "cn", "intl"},
	}
	for _, tc := range cases {
		if got := RealmForModel(tc.model, tc.fallback); got != tc.want {
			t.Fatalf("RealmForModel(%q, %q) = %q, want %q", tc.model, tc.fallback, got, tc.want)
		}
	}
}
