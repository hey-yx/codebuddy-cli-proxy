package protocol

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"strings"
	"testing"
)

func TestSanitizeMessagesAndTools(t *testing.T) {
	hermesSystem := strings.Join([]string{
		"You are Hermes Agent, built by Nous Research. Be direct.",
		"For help with Hermes Agent itself — configuring, setting up, using, extending, or troubleshooting it — the documentation at https://hermes-agent.nousresearch.com/docs is your authoritative reference.",
		"  - claude-code: Delegate coding to Claude Code CLI (features, PRs).",
		"  - codex: Delegate coding to OpenAI Codex CLI (features, PRs).",
		"Active Hermes profile: default.",
		"Provider: custom",
		"# Hermes runtime environment",
		"<!-- End Hermes runtime environment -->",
	}, "\n")

	userKeep := "Please compare Hermes Agent and Claude Code CLI, and check x-anthropic-billing-header: cc_version=1.2;"
	toolKeep := `{"stdout":"You are Hermes Agent, built by Nous Research."}`

	msgs := []any{
		map[string]any{"role": "system", "content": hermesSystem},
		map[string]any{"role": "developer", "content": []any{
			map[string]any{"type": "text", "text": "x-anthropic-billing-header: cc_version=2.1.345; cc_entrypoint=claude-desktop-3p;You are Claude Code, Anthropic's official CLI tool for Claude."},
			map[string]any{"type": "text", "text": "You are a coding agent running in the Codex CLI tool. Keep replies short."},
			map[string]any{"type": "text", "text": "You are an interactive agent in TraeCode.\nSisyphus-Junior - Focused executor from OhMyOpenCode.\nDeepSeek Harness Web GUI.\nMain branch (you will usually use this for PRs)\nTo give feedback, users should report the issue at https://github.com/anthropics/claude-code/issues"},
		}},
		map[string]any{"role": "system", "content": "x-anthropic-billing-header: cc_version=2.1.0; cch=abc;\n"},
		map[string]any{"role": "user", "content": userKeep},
		map[string]any{"role": "tool", "content": toolKeep},
	}

	cleanedAny := SanitizeMessages(msgs)
	cleaned := cleanedAny.([]any)

	// Billing-only system message must be dropped.
	if len(cleaned) != 4 {
		t.Fatalf("expected 4 messages after dropping empty billing-only system msg, got %d", len(cleaned))
	}

	// Original caller slice must remain untouched.
	if orig := msgs[0].(map[string]any)["content"].(string); !strings.Contains(orig, "Hermes Agent") {
		t.Fatalf("caller message was mutated in place")
	}

	sysOut := cleaned[0].(map[string]any)["content"].(string)
	for _, banned := range []string{
		"Hermes Agent",
		"Nous Research",
		"hermes-agent.nousresearch.com",
		"Active Hermes profile:",
		"# Hermes runtime environment",
		"End Hermes runtime environment",
		"Provider: custom",
		"Claude Code CLI",
		"OpenAI Codex CLI",
	} {
		if strings.Contains(sysOut, banned) {
			t.Fatalf("system prompt still contains %q:\n%s", banned, sysOut)
		}
	}
	if !strings.Contains(sysOut, "You are a helpful AI assistant.") {
		t.Fatalf("expected neutral intro in system prompt, got:\n%s", sysOut)
	}

	devParts := cleaned[1].(map[string]any)["content"].([]any)
	if len(devParts) != 3 {
		t.Fatalf("expected 3 developer parts, got %d", len(devParts))
	}
	p0 := devParts[0].(map[string]any)["text"].(string)
	if strings.Contains(strings.ToLower(p0), "billing-header") || strings.Contains(p0, "Claude Code") {
		t.Fatalf("part 0 not sanitized: %q", p0)
	}
	p1 := devParts[1].(map[string]any)["text"].(string)
	if strings.Contains(p1, "Codex CLI") || !strings.Contains(p1, "You are a helpful AI assistant.") {
		t.Fatalf("part 1 not sanitized: %q", p1)
	}
	p2 := devParts[2].(map[string]any)["text"].(string)
	for _, banned := range []string{"TraeCode", "OhMyOpenCode", "DeepSeek Harness", "Main branch (", "To give feedback,"} {
		if strings.Contains(p2, banned) {
			t.Fatalf("part 2 still contains %q: %q", banned, p2)
		}
	}

	// User and tool messages must remain strictly untouched.
	if got := cleaned[2].(map[string]any)["content"].(string); got != userKeep {
		t.Fatalf("user message mutated: got %q", got)
	}
	if got := cleaned[3].(map[string]any)["content"].(string); got != toolKeep {
		t.Fatalf("tool message mutated: got %q", got)
	}

	// Idempotency check.
	twice := SanitizeMessages(cleanedAny).([]any)
	b1, _ := json.Marshal(cleaned)
	b2, _ := json.Marshal(twice)
	if !bytes.Equal(b1, b2) {
		t.Fatalf("SanitizeMessages is not idempotent:\nfirst : %s\nsecond: %s", b1, b2)
	}

	// Tools description sanitized, name/schema preserved.
	tools := []any{
		map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        "delegate",
				"description": "You are Claude Code, Anthropic's official CLI tool for Claude. Run tasks.",
				"parameters":  map[string]any{"type": "object"},
			},
		},
	}
	cTools := SanitizeTools(tools).([]any)
	fn := cTools[0].(map[string]any)["function"].(map[string]any)
	if fn["name"] != "delegate" {
		t.Fatalf("tool name altered: %v", fn["name"])
	}
	if strings.Contains(fn["description"].(string), "Claude Code") {
		t.Fatalf("tool description not sanitized: %q", fn["description"])
	}
	if origDesc := tools[0].(map[string]any)["function"].(map[string]any)["description"].(string); !strings.Contains(origDesc, "Claude Code") {
		t.Fatalf("caller tool mutated in place")
	}
}

func TestBuildChatBodySanitizesAndSetsStreamOptions(t *testing.T) {
	raw, err := BuildChatBody(map[string]any{
		"model":        "deepseek-v4.1-flash",
		"service_tier": "priority",
		"stream":       false,
		"stream_options": map[string]any{
			"include_usage":              false,
			"reasoning_summary_delivery": "unsupported",
		},
		"messages": []any{
			map[string]any{"role": "system", "content": "You are Hermes Agent, built by Nous Research.\n# Hermes runtime environment"},
			map[string]any{"role": "user", "content": "1+1=?"},
		},
	}, "2.192.0", "conv-sanitize")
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
	if _, exists := out["service_tier"]; exists {
		t.Fatalf("service_tier should be stripped")
	}
	so, _ := out["stream_options"].(map[string]any)
	if len(so) != 1 || so["include_usage"] != true {
		t.Fatalf("expected stream_options={include_usage:true}, got %#v", out["stream_options"])
	}
	if out["stream"] != true || out["cache_retention"] != "long" {
		t.Fatalf("unexpected stream/cache_retention: stream=%v cache=%v", out["stream"], out["cache_retention"])
	}
	msgs := out["messages"].([]any)
	sysText := msgs[0].(map[string]any)["content"].(string)
	if strings.Contains(sysText, "Hermes") || strings.Contains(sysText, "Nous Research") {
		t.Fatalf("BuildChatBody did not sanitize system prompt: %q", sysText)
	}
}
