package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"codebuddy-cli-proxy/internal/config"
	"codebuddy-cli-proxy/internal/store"
)

func TestAggregateSSEContentAndTools(t *testing.T) {
	sse := strings.Join([]string{
		`data: {"id":"chatcmpl-test","created":1700000000,"choices":[{"index":0,"delta":{"reasoning_content":"think "}}]}`,
		`data: {"id":"chatcmpl-test","choices":[{"index":0,"delta":{"content":"hel"}}]}`,
		`data: {"id":"chatcmpl-test","choices":[{"index":0,"delta":{"content":"lo"}}]}`,
		`data: {"id":"chatcmpl-test","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"lookup","arguments":"{\"q\":"}}]}}]}`,
		`data: {"id":"chatcmpl-test","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"ok\"}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":12,"completion_tokens":5}}`,
		`data: [DONE]`,
	}, "\n")

	out, pt, ct, err := aggregateSSE(strings.NewReader(sse), "deepseek-v4.1-flash")
	if err != nil {
		t.Fatal(err)
	}
	if pt != 12 || ct != 5 {
		t.Fatalf("bad usage: pt=%d ct=%d", pt, ct)
	}
	choices := out["choices"].([]map[string]any)
	msg := choices[0]["message"].(map[string]any)
	if msg["content"] != "hello" || msg["reasoning_content"] != "think " {
		t.Fatalf("unexpected msg: %+v", msg)
	}
	tcs := msg["tool_calls"].([]map[string]any)
	fn := tcs[0]["function"].(map[string]any)
	if len(tcs) != 1 || fn["name"] != "lookup" || fn["arguments"] != `{"q":"ok"}` {
		t.Fatalf("unexpected tool calls: %+v", tcs)
	}
}

func TestStreamSSEPassthroughCapturesJSONError(t *testing.T) {
	rec := httptest.NewRecorder()
	_, _, err := streamSSEPassthrough(rec, strings.NewReader(`{"code":11140,"msg":"restricted"}`))
	if err == nil {
		t.Fatalf("expected error for non-SSE JSON error body")
	}
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected HTTP 502, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "upstream_error") {
		t.Fatalf("expected upstream_error JSON response, got %s", rec.Body.String())
	}

	rec2 := httptest.NewRecorder()
	pt, ct, err := streamSSEPassthrough(rec2, strings.NewReader("data: {\"usage\":{\"prompt_tokens\":3,\"completion_tokens\":4}}\n\ndata: [DONE]\n"))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if rec2.Code != http.StatusOK || pt != 3 || ct != 4 {
		t.Fatalf("unexpected SSE result: code=%d pt=%d ct=%d", rec2.Code, pt, ct)
	}
}

func TestHandleCreditsAccountRequiresConfirmation(t *testing.T) {
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := store.NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv := New(cfg, pool, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/admin/accounts/u1/credits", strings.NewReader(`{}`))
	req.SetPathValue("uid", "u1")
	rec := httptest.NewRecorder()
	srv.handleCreditsAccount(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when confirmNonCLI missing, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "non_cli_confirmation_required") {
		t.Fatalf("expected non_cli_confirmation_required code, got %s", rec.Body.String())
	}
}
