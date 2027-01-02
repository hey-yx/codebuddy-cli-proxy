package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"workbuddy2api-pure/internal/config"
	"workbuddy2api-pure/internal/protocol"
	"workbuddy2api-pure/internal/proxy"
	"workbuddy2api-pure/internal/store"
)

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if !s.checkLoginAllowed(r) {
		writeJSONError(w, http.StatusTooManyRequests, "rate_limited", "尝试次数过多，请 10 分钟后再试")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if !s.cfg.CheckPanelPassword(body.Password) {
		s.recordLoginFailure(r)
		writeJSONError(w, http.StatusUnauthorized, "invalid_password", "管理密码错误")
		return
	}
	s.clearLoginFailures(r)
	tok := s.createSession()
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
	cfg := s.cfg.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                   true,
		"panelPasswordDefault": cfg.PanelPasswordDefault,
	})
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	s.deleteSession(r)
	for _, name := range []string{sessionCookieName, legacySessionCookieName} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			MaxAge:   -1,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminMe(w http.ResponseWriter, r *http.Request) {
	if !s.validSession(r) {
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
		return
	}
	cfg := s.cfg.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated":        true,
		"panelPasswordDefault": cfg.PanelPasswordDefault,
		"version":              Version,
		"cliVersion":           protocol.CLIVersion,
	})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	views := s.pool.Views()
	logs := s.snapshotRequests()
	cfg := s.cfg.Snapshot()

	var readyCount, bannedCount int
	var totalCredits float64
	for _, v := range views {
		if v.Status == "ready" {
			readyCount++
		}
		if v.Status == "banned" || v.Status == "revoked" {
			bannedCount++
		}
		if v.Credits != nil {
			totalCredits += v.Credits.Remain
		}
	}
	nowCN := time.Now().In(cnTZ)
	dayStart := time.Date(nowCN.Year(), nowCN.Month(), nowCN.Day(), 0, 0, 0, 0, cnTZ).Unix()
	var reqToday, errToday int
	for _, l := range logs {
		if l.Time >= dayStart {
			reqToday++
			if l.Status >= 400 || l.Error != "" {
				errToday++
			}
		}
	}
	inflight, queued, _ := s.pool.QueueStats()
	updSt := s.getUpdater().Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"version":                 updSt.CurrentVersion,
		"commit":                  updSt.Commit,
		"buildDate":               updSt.BuildDate,
		"deployMode":              updSt.DeployMode,
		"updateAvailable":         updSt.UpdateAvailable,
		"latestVersion":           updSt.LatestVersion,
		"updateAutoCheck":         cfg.UpdateAutoCheck,
		"updateProxySlot":         cfg.UpdateProxySlot,
		"hasUpdateGithubToken":    updSt.HasGitHubToken,
		"updateGithubTokenSource": updSt.GitHubTokenSource,
		"cliVersion":              protocol.CLIVersion,
		"sdkVersion":              protocol.SDKVersion,
		"nodeVersion":             s.pool.NodeVersion(),
		"transportMode":           s.pool.TransportMode(),
		"listenAddr":              cfg.ListenAddr,
		"defaultRealm":            cfg.DefaultRealm,
		"scheduleMode":            cfg.ScheduleMode,
		"switchCooldownSeconds":   cfg.SwitchCooldownSeconds,
		"maxConcurrentPerAccount": cfg.MaxConcurrentPerAccount,
		"queueWaitSeconds":        cfg.QueueWaitSeconds,
		"queueMaxSize":            cfg.QueueMaxSize,
		"inflightTotal":           inflight,
		"queuedTotal":             queued,
		"restrictionHoldSeconds":  cfg.RestrictionHoldSeconds,
		"cnChatUpstream":          cfg.CNChatUpstream,
		"desktopUpstream":         cfg.DesktopUpstream,
		"deviceTokenFile":         cfg.DeviceTokenFile,
		"deviceTokenIntl":         cfg.DeviceTokenIntl,
		"deviceTokenFeeders":      config.RedactedFeeders(cfg.DeviceTokenFeeders),
		"defaultFeeder":           cfg.DefaultFeeder,
		"deviceTokenStatus":       s.pool.DeviceTokenStatus(),
		"panelPasswordDefault":    cfg.PanelPasswordDefault,
		"accountsTotal":           len(views),
		"accountsReady":           readyCount,
		"accountsRisk":            bannedCount,
		"totalCredits":            totalCredits,
		"requestsToday":           reqToday,
		"errorsToday":             errToday,
		"holdCN":                  s.pool.HoldRemaining("cn"),
		"holdIntl":                s.pool.HoldRemaining("intl"),
	})
}

func (s *Server) handleListAccounts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"accounts": s.pool.Views(),
	})
}

func (s *Server) handleImportAccounts(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "读取导入内容失败")
		return
	}
	accounts, warnings, err := store.ParseImportPayload(raw)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_import", err.Error())
		return
	}
	added, updated, err := s.pool.Import(accounts)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "import_failed", err.Error())
		return
	}
	resp := map[string]any{
		"ok":       true,
		"added":    added,
		"updated":  updated,
		"warnings": warnings,
		"accounts": s.pool.Views(),
	}
	channelByUID := map[string]string{}
	feederSpecs := map[string]config.DeviceTokenFeeder{}
	for _, acc := range accounts {
		ch := strings.TrimSpace(acc.TuringChannel)
		if acc.TuringFeeder != nil && strings.TrimSpace(acc.TuringFeeder.Name) != "" && strings.TrimSpace(acc.TuringFeeder.URL) != "" {
			fName := strings.TrimSpace(acc.TuringFeeder.Name)
			feederSpecs[fName] = *acc.TuringFeeder
			ch = fName
		}
		if ch != "" {
			channelByUID[acc.UID] = ch
		}
	}
	if len(channelByUID) > 0 || len(feederSpecs) > 0 {
		if cfg, created, bound, bErr := s.cfg.AutoBindAccountFeedersWithSpecs(channelByUID, feederSpecs); bErr == nil && (created > 0 || bound > 0) {
			st := s.pool.ReloadDeviceToken()
			resp["autoCreatedFeeders"] = created
			resp["autoBoundFeeders"] = bound
			resp["deviceTokenFeeders"] = config.RedactedFeeders(cfg.DeviceTokenFeeders)
			resp["defaultFeeder"] = cfg.DefaultFeeder
			resp["deviceTokenStatus"] = st
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleUpdateAccount(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("uid")
	var patch store.AccountPatch
	if err := json.NewDecoder(io.LimitReader(r.Body, 16384)).Decode(&patch); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if patch.ProxyURL != nil && strings.TrimSpace(*patch.ProxyURL) != "" {
		if _, err := proxy.ValidateProxyURL(*patch.ProxyURL); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_proxy", err.Error())
			return
		}
	}
	if _, err := s.pool.Update(uid, patch); err != nil {
		writeJSONError(w, http.StatusBadRequest, "update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"accounts": s.pool.Views(),
	})
}

func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("uid")
	if err := s.pool.Delete(uid); err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"accounts": s.pool.Views(),
	})
}

func (s *Server) handleCleanupAccounts(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Statuses []string `json:"statuses"`
	}
	if r.Body != nil {
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
			return
		}
	}
	if len(body.Statuses) == 0 {
		body.Statuses = []string{"revoked", "expired", "banned"}
	}
	allowed := make([]string, 0, len(body.Statuses))
	for _, st := range body.Statuses {
		switch strings.ToLower(strings.TrimSpace(st)) {
		case "revoked", "expired", "banned":
			allowed = append(allowed, strings.ToLower(strings.TrimSpace(st)))
		default:
			writeJSONError(w, http.StatusBadRequest, "invalid_status", "仅支持清理 revoked / expired / banned 状态账号")
			return
		}
	}
	removed := s.pool.DeleteByStatuses(allowed)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"deleted":  len(removed),
		"uids":     removed,
		"accounts": s.pool.Views(),
	})
}

func (s *Server) handleRefreshAccount(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("uid")
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	_, err := s.pool.Refresh(ctx, uid, true)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "refresh_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"accounts": s.pool.Views(),
	})
}

func (s *Server) handleCreditsAccount(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("uid")
	var body struct {
		ConfirmNonCLI bool `json:"confirmNonCLI"`
	}
	if r.Body != nil {
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
			return
		}
	}
	if !body.ConfirmNonCLI {
		writeJSONError(w, http.StatusBadRequest, "non_cli_confirmation_required", "官方 CLI 2.192.0 不含余额接口，需显式传 confirmNonCLI=true 才允许单号低频查询")
		return
	}
	acc, _ := s.pool.Get(uid)
	isCLI := acc != nil && acc.IsCLIChannel()
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	summary, err := s.pool.FetchCredits(ctx, uid)
	if err != nil {
		if errors.Is(err, store.ErrCreditsCooldown) {
			writeJSONError(w, http.StatusTooManyRequests, "credits_cooldown", err.Error())
			return
		}
		writeJSONError(w, http.StatusBadGateway, "credits_failed", err.Error())
		return
	}
	resp := map[string]any{
		"ok":           true,
		"credits":      summary,
		"isCliChannel": isCLI,
		"accounts":     s.pool.Views(),
	}
	if isCLI {
		resp["warning"] = "该账号来自 CLI 渠道，官方 CodeBuddy CLI 2.192.0 不包含余额查询接口；手动调用非 CLI 计费接口存在风控/封号风险，已进入 10 分钟单号冷却，平时依赖 402/14018 自动切号即可"
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleTestAccount(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("uid")
	acc, ok := s.pool.Get(uid)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "not_found", "账号不存在")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	refreshed := false
	if acc.ExpiresAt > 0 && acc.ExpiresAt <= time.Now().Unix()+120 && acc.RefreshToken != "" {
		refreshed = true
		if updated, rErr := s.pool.Refresh(ctx, acc.UID, true); rErr == nil {
			acc = updated
		}
	}
	// Optional body: {"prompt": "...", "maxTokens": n} lets automation tools vary
	// the probe content (panel UI keeps sending an empty body => same as before).
	prompt := "Hi"
	maxTokens := 16
	if r.Body != nil {
		var body struct {
			Prompt    string `json:"prompt"`
			MaxTokens int    `json:"maxTokens"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err == nil {
			if p := strings.TrimSpace(body.Prompt); p != "" {
				prompt = p
			}
			if body.MaxTokens > 0 && body.MaxTokens <= 2048 {
				maxTokens = body.MaxTokens
			}
		}
	}
	model := "deepseek-v4.1-flash"
	if acc.Realm == "intl" {
		model = "deepseek-v4.1-flash-sg"
	}
	payload := map[string]any{
		"model":      model,
		"messages":   []any{map[string]any{"role": "user", "content": prompt}},
		"max_tokens": maxTokens,
		"stream":     true,
	}
	start := time.Now()
	resp, _, err := s.doUpstreamChat(ctx, acc, s.cfg.Snapshot().CNChatUpstream, payload, "probe-"+acc.UID, protocol.UUIDv7Hex())
	if err != nil {
		s.pool.NoteError(acc.UID, err.Error())
		writeJSONError(w, http.StatusBadGateway, "test_failed", err.Error())
		return
	}
	if resp.StatusCode == http.StatusUnauthorized && acc.RefreshToken != "" && !refreshed {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		updated, rErr := s.pool.Refresh(ctx, acc.UID, true)
		if rErr != nil {
			s.pool.NoteError(acc.UID, rErr.Error())
			writeJSONError(w, http.StatusBadGateway, "test_failed", "上游返回 401 且自动刷新失败: "+rErr.Error())
			return
		}
		acc = updated
		resp, _, err = s.doUpstreamChat(ctx, acc, s.cfg.Snapshot().CNChatUpstream, payload, "probe-"+acc.UID, protocol.UUIDv7Hex())
		if err != nil {
			s.pool.NoteError(acc.UID, err.Error())
			writeJSONError(w, http.StatusBadGateway, "test_failed", err.Error())
			return
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<10))
		if store.IsBannedBody(resp.StatusCode, string(raw)) {
			s.pool.NoteBanned(acc.UID, string(raw))
		} else {
			s.pool.NoteError(acc.UID, shortErr(string(raw)))
		}
		outStatus := resp.StatusCode
		if outStatus == http.StatusUnauthorized {
			outStatus = http.StatusBadGateway
		}
		writeJSONError(w, outStatus, "test_failed", shortErr(string(raw)))
		return
	}
	out, u, aErr := aggregateSSE(resp.Body, model)
	latency := time.Since(start).Milliseconds()
	s.pool.NoteSuccess(acc.UID, model)
	s.recordRequest(RequestLog{
		Model:               model,
		Realm:               acc.Realm,
		UID:                 acc.UID,
		AccountName:         acc.Nickname,
		Status:              http.StatusOK,
		LatencyMs:           latency,
		PromptTokens:        u.PromptTokens,
		CompletionTokens:    u.CompletionTokens,
		CachedTokens:        u.CachedTokens,
		CacheCreationTokens: u.CacheCreationTokens,
		ReasoningTokens:     u.ReasoningTokens,
		Credits:             u.Credits,
		Stream:              false,
	})
	if aErr != nil {
		writeJSONError(w, http.StatusBadGateway, "test_failed", aErr.Error())
		return
	}
	reply := ""
	if choices, ok := out["choices"].([]map[string]any); ok && len(choices) > 0 {
		if msg, ok := choices[0]["message"].(map[string]any); ok {
			reply, _ = msg["content"].(string)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"model":     model,
		"latencyMs": latency,
		"reply":     shortErr(reply),
	})
}

func (s *Server) handleClearHold(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Realm string `json:"realm"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	s.pool.ClearHold(body.Realm)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleClearAccountCooldown(w http.ResponseWriter, r *http.Request) {
	uid := strings.TrimSpace(r.PathValue("uid"))
	if uid == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_request", "缺少账号 uid")
		return
	}
	var body struct {
		Model string `json:"model"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	cleared, err := s.pool.ClearModelCooldown(uid, body.Model)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cleared": cleared})
}

func (s *Server) handleListRequests(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := listRequestLimit
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			if n > maxListRequestLimit {
				n = maxListRequestLimit
			}
			limit = n
		}
	}
	offset := 0
	if raw := strings.TrimSpace(q.Get("offset")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			offset = n
		}
	} else if raw := strings.TrimSpace(q.Get("page")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 1 {
			offset = (n - 1) * limit
		}
	}

	statusFilter := strings.ToLower(strings.TrimSpace(q.Get("status")))
	keyword := strings.ToLower(strings.TrimSpace(q.Get("q")))

	all := s.snapshotRequests()
	retained := len(all)

	filtered := all
	if statusFilter == "err" || statusFilter == "ok" || keyword != "" {
		filtered = make([]RequestLog, 0, len(all))
		for _, entry := range all {
			isErr := entry.Status >= 400 || entry.Error != ""
			if statusFilter == "err" && !isErr {
				continue
			}
			if statusFilter == "ok" && isErr {
				continue
			}
			if keyword != "" {
				matched := strings.Contains(strings.ToLower(entry.Model), keyword) ||
					strings.Contains(strings.ToLower(entry.AccountName), keyword) ||
					strings.Contains(strings.ToLower(entry.UID), keyword) ||
					strings.Contains(strings.ToLower(entry.Error), keyword)
				if !matched {
					continue
				}
			}
			filtered = append(filtered, entry)
		}
	}

	total := len(filtered)
	var page []RequestLog
	if offset < total {
		end := offset + limit
		if end > total {
			end = total
		}
		page = filtered[offset:end]
	} else {
		page = []RequestLog{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"requests": page,
		"total":    total,
		"retained": retained,
		"maxLogs":  maxRequestLogs,
		"limit":    limit,
		"offset":   offset,
		"hasMore":  offset+len(page) < total,
	})
}

func (s *Server) handleClearRequests(w http.ResponseWriter, r *http.Request) {
	s.logMu.Lock()
	s.logs = make([]RequestLog, 0, maxRequestLogs)
	s.persistRequestsLocked()
	s.logMu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleListProxies(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"proxies": s.cfg.Snapshot().ProxySlots,
	})
}

func (s *Server) handleUpsertProxy(w http.ResponseWriter, r *http.Request) {
	var slot config.ProxySlot
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&slot); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if _, err := proxy.ValidateProxyURL(slot.URL); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_proxy", err.Error())
		return
	}
	slot.URL = proxy.NormalizeProxyURL(slot.URL)
	if slot.ID == "" && !slot.Enabled {
		slot.Enabled = true
	}
	saved, err := s.cfg.UpsertProxySlot(slot)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "save_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"proxy":   saved,
		"proxies": s.cfg.Snapshot().ProxySlots,
	})
}

func (s *Server) handleTestProxy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var target config.ProxySlot
	found := false
	for _, p := range s.cfg.Snapshot().ProxySlots {
		if p.ID == id {
			target = p
			found = true
			break
		}
	}
	if !found {
		writeJSONError(w, http.StatusNotFound, "not_found", "未找到指定代理槽")
		return
	}
	expanded := proxy.ExpandProxyTemplate(target.URL, "probe")
	client, err := proxy.NewAccountClient(expanded, 15*time.Second)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_proxy", err.Error())
		return
	}
	endpoints := []struct {
		url    string
		isJSON bool
	}{
		{"https://api.ipify.org?format=json", true},
		{"https://ifconfig.me/ip", false},
	}
	start := time.Now()
	var lastErr string
	for _, ep := range endpoints {
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep.url, nil)
		if err != nil {
			cancel()
			lastErr = err.Error()
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			cancel()
			lastErr = err.Error()
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		cancel()
		if resp.StatusCode != http.StatusOK {
			lastErr = "HTTP " + http.StatusText(resp.StatusCode)
			continue
		}
		ip := strings.TrimSpace(string(raw))
		if ep.isJSON {
			var parsed struct {
				IP string `json:"ip"`
			}
			if err := json.Unmarshal(raw, &parsed); err == nil && strings.TrimSpace(parsed.IP) != "" {
				ip = strings.TrimSpace(parsed.IP)
			}
		}
		if ip != "" && len(ip) <= 64 {
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":        true,
				"ip":        ip,
				"latencyMs": time.Since(start).Milliseconds(),
				"source":    ep.url,
			})
			return
		}
		lastErr = "未能解析出口 IP"
	}
	if lastErr == "" {
		lastErr = "代理连通测试失败"
	}
	writeJSONError(w, http.StatusBadGateway, "proxy_test_failed", lastErr)
}

func (s *Server) handleDeleteProxy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.cfg.DeleteProxySlot(id); err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"proxies": s.cfg.Snapshot().ProxySlots,
	})
}

func (s *Server) handleListKeys(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"keys": s.cfg.Snapshot().APIKeys,
	})
}

func (s *Server) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name  string `json:"name"`
		Realm string `json:"realm"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	k, err := s.cfg.AddAPIKey(body.Name, body.Realm)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"key":  k,
		"keys": s.cfg.Snapshot().APIKeys,
	})
}

func (s *Server) handleToggleKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if _, err := s.cfg.SetAPIKeyEnabled(id, body.Enabled); err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"keys": s.cfg.Snapshot().APIKeys,
	})
}

func (s *Server) handleDeleteKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.cfg.DeleteAPIKey(id); err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"keys": s.cfg.Snapshot().APIKeys,
	})
}

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var patch config.SettingsPatch
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(&patch); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	cfg, err := s.cfg.UpdateSettings(patch)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "update_failed", err.Error())
		return
	}
	if patch.NewPanelPassword != nil {
		s.revokeOtherSessions(r)
	}
	if patch.MaxConcurrentPerAccount != nil || patch.ScheduleMode != nil || patch.QueueWaitSeconds != nil || patch.QueueMaxSize != nil {
		s.pool.NotifySlotsChanged()
	}
	if patch.UpdateAutoCheck != nil && *patch.UpdateAutoCheck {
		s.getUpdater().Wake()
	}
	var devStatus store.DeviceTokenStatus
	if patch.DeviceTokenFile != nil || patch.DeviceTokenIntl != nil || patch.DeviceTokenFeeders != nil || patch.DefaultFeeder != nil {
		devStatus = s.pool.ReloadDeviceToken()
	} else {
		devStatus = s.pool.DeviceTokenStatus()
	}
	updSt := s.getUpdater().Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                      true,
		"defaultRealm":            cfg.DefaultRealm,
		"scheduleMode":            cfg.ScheduleMode,
		"switchCooldownSeconds":   cfg.SwitchCooldownSeconds,
		"maxConcurrentPerAccount": cfg.MaxConcurrentPerAccount,
		"queueWaitSeconds":        cfg.QueueWaitSeconds,
		"queueMaxSize":            cfg.QueueMaxSize,
		"restrictionHoldSeconds":  cfg.RestrictionHoldSeconds,
		"cnChatUpstream":          cfg.CNChatUpstream,
		"desktopUpstream":         cfg.DesktopUpstream,
		"deviceTokenFile":         cfg.DeviceTokenFile,
		"deviceTokenIntl":         cfg.DeviceTokenIntl,
		"deviceTokenFeeders":      config.RedactedFeeders(cfg.DeviceTokenFeeders),
		"defaultFeeder":           cfg.DefaultFeeder,
		"deviceTokenStatus":       devStatus,
		"updateAutoCheck":         cfg.UpdateAutoCheck,
		"updateProxySlot":         cfg.UpdateProxySlot,
		"hasUpdateGithubToken":    updSt.HasGitHubToken,
		"updateGithubTokenSource": updSt.GitHubTokenSource,
		"panelPasswordDefault":    cfg.PanelPasswordDefault,
	})
}

func (s *Server) handleReloadDeviceToken(w http.ResponseWriter, r *http.Request) {
	st := s.pool.ReloadDeviceToken()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                true,
		"deviceTokenStatus": st,
	})
}

func (s *Server) handleGetDeviceToken(w http.ResponseWriter, r *http.Request) {
	st := s.pool.DeviceTokenStatus()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                true,
		"deviceTokenStatus": st,
		"ready":             st.Ready,
		"loaded":            st.Loaded,
		"stale":             st.Stale,
		"mode":              st.Mode,
		"source":            st.Source,
		"platform":          st.Platform,
		"length":            st.Length,
		"masked":            st.Masked,
		"updatedAt":         st.UpdatedAt,
		"expiresAt":         st.ExpiresAt,
		"pushedAccounts":    st.PushedAccounts,
		"ttlSeconds":        st.TTLSeconds,
		"error":             st.Error,
	})
}

func (s *Server) pushDeviceTokenFromReq(w http.ResponseWriter, r *http.Request, uid string) {
	var body struct {
		Token      string `json:"token"`
		TTLSeconds *int   `json:"ttl_seconds"`
		TTLCamel   *int   `json:"ttlSeconds"`
		Platform   string `json:"platform"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求体须为合法 JSON（上限 256KB）")
		return
	}
	ttl := store.DeviceTokenDefaultTTLSeconds
	if body.TTLSeconds != nil {
		ttl = *body.TTLSeconds
	} else if body.TTLCamel != nil {
		ttl = *body.TTLCamel
	}
	st, err := s.pool.PushDeviceToken(uid, body.Token, ttl, body.Platform)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_device_token", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                true,
		"deviceTokenStatus": st,
		"ready":             st.Ready,
		"mode":              st.Mode,
		"source":            st.Source,
		"length":            st.Length,
		"pushedAccounts":    st.PushedAccounts,
	})
}

func (s *Server) handlePutDeviceToken(w http.ResponseWriter, r *http.Request) {
	s.pushDeviceTokenFromReq(w, r, "")
}

func (s *Server) handlePutAccountDeviceToken(w http.ResponseWriter, r *http.Request) {
	uid := strings.TrimSpace(r.PathValue("uid"))
	if uid == "" {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "缺少账号 UID")
		return
	}
	s.pushDeviceTokenFromReq(w, r, uid)
}

func (s *Server) handleDeleteDeviceToken(w http.ResponseWriter, r *http.Request) {
	clearAll := r.URL.Query().Get("all") == "1" || strings.EqualFold(r.URL.Query().Get("all"), "true")
	st := s.pool.ClearDeviceToken("", clearAll)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                true,
		"deviceTokenStatus": st,
	})
}

func (s *Server) handleDeleteAccountDeviceToken(w http.ResponseWriter, r *http.Request) {
	uid := strings.TrimSpace(r.PathValue("uid"))
	if uid == "" {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "缺少账号 UID")
		return
	}
	st := s.pool.ClearDeviceToken(uid, false)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                true,
		"deviceTokenStatus": st,
	})
}

func (s *Server) handleListFeeders(w http.ResponseWriter, r *http.Request) {
	cfg := s.cfg.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                true,
		"deviceTokenFeeders": config.RedactedFeeders(cfg.DeviceTokenFeeders),
		"defaultFeeder":     cfg.DefaultFeeder,
		"deviceTokenStatus": s.pool.DeviceTokenStatus(),
	})
}

func (s *Server) handleUpsertFeeder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string   `json:"name"`
		URL         string   `json:"url"`
		APIKey      string   `json:"apiKey"`
		ClearAPIKey bool     `json:"clearApiKey"`
		Path        string   `json:"path"`
		UIDs        []string `json:"uids"`
		UIDPrefixes []string `json:"uidPrefixes"`
		Enabled     *bool    `json:"enabled"`
		SetDefault  bool     `json:"setDefault"`
		Test        bool     `json:"test"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求体须为合法 JSON")
		return
	}
	spec := config.DeviceTokenFeeder{
		Name:        body.Name,
		URL:         body.URL,
		APIKey:      body.APIKey,
		Path:        body.Path,
		UIDs:        body.UIDs,
		UIDPrefixes: body.UIDPrefixes,
		Enabled:     body.Enabled,
	}
	cfg, err := s.cfg.UpsertDeviceTokenFeeder(spec, body.ClearAPIKey, body.SetDefault)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_feeder", err.Error())
		return
	}
	var testStatus *store.FeederTokenStatus
	if body.Test {
		for _, f := range cfg.DeviceTokenFeeders {
			if f.Name == strings.TrimSpace(body.Name) {
				ts := s.pool.TestFeeder(f)
				testStatus = &ts
				break
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                 true,
		"deviceTokenFeeders": config.RedactedFeeders(cfg.DeviceTokenFeeders),
		"defaultFeeder":      cfg.DefaultFeeder,
		"deviceTokenStatus":  s.pool.DeviceTokenStatus(),
		"testStatus":         testStatus,
	})
}

func parseFeederImportMap(m map[string]any) config.DeviceTokenFeeder {
	strField := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k]; ok && v != nil {
				if s, ok := v.(string); ok {
					if t := strings.TrimSpace(s); t != "" {
						return t
					}
				}
			}
		}
		return ""
	}
	strSlice := func(keys ...string) []string {
		for _, k := range keys {
			if raw, ok := m[k].([]any); ok {
				out := make([]string, 0, len(raw))
				for _, el := range raw {
					if s, ok := el.(string); ok {
						if t := strings.TrimSpace(s); t != "" {
							out = append(out, t)
						}
					}
				}
				return out
			}
		}
		return nil
	}
	f := config.DeviceTokenFeeder{
		Name:        strField("name"),
		URL:         strField("url"),
		APIKey:      strField("apiKey", "api_key"),
		Path:        strField("path"),
		UIDs:        strSlice("uids"),
		UIDPrefixes: strSlice("uidPrefixes", "uid_prefixes"),
	}
	if en, ok := m["enabled"].(bool); ok {
		f.Enabled = &en
	}
	return f
}

func (s *Server) handleImportFeeders(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "读取导入内容失败")
		return
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_import", "导入内容为空")
		return
	}
	var generic any
	if err := json.Unmarshal([]byte(trimmed), &generic); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_import", "JSON 解析失败: "+err.Error())
		return
	}

	var rawItems []any
	replace := false
	switch v := generic.(type) {
	case []any:
		rawItems = v
	case map[string]any:
		if rep, ok := v["replace"].(bool); ok {
			replace = rep
		}
		if arr, ok := v["deviceTokenFeeders"].([]any); ok {
			rawItems = arr
		} else if arr, ok := v["channels"].([]any); ok {
			rawItems = arr
		} else if _, hasName := v["name"]; hasName {
			rawItems = []any{v}
		} else {
			writeJSONError(w, http.StatusBadRequest, "invalid_import", "未找到 deviceTokenFeeders / channels 数组或取票源对象")
			return
		}
	default:
		writeJSONError(w, http.StatusBadRequest, "invalid_import", "不支持的导入格式，请提供 JSON 对象或数组")
		return
	}
	if len(rawItems) == 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid_import", "导入列表为空")
		return
	}

	items := make([]config.DeviceTokenFeeder, 0, len(rawItems))
	for i, el := range rawItems {
		m, ok := el.(map[string]any)
		if !ok {
			writeJSONError(w, http.StatusBadRequest, "invalid_import", "第 "+strconv.Itoa(i+1)+" 条记录不是 JSON 对象")
			return
		}
		items = append(items, parseFeederImportMap(m))
	}

	cfg, added, updated, err := s.cfg.ImportDeviceTokenFeeders(items, replace)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_feeder", err.Error())
		return
	}
	st := s.pool.ReloadDeviceToken()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                 true,
		"added":              added,
		"updated":            updated,
		"total":              len(cfg.DeviceTokenFeeders),
		"deviceTokenFeeders": config.RedactedFeeders(cfg.DeviceTokenFeeders),
		"defaultFeeder":      cfg.DefaultFeeder,
		"deviceTokenStatus":  st,
	})
}

func (s *Server) handleDeleteFeeder(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	cfg, err := s.cfg.DeleteDeviceTokenFeeder(name)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                 true,
		"deviceTokenFeeders": config.RedactedFeeders(cfg.DeviceTokenFeeders),
		"defaultFeeder":      cfg.DefaultFeeder,
		"deviceTokenStatus":  s.pool.DeviceTokenStatus(),
	})
}

func (s *Server) handleSetDefaultFeeder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	cfg, err := s.cfg.SetDefaultFeeder(body.Name)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_feeder", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                 true,
		"deviceTokenFeeders": config.RedactedFeeders(cfg.DeviceTokenFeeders),
		"defaultFeeder":      cfg.DefaultFeeder,
		"deviceTokenStatus":  s.pool.DeviceTokenStatus(),
	})
}

func (s *Server) handleTestFeeder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name   string `json:"name"`
		URL    string `json:"url"`
		APIKey string `json:"apiKey"`
		Path   string `json:"path"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 32<<10)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	var spec config.DeviceTokenFeeder
	foundSaved := false
	nm := strings.TrimSpace(body.Name)
	if nm != "" {
		cfg := s.cfg.Snapshot()
		for _, f := range cfg.DeviceTokenFeeders {
			if f.Name == nm {
				spec = f
				foundSaved = true
				break
			}
		}
	}
	if strings.TrimSpace(body.URL) != "" || strings.TrimSpace(body.Path) != "" {
		if foundSaved && strings.TrimSpace(body.APIKey) == "" {
			body.APIKey = spec.APIKey
		}
		tmpName := nm
		if tmpName == "" {
			tmpName = "test"
		}
		validated, err := config.ValidateFeederSpec(config.DeviceTokenFeeder{
			Name:   tmpName,
			URL:    body.URL,
			APIKey: body.APIKey,
			Path:   body.Path,
		})
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_feeder", err.Error())
			return
		}
		spec = validated
	} else if !foundSaved {
		writeJSONError(w, http.StatusNotFound, "not_found", "未找到该 feeder")
		return
	}
	ts := s.pool.TestFeeder(spec)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                ts.Ready && ts.Error == "",
		"status":            ts,
		"deviceTokenStatus": s.pool.DeviceTokenStatus(),
	})
}
