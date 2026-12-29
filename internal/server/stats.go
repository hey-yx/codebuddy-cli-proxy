package server

import (
	"math"
	"net/http"
	"sort"
	"strings"
	"time"
)

type usageBucket struct {
	Requests            int     `json:"requests"`
	OK                  int     `json:"ok"`
	Errors              int     `json:"errors"`
	SuccessRate         float64 `json:"successRate"`
	PromptTokens        int     `json:"promptTokens"`
	CompletionTokens    int     `json:"completionTokens"`
	ReasoningTokens     int     `json:"reasoningTokens"`
	CachedTokens        int     `json:"cachedTokens"`
	CacheCreationTokens int     `json:"cacheCreationTokens"`
	TotalTokens         int     `json:"totalTokens"`
	CacheHitRate        float64 `json:"cacheHitRate"`
	AvgLatencyMs        int64   `json:"avgLatencyMs"`
	AvgTTFTMs           int64   `json:"avgTtftMs"`
	QueuedRequests      int     `json:"queuedRequests,omitempty"`
	AvgQueueWaitMs      int64   `json:"avgQueueWaitMs,omitempty"`
	StreamRequests      int     `json:"streamRequests"`

	latencySum   int64
	queueWaitSum int64
	ttftSum      int64
	ttftCount    int64
}

type modelUsageRow struct {
	Model string `json:"model"`
	usageBucket
}

type accountUsageRow struct {
	UID  string `json:"uid"`
	Name string `json:"name"`
	usageBucket
}

type hourlyUsageRow struct {
	Hour             int64   `json:"hour"`
	Label            string  `json:"label"`
	Requests         int     `json:"requests"`
	Errors           int     `json:"errors"`
	PromptTokens     int     `json:"promptTokens"`
	CachedTokens     int     `json:"cachedTokens"`
	CompletionTokens int     `json:"completionTokens"`
	CacheHitRate     float64 `json:"cacheHitRate"`
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func calcCacheHitRate(promptTokens, cachedTokens, cacheCreationTokens int) float64 {
	if cachedTokens <= 0 {
		return 0
	}
	denom := promptTokens + cacheCreationTokens
	// Anthropic-style payloads report uncached input separately from cache_read_input_tokens.
	if cachedTokens > promptTokens {
		denom = promptTokens + cachedTokens + cacheCreationTokens
	}
	if denom <= 0 {
		return 0
	}
	rate := float64(cachedTokens) * 100 / float64(denom)
	if rate > 100 {
		return 100
	}
	return round1(rate)
}

func (b *usageBucket) add(l RequestLog) {
	b.Requests++
	isErr := l.Status >= 400 || l.Error != ""
	if isErr {
		b.Errors++
	} else {
		b.OK++
	}
	b.PromptTokens += l.PromptTokens
	b.CompletionTokens += l.CompletionTokens
	b.ReasoningTokens += l.ReasoningTokens
	b.CachedTokens += l.CachedTokens
	b.CacheCreationTokens += l.CacheCreationTokens
	if l.Stream {
		b.StreamRequests++
	}
	if l.LatencyMs > 0 {
		b.latencySum += l.LatencyMs
	}
	if l.QueueWaitMs > 0 {
		b.QueuedRequests++
		b.queueWaitSum += l.QueueWaitMs
	}
	if l.TTFTMs > 0 {
		b.ttftSum += l.TTFTMs
		b.ttftCount++
	}
}

func (b *usageBucket) finalize() {
	if b.Requests > 0 {
		b.SuccessRate = round1(float64(b.OK) * 100 / float64(b.Requests))
		b.AvgLatencyMs = b.latencySum / int64(b.Requests)
	}
	if b.ttftCount > 0 {
		b.AvgTTFTMs = b.ttftSum / b.ttftCount
	}
	if b.QueuedRequests > 0 {
		b.AvgQueueWaitMs = b.queueWaitSum / int64(b.QueuedRequests)
	}
	b.TotalTokens = b.PromptTokens + b.CompletionTokens
	b.CacheHitRate = calcCacheHitRate(b.PromptTokens, b.CachedTokens, b.CacheCreationTokens)
}

// cnTZ anchors "today" and hourly labels to China time regardless of server TZ (docker is usually UTC).
var cnTZ = time.FixedZone("CST", 8*3600)

func computeUsageStats(logs []RequestLog, rangeKey string, now time.Time) map[string]any {
	now = now.In(cnTZ)
	rKey := strings.ToLower(strings.TrimSpace(rangeKey))
	var cutoff int64
	switch rKey {
	case "today":
		cutoff = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, cnTZ).Unix()
	case "7d":
		cutoff = now.Add(-7 * 24 * time.Hour).Unix()
	case "all":
		cutoff = 0
	default:
		rKey = "24h"
		cutoff = now.Add(-24 * time.Hour).Unix()
	}

	var summary usageBucket
	byModel := make(map[string]*modelUsageRow)
	byAccount := make(map[string]*accountUsageRow)

	// Build 24 hourly buckets anchored at the current hour for trend visualization.
	endHour := now.Truncate(time.Hour)
	hourly := make([]hourlyUsageRow, 24)
	hourIdx := make(map[int64]int, 24)
	for i := 0; i < 24; i++ {
		t := endHour.Add(time.Duration(i-23) * time.Hour)
		ts := t.Unix()
		hourly[i] = hourlyUsageRow{
			Hour:  ts,
			Label: t.Format("15:04"),
		}
		hourIdx[ts] = i
	}

	for _, l := range logs {
		if cutoff > 0 && l.Time < cutoff {
			continue
		}
		summary.add(l)

		mKey := l.Model
		if mKey == "" {
			mKey = "unknown"
		}
		mr := byModel[mKey]
		if mr == nil {
			mr = &modelUsageRow{Model: mKey}
			byModel[mKey] = mr
		}
		mr.add(l)

		aKey := l.UID
		if aKey == "" {
			aKey = "unassigned"
		}
		ar := byAccount[aKey]
		if ar == nil {
			name := l.AccountName
			if name == "" {
				if len(aKey) > 10 {
					name = aKey[:8]
				} else {
					name = aKey
				}
			}
			ar = &accountUsageRow{UID: aKey, Name: name}
			byAccount[aKey] = ar
		}
		ar.add(l)

		hStart := time.Unix(l.Time, 0).Truncate(time.Hour).Unix()
		if idx, ok := hourIdx[hStart]; ok {
			hourly[idx].Requests++
			if l.Status >= 400 || l.Error != "" {
				hourly[idx].Errors++
			}
			hourly[idx].PromptTokens += l.PromptTokens
			hourly[idx].CachedTokens += l.CachedTokens
			hourly[idx].CompletionTokens += l.CompletionTokens
		}
	}

	summary.finalize()

	models := make([]modelUsageRow, 0, len(byModel))
	for _, m := range byModel {
		m.finalize()
		models = append(models, *m)
	}
	sort.Slice(models, func(i, j int) bool {
		if models[i].TotalTokens != models[j].TotalTokens {
			return models[i].TotalTokens > models[j].TotalTokens
		}
		return models[i].Requests > models[j].Requests
	})

	accounts := make([]accountUsageRow, 0, len(byAccount))
	for _, a := range byAccount {
		a.finalize()
		accounts = append(accounts, *a)
	}
	sort.Slice(accounts, func(i, j int) bool {
		if accounts[i].Requests != accounts[j].Requests {
			return accounts[i].Requests > accounts[j].Requests
		}
		return accounts[i].TotalTokens > accounts[j].TotalTokens
	})

	for i := range hourly {
		hourly[i].CacheHitRate = calcCacheHitRate(hourly[i].PromptTokens, hourly[i].CachedTokens, 0)
	}

	return map[string]any{
		"range":        rKey,
		"retainedLogs": len(logs),
		"summary":      summary,
		"byModel":      models,
		"byAccount":    accounts,
		"hourly":       hourly,
	}
}

func (s *Server) handleUsageStats(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rangeKey := q.Get("range")
	uid := strings.TrimSpace(q.Get("uid"))
	logs := s.snapshotRequests()
	if uid != "" {
		filtered := make([]RequestLog, 0, len(logs))
		for _, l := range logs {
			if l.UID == uid {
				filtered = append(filtered, l)
			}
		}
		logs = filtered
	}
	stats := computeUsageStats(logs, rangeKey, time.Now())
	writeJSON(w, http.StatusOK, stats)
}
