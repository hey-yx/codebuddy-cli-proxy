package server

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"workbuddy2api-pure/internal/config"
	"workbuddy2api-pure/internal/protocol"
	"workbuddy2api-pure/internal/proxy"
	"workbuddy2api-pure/internal/store"
)

func TestAggregateSSEContentAndTools(t *testing.T) {
	sse := strings.Join([]string{
		`data: {"id":"chatcmpl-test","created":1700000000,"choices":[{"index":0,"delta":{"reasoning_content":"think "}}]}`,
		`data: {"id":"chatcmpl-test","choices":[{"index":0,"delta":{"content":"hel"}}]}`,
		`data: {"id":"chatcmpl-test","choices":[{"index":0,"delta":{"content":"lo"}}]}`,
		`data: {"id":"chatcmpl-test","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"lookup","arguments":"{\"q\":"}}]}}]}`,
		`data: {"id":"chatcmpl-test","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"ok\"}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":12,"completion_tokens":5,"prompt_tokens_details":{"cached_tokens":9},"completion_tokens_details":{"reasoning_tokens":3}}}`,
		`data: [DONE]`,
	}, "\n")

	out, u, err := aggregateSSE(strings.NewReader(sse), "deepseek-v4.1-flash")
	if err != nil {
		t.Fatal(err)
	}
	if u.PromptTokens != 12 || u.CompletionTokens != 5 || u.CachedTokens != 9 || u.ReasoningTokens != 3 {
		t.Fatalf("bad usage: %+v", u)
	}
	outUsage := out["usage"].(map[string]any)
	pd := outUsage["prompt_tokens_details"].(map[string]any)
	if pd["cached_tokens"] != 9 {
		t.Fatalf("expected cached_tokens=9 in output usage, got %+v", outUsage)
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
	_, err := streamSSEPassthrough(rec, strings.NewReader(`{"code":11140,"msg":"restricted"}`), time.Now())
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
	streamBody := strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"hi"}}]}`,
		`data: {"usage":{"prompt_tokens":100,"completion_tokens":20,"prompt_cache_hit_tokens":80}}`,
		`data: [DONE]`,
	}, "\n\n") + "\n\n"
	u, err := streamSSEPassthrough(rec2, strings.NewReader(streamBody), time.Now().Add(-50*time.Millisecond))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if rec2.Code != http.StatusOK || u.PromptTokens != 100 || u.CompletionTokens != 20 || u.CachedTokens != 80 {
		t.Fatalf("unexpected SSE result: code=%d usage=%+v", rec2.Code, u)
	}
	if u.TTFTMs <= 0 {
		t.Fatalf("expected positive TTFTMs, got %d", u.TTFTMs)
	}
}

func TestComputeUsageStatsAndCacheRate(t *testing.T) {
	now := time.Now().Truncate(time.Hour).Add(30 * time.Minute)
	logs := []RequestLog{
		{
			Time:             now.Add(-10 * time.Minute).Unix(),
			Model:            "deepseek-v4.1-flash",
			UID:              "u1",
			AccountName:      "Alice",
			Status:           200,
			LatencyMs:        400,
			TTFTMs:           120,
			PromptTokens:     1000,
			CompletionTokens: 200,
			CachedTokens:     750,
			ReasoningTokens:  50,
			Stream:           true,
		},
		{
			Time:             now.Add(-20 * time.Minute).Unix(),
			Model:            "deepseek-v4.1-flash",
			UID:              "u1",
			AccountName:      "Alice",
			Status:           502,
			LatencyMs:        800,
			PromptTokens:     0,
			CompletionTokens: 0,
			Error:            "upstream timeout",
		},
		{
			Time:             now.Add(-2 * time.Hour).Unix(),
			Model:            "claude-sonnet",
			UID:              "u2",
			AccountName:      "Bob",
			Status:           200,
			LatencyMs:        600,
			TTFTMs:           200,
			PromptTokens:     200,
			CompletionTokens: 100,
			CachedTokens:     800, // Anthropic-style uncached input separate from cache_read
			Stream:           true,
		},
	}

	res := computeUsageStats(logs, "24h", now)
	sum := res["summary"].(usageBucket)
	if sum.Requests != 3 || sum.OK != 2 || sum.Errors != 1 {
		t.Fatalf("bad summary counts: %+v", sum)
	}
	if sum.CachedTokens != 1550 || sum.PromptTokens != 1200 || sum.CompletionTokens != 300 || sum.ReasoningTokens != 50 {
		t.Fatalf("bad token sums: %+v", sum)
	}
	if sum.CacheHitRate <= 0 || sum.CacheHitRate > 100 {
		t.Fatalf("invalid cache hit rate: %v", sum.CacheHitRate)
	}
	if sum.AvgTTFTMs != 160 {
		t.Fatalf("expected AvgTTFTMs=160, got %d", sum.AvgTTFTMs)
	}
	models := res["byModel"].([]modelUsageRow)
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
	if got := calcCacheHitRate(1000, 800, 0); got != 80 {
		t.Fatalf("expected OpenAI cache rate 80, got %v", got)
	}
	if got := calcCacheHitRate(200, 800, 0); got != 80 {
		t.Fatalf("expected Anthropic cache rate 80, got %v", got)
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

func TestHandleCreditsAccountCLIWarning(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != protocol.ResourceSummaryPath {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"IsPaidUser":false,"Packages":[{"CycleTotalCapacity":"500","CycleUsedCapacity":"10","CycleRemainCapacity":"490"}]}}`))
	}))
	defer upstream.Close()

	srv, _ := newChatTestServer(t, upstream.URL, []*store.Account{
		{
			UID:            "cli-acc",
			Realm:          "cn",
			AccessToken:    "ck_cli.test",
			Enabled:        true,
			ExpiresAt:      time.Now().Unix() + 3600,
			ClientPlatform: "linux",
			AuthChannel:    "CLI",
			ProtocolRev:    "cli-clean-v4",
		},
		{
			UID:            "wb-acc",
			Realm:          "cn",
			AccessToken:    "ck_wb.test",
			Enabled:        true,
			ExpiresAt:      time.Now().Unix() + 3600,
			ClientPlatform: "macos",
			AuthChannel:    "WorkBuddy",
		},
	})

	reqCLI := httptest.NewRequest(http.MethodPost, "/api/admin/accounts/cli-acc/credits", strings.NewReader(`{"confirmNonCLI":true}`))
	reqCLI.SetPathValue("uid", "cli-acc")
	recCLI := httptest.NewRecorder()
	srv.handleCreditsAccount(recCLI, reqCLI)
	if recCLI.Code != http.StatusOK {
		t.Fatalf("expected 200 for cli-acc, got %d (%s)", recCLI.Code, recCLI.Body.String())
	}
	var respCLI map[string]any
	if err := json.Unmarshal(recCLI.Body.Bytes(), &respCLI); err != nil {
		t.Fatal(err)
	}
	if respCLI["isCliChannel"] != true {
		t.Fatalf("expected isCliChannel=true, got %v", respCLI["isCliChannel"])
	}
	if warn, _ := respCLI["warning"].(string); !strings.Contains(warn, "CLI") {
		t.Fatalf("expected non-empty CLI warning, got %q", warn)
	}

	reqWB := httptest.NewRequest(http.MethodPost, "/api/admin/accounts/wb-acc/credits", strings.NewReader(`{"confirmNonCLI":true}`))
	reqWB.SetPathValue("uid", "wb-acc")
	recWB := httptest.NewRecorder()
	srv.handleCreditsAccount(recWB, reqWB)
	if recWB.Code != http.StatusOK {
		t.Fatalf("expected 200 for wb-acc, got %d (%s)", recWB.Code, recWB.Body.String())
	}
	var respWB map[string]any
	if err := json.Unmarshal(recWB.Body.Bytes(), &respWB); err != nil {
		t.Fatal(err)
	}
	if respWB["isCliChannel"] != false {
		t.Fatalf("expected isCliChannel=false, got %v", respWB["isCliChannel"])
	}
	if _, hasWarn := respWB["warning"]; hasWarn {
		t.Fatalf("expected no warning for non-CLI account, got %v", respWB["warning"])
	}
}

func newChatTestServer(t *testing.T, upstreamURL string, accs []*store.Account) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	cfg, _, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	key, err := cfg.AddAPIKey("test", "cn")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.UpdateSettings(config.SettingsPatch{
		CNChatUpstream:  &upstreamURL,
		DesktopUpstream: &upstreamURL,
	}); err != nil {
		t.Fatal(err)
	}
	pool, err := store.NewPool(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := pool.Import(accs); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.PushDeviceToken("", "v3:test-device-token-fixture", 240, "windows"); err != nil {
		t.Fatal(err)
	}
	return New(cfg, pool, nil), key.Key
}

func TestHandleChat401RevokedStopsImmediately(t *testing.T) {
	var chatCalls, refreshCalls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/chat/completions":
			chatCalls.Add(1)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":401,"msg":"expired-session-xyz"}`))
		case "/v2/plugin/auth/token/refresh":
			refreshCalls.Add(1)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":12153,"msg":"invalid_grant: refresh token revoked"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "u1", Nickname: "One", Realm: "cn", AccessToken: "tok-1", RefreshToken: "rt-1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "u2", Nickname: "Two", Realm: "cn", AccessToken: "tok-2", RefreshToken: "rt-2", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on revoked refresh, got %d (%s)", rec.Code, rec.Body.String())
	}
	if chatCalls.Load() != 1 || refreshCalls.Load() != 1 {
		t.Fatalf("must stop immediately without trying peer account: chat=%d refresh=%d", chatCalls.Load(), refreshCalls.Load())
	}
	logs := srv.snapshotRequests()
	if len(logs) != 1 || logs[0].UID != "u1" || logs[0].Status != http.StatusUnauthorized {
		t.Fatalf("expected RequestLog with u1/401, got %+v", logs)
	}
	if !strings.Contains(logs[0].Error, "expired-session-xyz") || !strings.Contains(logs[0].Error, "12153") {
		t.Fatalf("expected original 401 & 12153 in RequestLog.Error, got %q", logs[0].Error)
	}
}

func TestHandleChat401RefreshSuccessRetries(t *testing.T) {
	var chatCalls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/chat/completions":
			n := chatCalls.Add(1)
			if n == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"code":401,"msg":"token_expired"}`))
				return
			}
			if r.Header.Get("Authorization") != "Bearer tok-new" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {\"id\":\"c1\",\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":1}}\n\ndata: [DONE]\n\n"))
		case "/v2/plugin/auth/token/refresh":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":0,"data":{"accessToken":"tok-new","refreshToken":"rt-new"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "u1", Realm: "cn", AccessToken: "tok-old", RefreshToken: "rt-old", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("expected 200 ok after refresh retry, got %d (%s)", rec.Code, rec.Body.String())
	}
	if chatCalls.Load() != 2 {
		t.Fatalf("expected exactly 2 chat calls, got %d", chatCalls.Load())
	}
}

func TestHandleChatBanAndChannelErrorStopImmediately(t *testing.T) {
	// Case 1: 403 / 17271 bans account and records raw error.
	var banCalls atomic.Int32
	banMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		banCalls.Add(1)
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":17271,"msg":"risk_rule_hit"}`))
	}))
	defer banMock.Close()

	srv1, key1 := newChatTestServer(t, banMock.URL, []*store.Account{
		{UID: "b1", Realm: "cn", AccessToken: "t1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "b2", Realm: "cn", AccessToken: "t2", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	req1 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req1.Header.Set("Authorization", "Bearer "+key1)
	rec1 := httptest.NewRecorder()
	srv1.Handler().ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusForbidden || banCalls.Load() != 1 {
		t.Fatalf("expected immediate 403 stop on 17271, got code=%d calls=%d", rec1.Code, banCalls.Load())
	}
	if !strings.Contains(srv1.snapshotRequests()[0].Error, "risk_rule_hit") {
		t.Fatalf("expected raw ban error in log, got %q", srv1.snapshotRequests()[0].Error)
	}

	// Case 2: 400 / 11-128 returns 400 immediately without rotating or banning.
	var chCalls atomic.Int32
	chMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chCalls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":"11-128","msg":"Illegal API invocation from an unapproved channel"}`))
	}))
	defer chMock.Close()

	srv2, key2 := newChatTestServer(t, chMock.URL, []*store.Account{
		{UID: "c1", Realm: "cn", AccessToken: "t1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "c2", Realm: "cn", AccessToken: "t2", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	req2 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req2.Header.Set("Authorization", "Bearer "+key2)
	rec2 := httptest.NewRecorder()
	srv2.Handler().ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusBadRequest || chCalls.Load() != 1 {
		t.Fatalf("expected immediate 400 stop on 11-128, got code=%d calls=%d", rec2.Code, chCalls.Load())
	}
	if acc, _ := srv2.pool.Get("c1"); acc == nil || acc.Banned {
		t.Fatalf("11-128 must not ban account c1")
	}
	if !strings.Contains(srv2.snapshotRequests()[0].Error, "11-128") {
		t.Fatalf("expected 11-128 in RequestLog.Error, got %q", srv2.snapshotRequests()[0].Error)
	}
}

func TestHandleChatSanitizesAndStableConvIDAndCacheStats(t *testing.T) {
	var convIDs []string
	var bodies []map[string]any
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		convIDs = append(convIDs, r.Header.Get("X-Conversation-ID"))
		zr, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Errorf("expected gzip body from proxy: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		raw, _ := io.ReadAll(zr)
		_ = zr.Close()
		var obj map[string]any
		_ = json.Unmarshal(raw, &obj)
		bodies = append(bodies, obj)

		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"id\":\"s1\",\"choices\":[{\"delta\":{\"content\":\"4\"},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":1000,\"completion_tokens\":2,\"cached_tokens\":800}}\n\ndata: [DONE]\n\n"))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "u1", Realm: "cn", AccessToken: "tok", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})

	for _, startedLine := range []string{
		"Conversation started: Sunday, December 27, 2026 15:00",
		"Conversation started: Sunday, December 27, 2026 15:05",
	} {
		payload := map[string]any{
			"model": "deepseek-v4.1-flash",
			"messages": []any{
				map[string]any{"role": "system", "content": "You are Hermes Agent, built by Nous Research.\n" + startedLine + "\n# Hermes runtime environment"},
				map[string]any{"role": "user", "content": "2+2=?"},
			},
			"stream": false,
		}
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(string(b)))
		req.Header.Set("Authorization", "Bearer "+apiKey)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
		}
	}

	if len(convIDs) != 2 || convIDs[0] == "" || convIDs[0] != convIDs[1] {
		t.Fatalf("expected identical X-Conversation-ID across dynamic timestamp change, got %v", convIDs)
	}
	for i, obj := range bodies {
		so, _ := obj["stream_options"].(map[string]any)
		if so["include_usage"] != true || obj["cache_retention"] != "long" {
			t.Fatalf("body[%d] missing stream_options/cache_retention: %v", i, obj)
		}
		sysTxt := obj["messages"].([]any)[0].(map[string]any)["content"].(string)
		if strings.Contains(sysTxt, "Hermes Agent") || strings.Contains(sysTxt, "Nous Research") {
			t.Fatalf("body[%d] leaked Hermes fingerprint: %q", i, sysTxt)
		}
	}
	stats := computeUsageStats(srv.snapshotRequests(), "24h", time.Now())
	sum := stats["summary"].(usageBucket)
	if sum.CacheHitRate != 80 {
		t.Fatalf("expected CacheHitRate=80 from top-level cached_tokens, got %v", sum.CacheHitRate)
	}
}

func TestMultiTurnHarnessMetadataAndNodeBridge(t *testing.T) {
	var msgIDs, convIDs, domains, privates, runtimeVers []string
	var hmList []map[string]any
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		msgIDs = append(msgIDs, r.Header.Get("X-Conversation-Message-ID"))
		convIDs = append(convIDs, r.Header.Get("X-Conversation-ID"))
		domains = append(domains, r.Header.Get("X-Domain"))
		privates = append(privates, r.Header.Get("X-Private-Data"))
		runtimeVers = append(runtimeVers, r.Header.Get("x-stainless-runtime-version"))
		zr, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Errorf("expected gzip body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		raw, _ := io.ReadAll(zr)
		_ = zr.Close()
		var obj map[string]any
		_ = json.Unmarshal(raw, &obj)
		ev, _ := obj["extra_vars"].(map[string]any)
		var hm map[string]any
		if hmStr, ok := ev["harnessMetadata"].(string); ok {
			_ = json.Unmarshal([]byte(hmStr), &hm)
		}
		hmList = append(hmList, hm)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"id\":\"s1\",\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":1}}\n\ndata: [DONE]\n\n"))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "u1", Realm: "cn", Domain: "www.codebuddy.cn", AccessToken: "tok", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	bridge, bErr := proxy.StartNodeBridge()
	if bErr == nil {
		srv.pool.SetNodeBridge(bridge)
		defer bridge.Close()
	}

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("X-Session-ID", "sess-fixed")
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("turn %d expected 200, got %d (%s)", i, rec.Code, rec.Body.String())
		}
	}

	if len(convIDs) != 2 || convIDs[0] != convIDs[1] || convIDs[0][14] != '7' {
		t.Fatalf("expected consistent UUIDv7 X-Conversation-ID, got %v", convIDs)
	}
	if domains[0] != "www.codebuddy.cn" || privates[0] != "" {
		t.Fatalf("expected verbatim domain and omitted X-Private-Data, got domains=%v privates=%v", domains, privates)
	}
	if bErr == nil && runtimeVers[0] != bridge.NodeVersion() {
		t.Fatalf("expected x-stainless-runtime-version=%s, got %s", bridge.NodeVersion(), runtimeVers[0])
	}
	if step0, _ := hmList[0]["stepIndex"].(float64); step0 != 0 {
		t.Fatalf("turn 0 stepIndex should be 0, got %v", hmList[0])
	}
	if _, hasPrev := hmList[0]["previous"]; hasPrev {
		t.Fatalf("turn 0 must not have previous: %v", hmList[0])
	}
	if step1, _ := hmList[1]["stepIndex"].(float64); step1 != 1 {
		t.Fatalf("turn 1 stepIndex should be 1, got %v", hmList[1])
	}
	prev, _ := hmList[1]["previous"].(map[string]any)
	if prev["conversationMessageId"] != msgIDs[0] {
		t.Fatalf("turn 1 previous.conversationMessageId=%v want %s", prev, msgIDs[0])
	}
}

func TestChatCompletionsConcurrentBurstQueuesOnSingleActive(t *testing.T) {
	var curConc, maxConc atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := curConc.Add(1)
		for {
			prev := maxConc.Load()
			if c <= prev || maxConc.CompareAndSwap(prev, c) {
				break
			}
		}
		time.Sleep(35 * time.Millisecond)
		curConc.Add(-1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"id\":\"q1\",\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":2}}\n\ndata: [DONE]\n\n"))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "u1", Realm: "cn", AccessToken: "tok1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "u2", Realm: "cn", AccessToken: "tok2", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	mode := "single_active"
	mc := 1
	qw := 5
	qm := 16
	if _, err := srv.cfg.UpdateSettings(config.SettingsPatch{
		ScheduleMode:            &mode,
		MaxConcurrentPerAccount: &mc,
		QueueWaitSeconds:        &qw,
		QueueMaxSize:            &qm,
	}); err != nil {
		t.Fatal(err)
	}

	codes := make([]int, 5)
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
			req.Header.Set("Authorization", "Bearer "+apiKey)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			codes[idx] = rec.Code
		}(i)
	}
	wg.Wait()

	for i, code := range codes {
		if code != http.StatusOK {
			t.Fatalf("request %d expected 200 (queued), got %d (all=%v)", i, code, codes)
		}
	}
	if maxConc.Load() != 1 {
		t.Fatalf("expected upstream max concurrency == 1, got %d", maxConc.Load())
	}
	logs := srv.snapshotRequests()
	if len(logs) != 5 {
		t.Fatalf("expected 5 request logs, got %d", len(logs))
	}
	hasWait := false
	for _, l := range logs {
		if l.QueueWaitMs > 0 {
			hasWait = true
			break
		}
	}
	if !hasWait {
		t.Fatalf("expected at least one RequestLog with QueueWaitMs > 0, got %+v", logs)
	}
}

func TestChatCompletionsQueueFullReturns429WithRetryAfter(t *testing.T) {
	inUpstream := make(chan struct{}, 1)
	releaseUpstream := make(chan struct{})
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inUpstream <- struct{}{}
		<-releaseUpstream
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"id\":\"qf\",\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":5,\"completion_tokens\":1}}\n\ndata: [DONE]\n\n"))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "u1", Realm: "cn", AccessToken: "tok1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	mode := "single_active"
	mc := 1
	qw := 5
	qm := 1
	if _, err := srv.cfg.UpdateSettings(config.SettingsPatch{
		ScheduleMode:            &mode,
		MaxConcurrentPerAccount: &mc,
		QueueWaitSeconds:        &qw,
		QueueMaxSize:            &qm,
	}); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	// Request 1: occupies upstream slot.
	wg.Add(1)
	go func() {
		defer wg.Done()
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"1"}],"stream":false}`))
		req.Header.Set("Authorization", "Bearer "+apiKey)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
	}()
	select {
	case <-inUpstream:
	case <-time.After(2 * time.Second):
		close(releaseUpstream)
		t.Fatal("request 1 never reached upstream")
	}

	// Request 2: occupies queue slot (queueMaxSize=1).
	wg.Add(1)
	go func() {
		defer wg.Done()
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"2"}],"stream":false}`))
		req.Header.Set("Authorization", "Bearer "+apiKey)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
	}()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		_, queued, _ := srv.pool.QueueStats()
		if queued == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Request 3: queue is full -> must return 429 with Retry-After and rate_limit_exceeded.
	req3 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"3"}],"stream":false}`))
	req3.Header.Set("Authorization", "Bearer "+apiKey)
	rec3 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec3, req3)

	close(releaseUpstream)
	wg.Wait()

	if rec3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on full queue, got %d body=%s", rec3.Code, rec3.Body.String())
	}
	if rec3.Header().Get("Retry-After") == "" {
		t.Fatalf("expected non-empty Retry-After header on 429")
	}
	if !strings.Contains(rec3.Body.String(), "rate_limit_exceeded") {
		t.Fatalf("expected rate_limit_exceeded code in body, got %s", rec3.Body.String())
	}
}

func TestHandleChat6021QueueFullStopsWithoutCooldown(t *testing.T) {
	var calls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":6021,"msg":"queue.full.title"}`))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "q1", Realm: "cn", AccessToken: "t1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "q2", Realm: "cn", AccessToken: "t2", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on 6021 queue full, got %d body=%s", rec.Code, rec.Body.String())
	}
	if calls.Load() != 1 {
		t.Fatalf("must not rotate accounts on 6021 queue full, got %d calls", calls.Load())
	}
	if !strings.Contains(rec.Body.String(), "upstream_busy") {
		t.Fatalf("expected upstream_busy error code, got %s", rec.Body.String())
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on 6021 response")
	}
	for _, v := range srv.pool.Views() {
		if len(v.ModelCooldowns) != 0 {
			t.Fatalf("6021 must not cool down account %s: %+v", v.UID, v.ModelCooldowns)
		}
	}
}

func TestHandleChatAll429CooldownReturnsRetryAfterAndRateLimitCode(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "300")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":429,"msg":"too many requests"}`))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "r1", Realm: "cn", AccessToken: "t1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "r2", Realm: "cn", AccessToken: "t2", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	mode := "round_robin"
	if _, err := srv.cfg.UpdateSettings(config.SettingsPatch{ScheduleMode: &mode}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 when all accounts rate-limited, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "rate_limit_exceeded") {
		t.Fatalf("expected rate_limit_exceeded error code, got %s", rec.Body.String())
	}
	if got := rec.Header().Get("Retry-After"); got != "120" {
		t.Fatalf("expected Retry-After capped at 120s, got %q", got)
	}
}

func TestParseRetryAfterSecondsAndHTTPDate(t *testing.T) {
	if d, ok := parseRetryAfter(""); ok || d != 0 {
		t.Fatalf("empty should return (0, false), got (%v, %v)", d, ok)
	}
	if d, ok := parseRetryAfter("42"); !ok || d != 42*time.Second {
		t.Fatalf("42 should return (42s, true), got (%v, %v)", d, ok)
	}
	if d, ok := parseRetryAfter("9999"); !ok || d != 3600*time.Second {
		t.Fatalf("9999 should cap at 3600s, got (%v, %v)", d, ok)
	}
	future := time.Now().UTC().Add(90 * time.Second).Format(http.TimeFormat)
	if d, ok := parseRetryAfter(future); !ok || d < 85*time.Second || d > 95*time.Second {
		t.Fatalf("HTTP date %q should return ~90s, got (%v, %v)", future, d, ok)
	}
	past := time.Now().UTC().Add(-10 * time.Second).Format(http.TimeFormat)
	if d, ok := parseRetryAfter(past); ok || d != 0 {
		t.Fatalf("past HTTP date should return (0, false), got (%v, %v)", d, ok)
	}
	if d, ok := parseRetryAfter("not-a-date"); ok || d != 0 {
		t.Fatalf("invalid value should return (0, false), got (%v, %v)", d, ok)
	}
}

func TestUpstream6004ResetWallClockPersistsAndEmitsHeaders(t *testing.T) {
	resetTime := time.Now().In(config.Timezone()).Add(6 * time.Hour).Truncate(time.Second)
	resetStr := resetTime.Format("2006-01-02 15:04:05")
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reader io.Reader = r.Body
		if strings.EqualFold(r.Header.Get("Content-Encoding"), "gzip") {
			zr, err := gzip.NewReader(r.Body)
			if err == nil {
				defer zr.Close()
				reader = zr
			}
		}
		var body map[string]any
		_ = json.NewDecoder(reader).Decode(&body)
		if body["model"] == "deepseek-v4.1-flash" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = fmt.Fprintf(w, `{"code":6004,"msg":"您的使用量已超出频率限制，将在 %s UTC+8 重置"}`, resetStr)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"id\":\"1\",\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "c1", Realm: "cn", AccessToken: "t1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d body=%s", rec.Code, rec.Body.String())
	}
	wantEpoch := strconv.FormatInt(resetTime.Unix(), 10)
	if got := rec.Header().Get("X-RateLimit-Reset"); got != wantEpoch {
		t.Fatalf("expected X-RateLimit-Reset=%s, got %q", wantEpoch, got)
	}
	wantISO := resetTime.UTC().Format(time.RFC3339)
	if got := rec.Header().Get("X-RateLimit-Reset-At"); got != wantISO {
		t.Fatalf("expected X-RateLimit-Reset-At=%s, got %q", wantISO, got)
	}
	if !strings.Contains(rec.Body.String(), "resets at "+wantISO) {
		t.Fatalf("expected body to include resets at %s, got %s", wantISO, rec.Body.String())
	}
	if got := rec.Header().Get("Retry-After"); got != "120" {
		t.Fatalf("expected Retry-After capped at 120, got %q", got)
	}

	// Sibling model on the same account should still succeed.
	req2 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"glm-5.3-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req2.Header.Set("Authorization", "Bearer "+apiKey)
	rec2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected sibling model 200, got %d body=%s", rec2.Code, rec2.Body.String())
	}
}

func TestUpstream14003RetryPolicyBodyUsedWhenHeaderMissing(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":14003,"msg":"too many requests","retry_policy":{"retry":true,"retry_after":47}}`))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "s1", Realm: "cn", AccessToken: "t1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d body=%s", rec.Code, rec.Body.String())
	}
	ra, _ := strconv.Atoi(rec.Header().Get("Retry-After"))
	if ra < 45 || ra > 48 {
		t.Fatalf("expected Retry-After ~47s from retry_policy.retry_after, got %q", rec.Header().Get("Retry-After"))
	}
	views := srv.pool.Views()
	if len(views) != 1 || len(views[0].ModelCooldownDetails) != 1 {
		t.Fatalf("expected 1 cooldown detail, got %+v", views)
	}
	if det := views[0].ModelCooldownDetails[0]; det.Code != 14003 || det.IsCap {
		t.Fatalf("expected code=14003 isCap=false, got %+v", det)
	}
}

func TestSwitchCooldownDoesNotMaskReason(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":14003,"msg":"too many requests","retry_policy":{"retry":true,"retry_after":60}}`))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "a1", Realm: "cn", AccessToken: "t1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "a2", Realm: "cn", AccessToken: "t2", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	mode := "single_active"
	cool := 60
	if _, err := srv.cfg.UpdateSettings(config.SettingsPatch{ScheduleMode: &mode, SwitchCooldownSeconds: &cool}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "切号冷却") {
		t.Fatalf("expected switch cooldown reason in error body, got %s", rec.Body.String())
	}
}

func TestNon429DoesNotEmitResetHeader(t *testing.T) {
	resetStr := time.Now().In(config.Timezone()).Add(4 * time.Hour).Format("2006-01-02 15:04:05")
	var calls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = fmt.Fprintf(w, `{"code":6004,"msg":"将在 %s UTC+8 重置"}`, resetStr)
			return
		}
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"upstream down"}`))
	}))
	defer mock.Close()

	srv, apiKey := newChatTestServer(t, mock.URL, []*store.Account{
		{UID: "n1", Realm: "cn", AccessToken: "t1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
		{UID: "n2", Realm: "cn", AccessToken: "t2", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	mode := "round_robin"
	if _, err := srv.cfg.UpdateSettings(config.SettingsPatch{ScheduleMode: &mode}); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}],"stream":false}`))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 from second account, got %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-RateLimit-Reset"); got != "" {
		t.Fatalf("non-429 response must not carry X-RateLimit-Reset, got %q", got)
	}
	if got := rec.Header().Get("X-RateLimit-Reset-At"); got != "" {
		t.Fatalf("non-429 response must not carry X-RateLimit-Reset-At, got %q", got)
	}
	if strings.Contains(rec.Body.String(), "resets at ") {
		t.Fatalf("non-429 body must not include resets at note, got %s", rec.Body.String())
	}
}

func TestAdminClearAccountCooldownEndpoint(t *testing.T) {
	srv, _ := newChatTestServer(t, "http://127.0.0.1:1", []*store.Account{
		{UID: "adm-c1", Realm: "cn", AccessToken: "t1", Enabled: true, ExpiresAt: time.Now().Unix() + 3600, ClientPlatform: "linux"},
	})
	srv.pool.NoteModelCapCooldown("adm-c1", "deepseek-v4.1-flash", time.Now().Unix()+3600, 6004, true, "cap")

	req := httptest.NewRequest(http.MethodPost, "/api/admin/accounts/adm-c1/cooldowns/clear", strings.NewReader(`{"model":"deepseek-v4.1-flash"}`))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: srv.createSession()})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"cleared":1`) {
		t.Fatalf("expected cleared:1, got %s", rec.Body.String())
	}
	if views := srv.pool.Views(); len(views) != 1 || views[0].Status != "ready" {
		t.Fatalf("expected account ready after clear, got %+v", views)
	}
}
