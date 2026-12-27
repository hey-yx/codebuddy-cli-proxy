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
		Domain:      "www.codebuddy.cn",
		UID:         "u-linux",
		AccessToken: "tok-123",
		NodeVersion: "v24.19.0",
	})
	if h.Get("X-Domain") != "www.codebuddy.cn" {
		t.Fatalf("expected session domain www.codebuddy.cn preserved verbatim, got %q", h.Get("X-Domain"))
	}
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
	if h.Get("X-Private-Data") != "" {
		t.Fatalf("personal account should omit X-Private-Data by default, got %q", h.Get("X-Private-Data"))
	}
	if got := h["x-stainless-os"]; len(got) != 1 || got[0] != "Linux" {
		t.Fatalf("expected wire lowercase x-stainless-os=Linux, got %v", got)
	}
	if got := h["x-stainless-runtime-version"]; len(got) != 1 || got[0] != "v24.19.0" {
		t.Fatalf("expected x-stainless-runtime-version=v24.19.0, got %v", got)
	}
	if conv := h.Get("X-Conversation-ID"); len(conv) != 36 || conv[14] != '7' {
		t.Fatalf("expected UUIDv7 X-Conversation-ID, got %q", conv)
	}
	if turn := h.Get("X-Conversation-Request-ID"); len(turn) != 32 || turn[12] != '7' {
		t.Fatalf("expected 32-char UUIDv7Hex X-Conversation-Request-ID, got %q", turn)
	}
	if msg := h.Get("X-Conversation-Message-ID"); len(msg) != 32 || msg[12] != '7' {
		t.Fatalf("expected 32-char UUIDv7Hex X-Conversation-Message-ID, got %q", msg)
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

func TestBuildRefreshBillingAndSessionHeaders(t *testing.T) {
	if got := RefreshBase("cn", "www.codebuddy.cn", ""); got != "https://www.codebuddy.cn" {
		t.Fatalf("RefreshBase should pin to session domain, got %q", got)
	}
	if got := RefreshBase("cn", "www.codebuddy.cn", "http://127.0.0.1:9999/"); got != "http://127.0.0.1:9999" {
		t.Fatalf("RefreshBase should respect cnOverride, got %q", got)
	}

	rh := BuildRefreshHeaders(RefreshHeaderParams{
		Realm:          "cn",
		Domain:         "www.codebuddy.cn",
		UID:            "u-1",
		RefreshToken:   "rt-1",
		ClientPlatform: "macos",
	})
	if rh.Get("X-Domain") != "www.codebuddy.cn" {
		t.Fatalf("refresh X-Domain should preserve www.codebuddy.cn, got %q", rh.Get("X-Domain"))
	}
	if rh.Get("User-Agent") != "CodeBuddy/2.192.0 CLI/2.192.0" || rh.Get("X-Client-Platform") != "macos" || rh.Get("X-Device-Token-Error") != "-100005" {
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
		Domain:         "www.codebuddy.cn",
		UID:            "u-1",
		AccessToken:    "tok-1",
		ClientPlatform: "linux",
	})
	if bh.Get("X-Domain") != "www.codebuddy.cn" {
		t.Fatalf("billing X-Domain should preserve www.codebuddy.cn, got %q", bh.Get("X-Domain"))
	}
	if bh.Get("User-Agent") != "CodeBuddy/2.192.0 CLI/2.192.0" || bh.Get("X-Client-Platform") != "linux" {
		t.Fatalf("bad billing headers: %v", bh)
	}
	if bh.Get("Accept-Encoding") != "gzip" {
		t.Fatalf("billing header must request Accept-Encoding: gzip, got %q", bh.Get("Accept-Encoding"))
	}
	if bh.Get("X-Device-Id") != "" || bh.Get("Origin") != "" {
		t.Fatalf("billing must not carry X-Device-Id or Origin")
	}

	sr := BuildSessionReportHeaders(SessionHeaderParams{
		Realm:          "cn",
		Domain:         "www.codebuddy.cn",
		UID:            "u-1",
		AccessToken:    "tok-1",
		ClientPlatform: "linux",
		DeviceID:       "dev-uuid-1",
		DeviceName:     "my box",
	})
	if sr.Get("X-Device-Id") != "dev-uuid-1" || sr.Get("X-Channel-Device-Id") != "dev-uuid-1" {
		t.Fatalf("session report must carry device id headers, got %v", sr)
	}
	if sr.Get("X-Device-Name") != "my%20box" {
		t.Fatalf("session report must encode device name like encodeURIComponent, got %q", sr.Get("X-Device-Name"))
	}

	hb := BuildSessionHeartbeatHeaders(SessionHeaderParams{
		Realm:          "cn",
		Domain:         "www.codebuddy.cn",
		UID:            "u-1",
		AccessToken:    "tok-1",
		ClientPlatform: "linux",
		DeviceID:       "dev-uuid-1",
		DeviceName:     "my box",
	})
	for _, forbidden := range []string{"X-Device-Id", "X-Channel-Device-Id", "X-Device-Name"} {
		if hb.Get(forbidden) != "" {
			t.Fatalf("session heartbeat must NOT carry %s", forbidden)
		}
	}
}

func TestBuildChatBodyGzipAndStrip(t *testing.T) {
	raw, err := BuildChatBodyWithHarness(map[string]any{
		"model":                  "deepseek-v4.1-flash",
		"messages":               []any{map[string]any{"role": "user", "content": "hi"}},
		"store":                  false,
		"prompt_cache_retention": "24h",
		"metadata":               map[string]any{"a": 1},
		"reasoning_effort":       "high",
	}, "2.192.0", HarnessMeta{
		ConversationID:    "conv-1",
		ContextWindowID:   "cw-1",
		StepIndex:         2,
		PreviousMessageID: "01a2b769f060779ca1896232cb83cb3d",
	}, true)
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
	if ev["interactionType"] != "prompt" {
		t.Fatalf("expected interactionType=prompt matching official CLI 2.192.0, got %v", ev["interactionType"])
	}
	hm, _ := ev["harnessMetadata"].(string)
	if !strings.Contains(hm, `"harnessVersion":"2.192.0"`) ||
		!strings.Contains(hm, `"stepIndex":2`) ||
		!strings.Contains(hm, `"previous":{"conversationMessageId":"01a2b769f060779ca1896232cb83cb3d"}`) ||
		!strings.Contains(hm, `"contextWindowId":"cw-1"`) {
		t.Fatalf("unexpected harnessMetadata: %s", hm)
	}

	plain, err := BuildChatBodyWithHarness(map[string]any{
		"model":    "deepseek-v4.1-flash",
		"messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}, "2.192.0", HarnessMeta{ConversationID: "conv-1"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(plain) == 0 || plain[0] != '{' {
		t.Fatalf("expected uncompressed JSON when compress=false")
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
