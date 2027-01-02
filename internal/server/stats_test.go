package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestUsageStatsTimeRangesAndCSTBuckets(t *testing.T) {
	// 2026-12-30 14:30:00 CST (+08:00)
	now := time.Date(2026, 12, 30, 14, 30, 0, 0, cnTZ)
	logs := []RequestLog{
		// Today 00:05 CST (still 2026-12-29 16:05 UTC — tests CST day bucketing!)
		{
			Time:             time.Date(2026, 12, 30, 0, 5, 0, 0, cnTZ).Unix(),
			Model:            "deepseek-v4.1-flash",
			UID:              "u1",
			AccountName:      "Alpha",
			Status:           200,
			LatencyMs:        400,
			TTFTMs:           120,
			PromptTokens:     1000,
			CachedTokens:     600,
			CompletionTokens: 100,
			Stream:           true,
		},
		// Yesterday 23:55 CST (must NOT be in "today", must be in yesterday bucket of 7d)
		{
			Time:             time.Date(2026, 12, 29, 23, 55, 0, 0, cnTZ).Unix(),
			Model:            "glm-5.3-flash",
			UID:              "u1",
			AccountName:      "Alpha",
			Status:           200,
			LatencyMs:        800,
			PromptTokens:     200,
			CachedTokens:     800, // Anthropic-style uncached input
			CompletionTokens: 50,
		},
		// 10 days ago (in 30d and all, not in 7d)
		{
			Time:             time.Date(2026, 12, 20, 10, 0, 0, 0, cnTZ).Unix(),
			Model:            "glm-5.3-flash",
			UID:              "u2",
			AccountName:      "Beta",
			Status:           429,
			LatencyMs:        1500,
			PromptTokens:     500,
			CompletionTokens: 0,
			Error:            "rate limited",
		},
	}

	// today: 00:00..14:00 = 15 buckets, granularity hour, 1 request
	todayRes := computeUsageStatsWithFilters(logs, "today", "", "", nil, now)
	if todayRes["granularity"] != "hour" {
		t.Fatalf("today granularity = %v, want hour", todayRes["granularity"])
	}
	todaySeries := todayRes["series"].([]timeSeriesBucket)
	if len(todaySeries) != 15 {
		t.Fatalf("today series len = %d, want 15", len(todaySeries))
	}
	if todaySeries[0].Requests != 1 || todaySeries[0].Label != "00:00" {
		t.Fatalf("today bucket[0] unexpected: %+v", todaySeries[0])
	}
	if sum := todayRes["summary"].(usageBucket); sum.Requests != 1 {
		t.Fatalf("today summary requests = %d, want 1", sum.Requests)
	}

	// 24h: 24 hourly buckets
	h24Res := computeUsageStatsWithFilters(logs, "24h", "", "", nil, now)
	if len(h24Res["series"].([]timeSeriesBucket)) != 24 {
		t.Fatalf("24h series len = %d, want 24", len(h24Res["series"].([]timeSeriesBucket)))
	}

	// 7d: 7 daily buckets aligned to CST midnight
	d7Res := computeUsageStatsWithFilters(logs, "7d", "", "", nil, now)
	if d7Res["granularity"] != "day" {
		t.Fatalf("7d granularity = %v, want day", d7Res["granularity"])
	}
	d7Series := d7Res["series"].([]timeSeriesBucket)
	if len(d7Series) != 7 {
		t.Fatalf("7d series len = %d, want 7", len(d7Series))
	}
	if d7Series[5].Label != "12-29" || d7Series[5].Requests != 1 {
		t.Fatalf("7d bucket[5] = %+v, want 12-29 req=1", d7Series[5])
	}
	if d7Series[6].Label != "12-30" || d7Series[6].Requests != 1 {
		t.Fatalf("7d bucket[6] = %+v, want 12-30 req=1", d7Series[6])
	}

	// 30d: 30 daily buckets, includes all 3 logs
	d30Res := computeUsageStatsWithFilters(logs, "30d", "", "", nil, now)
	if len(d30Res["series"].([]timeSeriesBucket)) != 30 {
		t.Fatalf("30d series len = %d, want 30", len(d30Res["series"].([]timeSeriesBucket)))
	}
	if sum := d30Res["summary"].(usageBucket); sum.Requests != 3 {
		t.Fatalf("30d summary requests = %d, want 3", sum.Requests)
	}

	// all: day buckets from 2026-12-20 to 2026-12-30 = 11 days
	allRes := computeUsageStatsWithFilters(logs, "all", "", "", nil, now)
	if allRes["granularity"] != "day" {
		t.Fatalf("all granularity = %v, want day", allRes["granularity"])
	}
	allSeries := allRes["series"].([]timeSeriesBucket)
	if len(allSeries) != 11 || allSeries[0].Label != "12-20" || allSeries[10].Label != "12-30" {
		t.Fatalf("all series unexpected: len=%d first=%s last=%s", len(allSeries), allSeries[0].Label, allSeries[len(allSeries)-1].Label)
	}
}

func TestUsageStatsCrossFiltersPercentilesAndStatus(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, cnTZ)
	poolNames := map[string]string{
		"u1": "Alpha Renamed",
		"u3": "Idle Account",
	}
	logs := []RequestLog{
		{Time: now.Add(-10 * time.Minute).Unix(), Model: "m-a", UID: "u1", AccountName: "Alpha Old", Status: 200, LatencyMs: 100, PromptTokens: 1000, CachedTokens: 400, CompletionTokens: 100},
		{Time: now.Add(-20 * time.Minute).Unix(), Model: "m-a", UID: "u1", AccountName: "Alpha Old", Status: 200, LatencyMs: 200, PromptTokens: 200, CachedTokens: 800, CompletionTokens: 50},
		{Time: now.Add(-30 * time.Minute).Unix(), Model: "m-b", UID: "u1", AccountName: "Alpha Old", Status: 429, LatencyMs: 300, PromptTokens: 100, CompletionTokens: 10, Error: "429"},
		{Time: now.Add(-40 * time.Minute).Unix(), Model: "m-b", UID: "u2", AccountName: "Beta", Status: 503, LatencyMs: 1000, PromptTokens: 500, CompletionTokens: 0, Error: "503"},
	}

	// Filter to u1 & m-a only, while ensuring filter options still include u2, u3 and m-b.
	res := computeUsageStatsWithFilters(logs, "24h", "u1", "m-a", poolNames, now)
	sum := res["summary"].(usageBucket)
	if sum.Requests != 2 || sum.OK != 2 || sum.Errors != 0 {
		t.Fatalf("filtered summary = %+v", sum)
	}
	// OpenAI log: 1000 - 400 = 600; Anthropic log: 200 (since cached > prompt) => 800
	if sum.UncachedInputTokens != 800 {
		t.Fatalf("UncachedInputTokens = %d, want 800", sum.UncachedInputTokens)
	}
	if sum.P50LatencyMs != 100 || sum.P95LatencyMs != 200 || sum.MaxLatencyMs != 200 {
		t.Fatalf("percentiles unexpected: p50=%d p95=%d max=%d", sum.P50LatencyMs, sum.P95LatencyMs, sum.MaxLatencyMs)
	}
	accs := res["byAccount"].([]accountUsageRow)
	if len(accs) != 1 || accs[0].Name != "Alpha Renamed" || accs[0].TopModel != "m-a" {
		t.Fatalf("byAccount unexpected: %+v", accs)
	}
	filters := res["filters"].(map[string]any)
	fAccs := filters["accounts"].([]filterAccountOption)
	fMods := filters["models"].([]filterModelOption)
	if len(fAccs) != 3 {
		t.Fatalf("filter accounts len = %d, want 3 (u1,u2,u3)", len(fAccs))
	}
	if len(fMods) != 2 {
		t.Fatalf("filter models len = %d, want 2 (m-a,m-b)", len(fMods))
	}

	// Unfiltered status breakdown: 200 first (50%), then 429 and 503 (25% each)
	allRes := computeUsageStatsWithFilters(logs, "24h", "", "", poolNames, now)
	statuses := allRes["byStatus"].([]statusUsageRow)
	if len(statuses) != 3 || statuses[0].Status != 200 || statuses[0].Share != 50 {
		t.Fatalf("byStatus unexpected: %+v", statuses)
	}
	allSum := allRes["summary"].(usageBucket)
	if allSum.P50LatencyMs != 200 || allSum.P95LatencyMs != 1000 {
		t.Fatalf("all percentiles unexpected: p50=%d p95=%d", allSum.P50LatencyMs, allSum.P95LatencyMs)
	}
}

func TestHandleUsageStatsEmptyAndNilPool(t *testing.T) {
	srv := New(nil, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/admin/stats?range=all&uid=missing&model=none", nil)
	rec := httptest.NewRecorder()
	srv.handleUsageStats(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var out struct {
		Range       string             `json:"range"`
		Granularity string             `json:"granularity"`
		Series      []timeSeriesBucket `json:"series"`
		ByStatus    []statusUsageRow   `json:"byStatus"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out.Range != "all" || out.Granularity != "day" || len(out.Series) != 7 {
		t.Fatalf("unexpected empty response: %+v", out)
	}
	if out.ByStatus == nil {
		t.Fatalf("byStatus should be empty slice, not nil")
	}
}

func TestExtractUsageAndStatsCredits(t *testing.T) {
	var u1 usageStats
	extractUsage(map[string]any{
		"prompt_tokens":     float64(100),
		"completion_tokens": float64(50),
		"credit":            float64(0.125),
	}, &u1)
	if !u1.HasCredits || u1.Credits != 0.125 {
		t.Fatalf("unexpected credits from float: %+v", u1)
	}

	var u2 usageStats
	extractUsage(map[string]any{
		"prompt_tokens":     float64(80),
		"completion_tokens": float64(20),
		"credit_cost":       "0.25",
	}, &u2)
	if !u2.HasCredits || u2.Credits != 0.25 {
		t.Fatalf("unexpected credits from string: %+v", u2)
	}

	now := time.Date(2026, 12, 30, 14, 30, 0, 0, cnTZ)
	logs := []RequestLog{
		{Time: now.Unix(), Model: "m1", UID: "u1", Status: 200, PromptTokens: 100, CompletionTokens: 50, Credits: 0.125},
		{Time: now.Unix(), Model: "m1", UID: "u1", Status: 200, PromptTokens: 80, CompletionTokens: 20, Credits: 0.25},
		{Time: now.Unix(), Model: "m2", UID: "u2", Status: 200, PromptTokens: 40, CompletionTokens: 10},
	}
	res := computeUsageStatsWithFilters(logs, "today", "", "", nil, now)
	sum := res["summary"].(usageBucket)
	if sum.Credits != 0.375 || sum.CreditRequests != 2 {
		t.Fatalf("unexpected summary credits: credits=%v creditRequests=%d", sum.Credits, sum.CreditRequests)
	}
	models := res["byModel"].([]modelUsageRow)
	if len(models) != 2 || models[0].Model != "m1" || models[0].Credits != 0.375 || models[0].CreditRequests != 2 {
		t.Fatalf("unexpected model credits: %+v", models)
	}
	series := res["series"].([]timeSeriesBucket)
	last := series[len(series)-1]
	if last.Credits != 0.375 {
		t.Fatalf("unexpected series bucket credits: %v", last.Credits)
	}
}

// A stream may deliver usage more than once: an early partial chunk and a
// trailing aggregated tail. The larger (final) credit value must win, and a
// zero/absent credit on a later chunk must never clear an already captured one.
func TestExtractUsageCreditsKeepMaxAcrossChunks(t *testing.T) {
	var u usageStats
	extractUsage(map[string]any{"prompt_tokens": float64(10), "credit": float64(0.4)}, &u)
	extractUsage(map[string]any{"prompt_tokens": float64(120), "completion_tokens": float64(80)}, &u)
	if !u.HasCredits || u.Credits != 0.4 {
		t.Fatalf("later usage chunk without credit must not clear captured credits: %+v", u)
	}
	extractUsage(map[string]any{"prompt_tokens": float64(120), "completion_tokens": float64(80), "credit": float64(0.9)}, &u)
	if u.Credits != 0.9 {
		t.Fatalf("expected trailing aggregate credit to win, got %+v", u)
	}
	extractUsage(map[string]any{"credit": float64(0.3)}, &u)
	if u.Credits != 0.9 {
		t.Fatalf("a later partial value must not overwrite the final credit: %+v", u)
	}
	// Legacy key variants still work.
	var v usageStats
	extractUsage(map[string]any{"used_credits": "1.5"}, &v)
	if !v.HasCredits || v.Credits != 1.5 {
		t.Fatalf("unexpected used_credits parsing: %+v", v)
	}
}
