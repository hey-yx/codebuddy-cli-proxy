package server

import (
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"workbuddy2api-pure/internal/config"
)

type usageBucket struct {
	Requests            int     `json:"requests"`
	OK                  int     `json:"ok"`
	Errors              int     `json:"errors"`
	SuccessRate         float64 `json:"successRate"`
	PromptTokens        int     `json:"promptTokens"`
	UncachedInputTokens int     `json:"uncachedInputTokens"`
	CompletionTokens    int     `json:"completionTokens"`
	ReasoningTokens     int     `json:"reasoningTokens"`
	CachedTokens        int     `json:"cachedTokens"`
	CacheCreationTokens int     `json:"cacheCreationTokens"`
	TotalTokens         int     `json:"totalTokens"`
	CacheHitRate        float64 `json:"cacheHitRate"`
	Credits             float64 `json:"credits,omitempty"`
	CreditRequests      int     `json:"creditRequests,omitempty"`
	AvgLatencyMs        int64   `json:"avgLatencyMs"`
	P50LatencyMs        int64   `json:"p50LatencyMs"`
	P95LatencyMs        int64   `json:"p95LatencyMs"`
	MaxLatencyMs        int64   `json:"maxLatencyMs"`
	AvgTTFTMs           int64   `json:"avgTtftMs"`
	QueuedRequests      int     `json:"queuedRequests,omitempty"`
	AvgQueueWaitMs      int64   `json:"avgQueueWaitMs,omitempty"`
	StreamRequests      int     `json:"streamRequests"`

	latencySum   int64
	latencies    []int64
	queueWaitSum int64
	ttftSum      int64
	ttftCount    int64
}

type modelUsageRow struct {
	Model string `json:"model"`
	usageBucket
}

type accountUsageRow struct {
	UID          string `json:"uid"`
	Name         string `json:"name"`
	TopModel     string `json:"topModel,omitempty"`
	LastActiveAt int64  `json:"lastActiveAt,omitempty"`
	usageBucket

	modelTokens map[string]int
	modelReqs   map[string]int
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
	Credits          float64 `json:"credits,omitempty"`
}

type timeSeriesBucket struct {
	Timestamp           int64   `json:"timestamp"`
	Label               string  `json:"label"`
	FullLabel           string  `json:"fullLabel"`
	Requests            int     `json:"requests"`
	OK                  int     `json:"ok"`
	Errors              int     `json:"errors"`
	PromptTokens        int     `json:"promptTokens"`
	UncachedInputTokens int     `json:"uncachedInputTokens"`
	CachedTokens        int     `json:"cachedTokens"`
	CacheCreationTokens int     `json:"cacheCreationTokens"`
	CompletionTokens    int     `json:"completionTokens"`
	ReasoningTokens     int     `json:"reasoningTokens"`
	TotalTokens         int     `json:"totalTokens"`
	CacheHitRate        float64 `json:"cacheHitRate"`
	Credits             float64 `json:"credits,omitempty"`
	AvgLatencyMs        int64   `json:"avgLatencyMs"`
	P50LatencyMs        int64   `json:"p50LatencyMs"`
	P95LatencyMs        int64   `json:"p95LatencyMs"`
	AvgTTFTMs           int64   `json:"avgTtftMs"`

	latencySum int64
	latencies  []int64
	ttftSum    int64
	ttftCount  int64
}

type statusUsageRow struct {
	Status   int     `json:"status"`
	Requests int     `json:"requests"`
	Share    float64 `json:"share"`
}

type filterAccountOption struct {
	UID         string `json:"uid"`
	Name        string `json:"name"`
	Requests    int    `json:"requests"`
	TotalTokens int    `json:"totalTokens"`
}

type filterModelOption struct {
	Model       string `json:"model"`
	Requests    int    `json:"requests"`
	TotalTokens int    `json:"totalTokens"`
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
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

func uncachedInputForLog(l RequestLog) int {
	if l.CachedTokens > 0 && l.CachedTokens <= l.PromptTokens {
		return l.PromptTokens - l.CachedTokens
	}
	return l.PromptTokens
}

func percentileNearestRank(sorted []int64, p float64) int64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[n-1]
	}
	idx := int(math.Ceil(p/100*float64(n))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	return sorted[idx]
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
	b.UncachedInputTokens += uncachedInputForLog(l)
	b.CompletionTokens += l.CompletionTokens
	b.ReasoningTokens += l.ReasoningTokens
	b.CachedTokens += l.CachedTokens
	b.CacheCreationTokens += l.CacheCreationTokens
	if l.Credits > 0 {
		b.Credits += l.Credits
		b.CreditRequests++
	}
	if l.Stream {
		b.StreamRequests++
	}
	if l.LatencyMs > 0 {
		b.latencySum += l.LatencyMs
		b.latencies = append(b.latencies, l.LatencyMs)
		if l.LatencyMs > b.MaxLatencyMs {
			b.MaxLatencyMs = l.LatencyMs
		}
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
	if len(b.latencies) > 0 {
		sort.Slice(b.latencies, func(i, j int) bool { return b.latencies[i] < b.latencies[j] })
		b.P50LatencyMs = percentileNearestRank(b.latencies, 50)
		b.P95LatencyMs = percentileNearestRank(b.latencies, 95)
		b.latencies = nil
	}
	if b.ttftCount > 0 {
		b.AvgTTFTMs = b.ttftSum / b.ttftCount
	}
	if b.QueuedRequests > 0 {
		b.AvgQueueWaitMs = b.queueWaitSum / int64(b.QueuedRequests)
	}
	b.TotalTokens = b.PromptTokens + b.CompletionTokens
	b.CacheHitRate = calcCacheHitRate(b.PromptTokens, b.CachedTokens, b.CacheCreationTokens)
	if b.Credits > 0 {
		b.Credits = round4(b.Credits)
	}
}

func (a *accountUsageRow) trackModel(modelKey string, l RequestLog) {
	if a.modelTokens == nil {
		a.modelTokens = make(map[string]int)
		a.modelReqs = make(map[string]int)
	}
	a.modelTokens[modelKey] += l.PromptTokens + l.CompletionTokens
	a.modelReqs[modelKey]++
	if l.Time > a.LastActiveAt {
		a.LastActiveAt = l.Time
	}
}

func (a *accountUsageRow) finalizeAccount() {
	a.finalize()
	bestModel := ""
	bestTok := -1
	bestReq := -1
	for m, tok := range a.modelTokens {
		req := a.modelReqs[m]
		if tok > bestTok || (tok == bestTok && req > bestReq) || (tok == bestTok && req == bestReq && m < bestModel) {
			bestModel = m
			bestTok = tok
			bestReq = req
		}
	}
	a.TopModel = bestModel
	a.modelTokens = nil
	a.modelReqs = nil
}

func (s *timeSeriesBucket) add(l RequestLog) {
	s.Requests++
	if l.Status >= 400 || l.Error != "" {
		s.Errors++
	} else {
		s.OK++
	}
	s.PromptTokens += l.PromptTokens
	s.UncachedInputTokens += uncachedInputForLog(l)
	s.CachedTokens += l.CachedTokens
	s.CacheCreationTokens += l.CacheCreationTokens
	s.CompletionTokens += l.CompletionTokens
	s.ReasoningTokens += l.ReasoningTokens
	if l.Credits > 0 {
		s.Credits += l.Credits
	}
	if l.LatencyMs > 0 {
		s.latencySum += l.LatencyMs
		s.latencies = append(s.latencies, l.LatencyMs)
	}
	if l.TTFTMs > 0 {
		s.ttftSum += l.TTFTMs
		s.ttftCount++
	}
}

func (s *timeSeriesBucket) finalize() {
	s.TotalTokens = s.PromptTokens + s.CompletionTokens
	s.CacheHitRate = calcCacheHitRate(s.PromptTokens, s.CachedTokens, s.CacheCreationTokens)
	if s.Credits > 0 {
		s.Credits = round4(s.Credits)
	}
	if s.Requests > 0 {
		s.AvgLatencyMs = s.latencySum / int64(s.Requests)
	}
	if len(s.latencies) > 0 {
		sort.Slice(s.latencies, func(i, j int) bool { return s.latencies[i] < s.latencies[j] })
		s.P50LatencyMs = percentileNearestRank(s.latencies, 50)
		s.P95LatencyMs = percentileNearestRank(s.latencies, 95)
		s.latencies = nil
	}
	if s.ttftCount > 0 {
		s.AvgTTFTMs = s.ttftSum / s.ttftCount
	}
}

// cnTZ anchors "today" and hourly/daily labels to the configured timezone (WBP_TZ / legacy CCP_TZ / TZ, default UTC+8).
var cnTZ = config.Timezone()

func startOfCNDay(t time.Time) time.Time {
	lt := t.In(cnTZ)
	return time.Date(lt.Year(), lt.Month(), lt.Day(), 0, 0, 0, 0, cnTZ)
}

func startOfCNHour(t time.Time) time.Time {
	lt := t.In(cnTZ)
	return time.Date(lt.Year(), lt.Month(), lt.Day(), lt.Hour(), 0, 0, 0, cnTZ)
}

func resolveAccountName(uid, logName string, poolNames map[string]string) string {
	if poolNames != nil {
		if pn := strings.TrimSpace(poolNames[uid]); pn != "" {
			return pn
		}
	}
	if ln := strings.TrimSpace(logName); ln != "" {
		return ln
	}
	if len(uid) > 10 {
		return uid[:8]
	}
	return uid
}

func buildSeriesBuckets(rKey string, filtered []RequestLog, now time.Time) (string, []timeSeriesBucket, map[int64]int) {
	endHour := startOfCNHour(now)
	todayStart := startOfCNDay(now)

	var granularity string
	var series []timeSeriesBucket
	idxMap := make(map[int64]int)

	makeHourBuckets := func(start, end time.Time) {
		granularity = "hour"
		for t := start; !t.After(end); t = t.Add(time.Hour) {
			ts := t.Unix()
			idxMap[ts] = len(series)
			series = append(series, timeSeriesBucket{
				Timestamp: ts,
				Label:     t.Format("15:04"),
				FullLabel: t.Format("01-02 15:04"),
			})
		}
	}

	makeDayBuckets := func(start, end time.Time) {
		granularity = "day"
		for t := start; !t.After(end); t = t.AddDate(0, 0, 1) {
			ts := t.Unix()
			idxMap[ts] = len(series)
			series = append(series, timeSeriesBucket{
				Timestamp: ts,
				Label:     t.Format("01-02"),
				FullLabel: t.Format("2006-01-02"),
			})
		}
	}

	switch rKey {
	case "today":
		makeHourBuckets(todayStart, endHour)
	case "7d":
		makeDayBuckets(todayStart.AddDate(0, 0, -6), todayStart)
	case "30d":
		makeDayBuckets(todayStart.AddDate(0, 0, -29), todayStart)
	case "all":
		if len(filtered) == 0 {
			makeDayBuckets(todayStart.AddDate(0, 0, -6), todayStart)
			break
		}
		minTS := filtered[0].Time
		maxTS := filtered[0].Time
		for _, l := range filtered[1:] {
			if l.Time < minTS {
				minTS = l.Time
			}
			if l.Time > maxTS {
				maxTS = l.Time
			}
		}
		if maxTS-minTS <= 48*3600 {
			minHour := startOfCNHour(time.Unix(minTS, 0))
			if endHour.Sub(minHour) < 23*time.Hour {
				minHour = endHour.Add(-23 * time.Hour)
			}
			if endHour.Sub(minHour) > 47*time.Hour {
				minHour = endHour.Add(-47 * time.Hour)
			}
			makeHourBuckets(minHour, endHour)
		} else {
			minDay := startOfCNDay(time.Unix(minTS, 0))
			maxDay := todayStart
			earliestAllowed := todayStart.AddDate(0, 0, -89)
			if minDay.Before(earliestAllowed) {
				minDay = earliestAllowed
			}
			makeDayBuckets(minDay, maxDay)
		}
	default: // "24h"
		makeHourBuckets(endHour.Add(-23*time.Hour), endHour)
	}

	return granularity, series, idxMap
}

func computeUsageStats(logs []RequestLog, rangeKey string, now time.Time) map[string]any {
	return computeUsageStatsWithFilters(logs, rangeKey, "", "", nil, now)
}

func computeUsageStatsWithFilters(logs []RequestLog, rangeKey, uidFilter, modelFilter string, poolNames map[string]string, now time.Time) map[string]any {
	now = now.In(cnTZ)
	rKey := strings.ToLower(strings.TrimSpace(rangeKey))
	uidFilter = strings.TrimSpace(uidFilter)
	modelFilter = strings.TrimSpace(modelFilter)

	todayStart := startOfCNDay(now)
	var cutoff int64
	switch rKey {
	case "today":
		cutoff = todayStart.Unix()
	case "7d":
		cutoff = todayStart.AddDate(0, 0, -6).Unix()
	case "30d":
		cutoff = todayStart.AddDate(0, 0, -29).Unix()
	case "all":
		cutoff = 0
	default:
		rKey = "24h"
		cutoff = now.Add(-24 * time.Hour).Unix()
	}

	// Filter options are gathered before applying uid/model filters so users can switch directly.
	filterAccMap := make(map[string]*filterAccountOption)
	filterModMap := make(map[string]*filterModelOption)
	for uid := range poolNames {
		if strings.TrimSpace(uid) == "" {
			continue
		}
		filterAccMap[uid] = &filterAccountOption{
			UID:  uid,
			Name: resolveAccountName(uid, "", poolNames),
		}
	}

	rangeFiltered := make([]RequestLog, 0, len(logs))
	for _, l := range logs {
		if cutoff > 0 && l.Time < cutoff {
			continue
		}
		mKey := l.Model
		if mKey == "" {
			mKey = "unknown"
		}
		aKey := l.UID
		if aKey == "" {
			aKey = "unassigned"
		}
		tok := l.PromptTokens + l.CompletionTokens

		fa := filterAccMap[aKey]
		if fa == nil {
			fa = &filterAccountOption{
				UID:  aKey,
				Name: resolveAccountName(aKey, l.AccountName, poolNames),
			}
			filterAccMap[aKey] = fa
		} else if fa.Name == aKey || len(aKey) > 10 && fa.Name == aKey[:8] {
			fa.Name = resolveAccountName(aKey, l.AccountName, poolNames)
		}
		fa.Requests++
		fa.TotalTokens += tok

		fm := filterModMap[mKey]
		if fm == nil {
			fm = &filterModelOption{Model: mKey}
			filterModMap[mKey] = fm
		}
		fm.Requests++
		fm.TotalTokens += tok

		if uidFilter != "" && aKey != uidFilter {
			continue
		}
		if modelFilter != "" && mKey != modelFilter {
			continue
		}
		rangeFiltered = append(rangeFiltered, l)
	}

	var summary usageBucket
	byModel := make(map[string]*modelUsageRow)
	byAccount := make(map[string]*accountUsageRow)
	byStatusMap := make(map[int]int)

	// Keep the legacy 24-hour buckets for backward compatibility with existing callers/drawer.
	endHour := startOfCNHour(now)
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

	granularity, series, seriesIdx := buildSeriesBuckets(rKey, rangeFiltered, now)

	for _, l := range rangeFiltered {
		summary.add(l)
		byStatusMap[l.Status]++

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
			ar = &accountUsageRow{
				UID:  aKey,
				Name: resolveAccountName(aKey, l.AccountName, poolNames),
			}
			byAccount[aKey] = ar
		}
		ar.add(l)
		ar.trackModel(mKey, l)

		hStart := startOfCNHour(time.Unix(l.Time, 0)).Unix()
		if idx, ok := hourIdx[hStart]; ok {
			hourly[idx].Requests++
			if l.Status >= 400 || l.Error != "" {
				hourly[idx].Errors++
			}
			hourly[idx].PromptTokens += l.PromptTokens
			hourly[idx].CachedTokens += l.CachedTokens
			hourly[idx].CompletionTokens += l.CompletionTokens
			if l.Credits > 0 {
				hourly[idx].Credits = round4(hourly[idx].Credits + l.Credits)
			}
		}

		var sKey int64
		if granularity == "day" {
			sKey = startOfCNDay(time.Unix(l.Time, 0)).Unix()
		} else {
			sKey = hStart
		}
		if idx, ok := seriesIdx[sKey]; ok {
			series[idx].add(l)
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
		a.finalizeAccount()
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
	for i := range series {
		series[i].finalize()
	}

	statuses := make([]statusUsageRow, 0, len(byStatusMap))
	for code, cnt := range byStatusMap {
		var share float64
		if summary.Requests > 0 {
			share = round1(float64(cnt) * 100 / float64(summary.Requests))
		}
		statuses = append(statuses, statusUsageRow{
			Status:   code,
			Requests: cnt,
			Share:    share,
		})
	}
	sort.Slice(statuses, func(i, j int) bool {
		if statuses[i].Status == 200 && statuses[j].Status != 200 {
			return true
		}
		if statuses[j].Status == 200 && statuses[i].Status != 200 {
			return false
		}
		if statuses[i].Requests != statuses[j].Requests {
			return statuses[i].Requests > statuses[j].Requests
		}
		return statuses[i].Status < statuses[j].Status
	})

	filterAccounts := make([]filterAccountOption, 0, len(filterAccMap))
	for _, fa := range filterAccMap {
		filterAccounts = append(filterAccounts, *fa)
	}
	sort.Slice(filterAccounts, func(i, j int) bool {
		if filterAccounts[i].TotalTokens != filterAccounts[j].TotalTokens {
			return filterAccounts[i].TotalTokens > filterAccounts[j].TotalTokens
		}
		if filterAccounts[i].Requests != filterAccounts[j].Requests {
			return filterAccounts[i].Requests > filterAccounts[j].Requests
		}
		return filterAccounts[i].Name < filterAccounts[j].Name
	})

	filterModels := make([]filterModelOption, 0, len(filterModMap))
	for _, fm := range filterModMap {
		filterModels = append(filterModels, *fm)
	}
	sort.Slice(filterModels, func(i, j int) bool {
		if filterModels[i].TotalTokens != filterModels[j].TotalTokens {
			return filterModels[i].TotalTokens > filterModels[j].TotalTokens
		}
		if filterModels[i].Requests != filterModels[j].Requests {
			return filterModels[i].Requests > filterModels[j].Requests
		}
		return filterModels[i].Model < filterModels[j].Model
	})

	return map[string]any{
		"range":         rKey,
		"uid":           uidFilter,
		"model":         modelFilter,
		"retainedLogs":  len(logs),
		"totalPoolLogs": len(logs),
		"granularity":   granularity,
		"summary":       summary,
		"byModel":       models,
		"byAccount":     accounts,
		"hourly":        hourly,
		"series":        series,
		"byStatus":      statuses,
		"filters": map[string]any{
			"accounts": filterAccounts,
			"models":   filterModels,
		},
	}
}

func (s *Server) handleUsageStats(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rangeKey := q.Get("range")
	uid := strings.TrimSpace(q.Get("uid"))
	model := strings.TrimSpace(q.Get("model"))
	var poolNames map[string]string
	if s.pool != nil {
		views := s.pool.Views()
		if len(views) > 0 {
			poolNames = make(map[string]string, len(views))
			for _, v := range views {
				if strings.TrimSpace(v.Nickname) != "" {
					poolNames[v.UID] = v.Nickname
				}
			}
		}
	}
	stats := computeUsageStatsWithFilters(s.snapshotRequests(), rangeKey, uid, model, poolNames, time.Now())
	writeJSON(w, http.StatusOK, stats)
}
