package protocol

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBuildDesktopChatHeadersMirrorsDesktopClient(t *testing.T) {
	h := BuildDesktopChatHeaders(DesktopChatHeaderParams{
		UID:            "u-1",
		AccessToken:    "tok-1",
		DeviceID:       "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		MachineID:      "0123456789abcdef0123456789abcdef",
		ConversationID: "conv-1",
		TurnRequestID:  "turn-1",
		MessageID:      "msg-1",
	})
	if got := h.Get("User-Agent"); got != DesktopUA {
		t.Fatalf("ua = %q", got)
	}
	if got := h.Get("X-IDE-Type"); got != "WorkBuddy" {
		t.Fatalf("x-ide-type = %q", got)
	}
	if got := h.Get("X-IDE-Version"); got != DesktopVersion {
		t.Fatalf("x-ide-version = %q", got)
	}
	if got := h.Get("X-Agent-Runtime"); got != "local-agent" {
		t.Fatalf("x-agent-runtime = %q", got)
	}
	if got := h.Get("X-Private-Data"); got != "true" {
		t.Fatalf("x-private-data = %q", got)
	}
	if got := h.Get("X-Domain"); got != DesktopDomain {
		t.Fatalf("x-domain = %q", got)
	}
	if got := h.Get("X-Device-Name"); got != "win-aaaaaaaa" {
		t.Fatalf("x-device-name = %q", got)
	}
	if got := h.Get("X-Machine-Id"); got != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("x-machine-id = %q", got)
	}
	if got := h.Get("X-Device-Token"); got != "" {
		t.Fatalf("desktop chat must not carry turing device token, got %q", got)
	}
	if got := h.Get("X-Stainless-Lang"); got != "js" {
		t.Fatalf("x-stainless-lang = %q", got)
	}
}

func TestBuildDesktopRefreshHeadersMirrorsDesktopClient(t *testing.T) {
	h := BuildDesktopRefreshHeaders(DesktopRefreshHeaderParams{
		UID:          "u-1",
		AccessToken:  "acc-1",
		RefreshToken: "ref-1",
		DeviceID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		MachineID:    "0123456789abcdef0123456789abcdef",
	})
	if got := h.Get("User-Agent"); got != DesktopUA {
		t.Fatalf("ua = %q", got)
	}
	if got := h.Get("Authorization"); got != "Bearer acc-1" {
		t.Fatalf("authorization = %q", got)
	}
	if got := h.Get("X-Refresh-Token"); got != "ref-1" {
		t.Fatalf("x-refresh-token = %q", got)
	}
	if got := h.Get("X-Auth-Refresh-Source"); got != "plugin" {
		t.Fatalf("x-auth-refresh-source = %q", got)
	}
	if got := h.Get("X-Domain"); got != DesktopDomain {
		t.Fatalf("x-domain = %q", got)
	}
	if got := h.Get("X-Device-Name"); got != "win-aaaaaaaa" {
		t.Fatalf("x-device-name = %q", got)
	}
	if got := h.Get("X-Device-Token"); got != "" {
		t.Fatalf("desktop refresh must not carry turing device token, got %q", got)
	}
}

func TestBuildDesktopChatBodyDropsCLIHarnessAndAddsCacheKey(t *testing.T) {
	raw, err := BuildDesktopChatBody(map[string]any{
		"model":           "fast-model",
		"messages":        []any{map[string]any{"role": "user", "content": "hi"}},
		"cache_retention": "long",
		"extra_vars":      map[string]any{"harnessMetadata": "cli"},
	}, "c2ac5d93-2df8-4d4e-a3d4-b589b4f0c074", "conv-1")
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if _, has := body["extra_vars"]; has {
		t.Fatalf("desktop body must not carry CLI extra_vars")
	}
	if _, has := body["cache_retention"]; has {
		t.Fatalf("desktop body must not carry CLI cache_retention")
	}
	msgs, _ := body["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("expected leading system message, got %v", body["messages"])
	}
	if key, _ := body["prompt_cache_key"].(string); !strings.HasPrefix(key, "wb2a-c2ac5d93-") || len(key) != len("wb2a-c2ac5d93-")+32 {
		t.Fatalf("unexpected prompt_cache_key %q", key)
	}
}
