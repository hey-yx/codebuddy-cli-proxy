package server

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"workbuddy2api-pure/internal/protocol"
	"workbuddy2api-pure/internal/store"
)

const maxChatBodyBytes = 16 << 20

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	key, ok := s.authAPIKey(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "invalid_api_key", "无效的 API Key")
		return
	}
	realm := strings.TrimSpace(r.URL.Query().Get("realm"))
	if key.Realm != "" {
		realm = key.Realm
	}
	models := protocol.ListModels(realm)
	data := make([]map[string]any, 0, len(models))
	for _, m := range models {
		data = append(data, map[string]any{
			"id":             m.ID,
			"object":         "model",
			"created":        s.started,
			"owned_by":       "codebuddy-cli-" + m.Realm,
			"context_length": m.ContextLength,
			"credits":        m.Credits,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"object": "list",
		"data":   data,
	})
}

func (s *Server) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	key, ok := s.authAPIKey(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "invalid_api_key", "无效的 API Key")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxChatBodyBytes+1))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_error", "读取请求体失败")
		return
	}
	if len(raw) > maxChatBodyBytes {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "invalid_request_error", "请求体超过 16MB 上限")
		return
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil || payload == nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_error", "请求体不是合法 JSON 对象")
		return
	}
	reqModel, _ := payload["model"].(string)
	reqModel = strings.TrimSpace(reqModel)
	if reqModel == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_error", "缺少 model 字段")
		return
	}
	if _, ok := payload["messages"].([]any); !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_error", "缺少 messages 数组")
		return
	}
	clientStream, _ := payload["stream"].(bool)

	cfg := s.cfg.Snapshot()
	realm := key.Realm
	if realm == "" {
		realm = protocol.RealmForModel(reqModel, cfg.DefaultRealm)
	}
	upstreamModel := protocol.NormalizeModelForRealm(reqModel, realm)
	payload["model"] = upstreamModel

	sessionKey := deriveSessionKey(r, payload)
	turnRequestID := protocol.UUIDv7Hex()
	tried := make(map[string]bool)
	var lastErr string
	lastErrCode := "service_unavailable"
	lastStatus := http.StatusServiceUnavailable
	retryAfterSec := 0
	var resetAtEpoch int64
	var totalQueueWaitMs int64
	refreshed := make(map[string]bool)

	for attempt := 0; attempt < 6; attempt++ {
		acc, release, waited, pickErr := s.pool.PickWait(r.Context(), realm, upstreamModel, sessionKey, tried)
		if waited > 0 {
			totalQueueWaitMs += waited.Milliseconds()
		}
		if pickErr != nil {
			if errors.Is(pickErr, context.Canceled) || errors.Is(pickErr, context.DeadlineExceeded) {
				s.recordRequest(RequestLog{
					Model:       upstreamModel,
					Realm:       realm,
					Status:      499,
					LatencyMs:   time.Since(start).Milliseconds(),
					QueueWaitMs: totalQueueWaitMs,
					Stream:      clientStream,
					Error:       "客户端在排队等待期间断开连接",
				})
				return
			}
			if errors.Is(pickErr, store.ErrPoolHold) {
				lastErr = pickErr.Error()
				lastStatus = http.StatusTooManyRequests
				lastErrCode = "rate_limit_exceeded"
				rem := s.pool.HoldRemaining(realm)
				if rem < 1 {
					rem = 1
				}
				retryAfterSec = int(rem)
				resetAtEpoch = time.Now().Unix() + rem
			} else if errors.Is(pickErr, store.ErrAllBusy) || errors.Is(pickErr, store.ErrQueueFull) || errors.Is(pickErr, store.ErrQueueTimeout) {
				if lastErr == "" {
					lastErr = pickErr.Error()
				}
				lastStatus = http.StatusTooManyRequests
				lastErrCode = "rate_limit_exceeded"
				retryAfterSec = 2
			} else if errors.Is(pickErr, store.ErrSwitchCooldown) {
				if lastErr != "" && !strings.Contains(lastErr, pickErr.Error()) {
					lastErr = fmt.Sprintf("%s（上一跳: %s）", pickErr.Error(), lastErr)
				} else if lastErr == "" {
					lastErr = pickErr.Error()
				}
				lastStatus = http.StatusTooManyRequests
				lastErrCode = "rate_limit_exceeded"
				retryAfterSec = 3
			} else if lastErr == "" {
				lastErr = pickErr.Error()
			}
			break
		}

		// Ensure token has >120s left before calling upstream.
		if acc.ExpiresAt > 0 && acc.ExpiresAt <= time.Now().Unix()+120 && acc.RefreshToken != "" && !refreshed[acc.UID] {
			refreshed[acc.UID] = true
			updated, rErr := s.pool.Refresh(r.Context(), acc.UID, true)
			if rErr == nil {
				acc = updated
			} else if errors.Is(rErr, store.ErrMissingDeviceToken) || errors.Is(rErr, store.ErrDeviceTokenCollision) {
				release()
				tried[acc.UID] = true
				lastErr = rErr.Error()
				lastStatus = http.StatusServiceUnavailable
				continue
			}
		}

		resp, msgID, err := s.doUpstreamChat(r.Context(), acc, cfg.CNChatUpstream, payload, sessionKey, turnRequestID)
		if err != nil {
			release()
			tried[acc.UID] = true
			lastErr = err.Error()
			if errors.Is(err, store.ErrMissingDeviceToken) || errors.Is(err, store.ErrDeviceTokenCollision) {
				lastStatus = http.StatusServiceUnavailable
			} else {
				lastStatus = http.StatusBadGateway
				s.pool.NoteError(acc.UID, lastErr)
			}
			continue
		}

		if resp.StatusCode == http.StatusUnauthorized && acc.RefreshToken != "" && !refreshed[acc.UID] {
			origRaw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
			_ = resp.Body.Close()
			orig401 := shortErr(string(origRaw))
			refreshed[acc.UID] = true
			updated, rErr := s.pool.Refresh(r.Context(), acc.UID, true)
			if rErr != nil {
				release()
				if errors.Is(rErr, store.ErrRevoked) {
					errMsg := fmt.Sprintf("Token 已吊销 (12153)，已停手防连坐 [401: %s | refresh: %s]", orig401, rErr.Error())
					s.recordRequest(RequestLog{
						Model:       upstreamModel,
						Realm:       realm,
						UID:         acc.UID,
						AccountName: acc.Nickname,
						Status:      http.StatusUnauthorized,
						LatencyMs:   time.Since(start).Milliseconds(),
						QueueWaitMs: totalQueueWaitMs,
						Stream:      clientStream,
						Error:       errMsg,
					})
					writeJSONError(w, http.StatusUnauthorized, "token_revoked", errMsg)
					return
				}
				tried[acc.UID] = true
				lastStatus = http.StatusUnauthorized
				lastErr = fmt.Sprintf("上游返回 401 (%s) 且自动刷新失败: %s", orig401, rErr.Error())
				continue
			}
			acc = updated
			resp, msgID, err = s.doUpstreamChat(r.Context(), acc, cfg.CNChatUpstream, payload, sessionKey, turnRequestID)
			if err != nil {
				release()
				tried[acc.UID] = true
				lastErr = err.Error()
				if errors.Is(err, store.ErrMissingDeviceToken) {
					lastStatus = http.StatusServiceUnavailable
				} else {
					lastStatus = http.StatusBadGateway
					s.pool.NoteError(acc.UID, lastErr)
				}
				continue
			}
		}

		if resp.StatusCode != http.StatusOK {
			errRaw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
			_ = resp.Body.Close()
			errText := string(errRaw)
			lastStatus = resp.StatusCode
			lastErr = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, shortErr(errText))

			if store.IsBannedBody(resp.StatusCode, errText) {
				s.pool.NoteBanned(acc.UID, errText)
				release()
				s.recordRequest(RequestLog{
					Model:       upstreamModel,
					Realm:       realm,
					UID:         acc.UID,
					AccountName: acc.Nickname,
					Status:      http.StatusForbidden,
					LatencyMs:   time.Since(start).Milliseconds(),
					QueueWaitMs: totalQueueWaitMs,
					Stream:      clientStream,
					Error:       fmt.Sprintf("风控封禁，已立即停手防连坐: %s", shortErr(errText)),
				})
				writeJSONError(w, http.StatusForbidden, "account_restricted", fmt.Sprintf("上游风控封禁，已停止换号并暂停该区域派发: %s", shortErr(errText)))
				return
			}
			if store.IsChannelError(resp.StatusCode, errText) {
				release()
				s.recordRequest(RequestLog{
					Model:       upstreamModel,
					Realm:       realm,
					UID:         acc.UID,
					AccountName: acc.Nickname,
					Status:      resp.StatusCode,
					LatencyMs:   time.Since(start).Milliseconds(),
					QueueWaitMs: totalQueueWaitMs,
					Stream:      clientStream,
					Error:       fmt.Sprintf("渠道校验失败 (11-128): %s", shortErr(errText)),
				})
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(resp.StatusCode)
				_, _ = w.Write(errRaw)
				return
			}
			if resp.StatusCode == http.StatusPaymentRequired || strings.Contains(errText, `"14018"`) || strings.Contains(errText, `:14018`) {
				s.pool.NoteBalanceExhausted(acc.UID, errText)
				release()
				tried[acc.UID] = true
				continue
			}
			if store.IsQueueFullBody(resp.StatusCode, errText) {
				release()
				s.recordRequest(RequestLog{
					Model:       upstreamModel,
					Realm:       realm,
					UID:         acc.UID,
					AccountName: acc.Nickname,
					Status:      http.StatusServiceUnavailable,
					LatencyMs:   time.Since(start).Milliseconds(),
					QueueWaitMs: totalQueueWaitMs,
					Stream:      clientStream,
					Error:       fmt.Sprintf("上游队列满载 (6021)，已停手不冷却账号: %s", shortErr(errText)),
				})
				w.Header().Set("Retry-After", "5")
				writeJSONError(w, http.StatusServiceUnavailable, "upstream_busy", fmt.Sprintf("上游模型推理队列已满，请稍后重试: %s", shortErr(errText)))
				return
			}
			if resp.StatusCode == http.StatusTooManyRequests {
				if resetAt := store.ParseRateLimitReset(errText); resetAt > 0 {
					s.pool.NoteModelCapCooldown(acc.UID, upstreamModel, resetAt, store.ParseRateLimitCode(errText), store.IsCapLimitBody(errText), errText)
					if resetAtEpoch == 0 || resetAt < resetAtEpoch {
						resetAtEpoch = resetAt
					}
				} else {
					wait, hasRetryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
					if !hasRetryAfter {
						wait, hasRetryAfter = store.ParseRetryAfterBody(errText)
					}
					s.pool.NoteModelCooldownWithBackoff(acc.UID, upstreamModel, wait, hasRetryAfter, errText)
				}
				release()
				tried[acc.UID] = true
				continue
			}
			if resp.StatusCode == http.StatusUnauthorized {
				// No refresh token / already refreshed once: this account's credential is bad, fail over
				// instead of leaking a 401 that clients would read as "invalid gateway API key".
				s.pool.NoteError(acc.UID, lastErr)
				release()
				tried[acc.UID] = true
				lastStatus = http.StatusBadGateway
				continue
			}
			if resp.StatusCode >= 500 {
				s.pool.NoteError(acc.UID, lastErr)
				release()
				tried[acc.UID] = true
				continue
			}

			release()
			s.recordRequest(RequestLog{
				Model:       upstreamModel,
				Realm:       realm,
				UID:         acc.UID,
				AccountName: acc.Nickname,
				Status:      resp.StatusCode,
				LatencyMs:   time.Since(start).Milliseconds(),
				QueueWaitMs: totalQueueWaitMs,
				Stream:      clientStream,
				Error:       shortErr(errText),
			})
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(resp.StatusCode)
			_, _ = w.Write(errRaw)
			return
		}

		// 200 OK
		defer release()
		defer resp.Body.Close()
		s.advanceConvState(acc.UID, sessionKey, msgID)
		s.pool.NoteSuccess(acc.UID, upstreamModel)

		var usage usageStats
		var streamErr error
		if clientStream {
			usage, streamErr = streamSSEPassthrough(w, resp.Body, start)
		} else {
			var out map[string]any
			out, usage, streamErr = aggregateSSE(resp.Body, reqModel)
			if streamErr == nil {
				writeJSON(w, http.StatusOK, out)
			} else {
				writeJSONError(w, http.StatusBadGateway, "upstream_error", streamErr.Error())
			}
		}

		errMsg := ""
		status := http.StatusOK
		if streamErr != nil {
			errMsg = streamErr.Error()
			if !clientStream || strings.HasPrefix(errMsg, "上游在 200 响应中返回非 SSE 错误") {
				status = http.StatusBadGateway
			}
		}
		s.recordRequest(RequestLog{
			Model:               upstreamModel,
			Realm:               realm,
			UID:                 acc.UID,
			AccountName:         acc.Nickname,
			Status:              status,
			LatencyMs:           time.Since(start).Milliseconds(),
			QueueWaitMs:         totalQueueWaitMs,
			TTFTMs:              usage.TTFTMs,
			PromptTokens:        usage.PromptTokens,
			CompletionTokens:    usage.CompletionTokens,
			CachedTokens:        usage.CachedTokens,
			CacheCreationTokens: usage.CacheCreationTokens,
			ReasoningTokens:     usage.ReasoningTokens,
			Credits:             usage.Credits,
			Stream:              clientStream,
			Error:               errMsg,
		})
		return
	}

	s.recordRequest(RequestLog{
		Model:       upstreamModel,
		Realm:       realm,
		Status:      lastStatus,
		LatencyMs:   time.Since(start).Milliseconds(),
		QueueWaitMs: totalQueueWaitMs,
		Stream:      clientStream,
		Error:       lastErr,
	})
	if lastErr == "" {
		lastErr = "没有可用账号"
	}
	if lastStatus == http.StatusTooManyRequests {
		if lastErrCode == "service_unavailable" {
			lastErrCode = "rate_limit_exceeded"
		}
		if minReset, minRem := s.pool.MinModelCooldownReset(realm, upstreamModel); minRem > 0 {
			if resetAtEpoch == 0 || (minReset > 0 && minReset < resetAtEpoch) {
				resetAtEpoch = minReset
			}
			if retryAfterSec <= 0 {
				if minRem > 120 {
					minRem = 120
				}
				retryAfterSec = int(minRem)
			}
		}
		if resetAtEpoch > time.Now().Unix() {
			iso := time.Unix(resetAtEpoch, 0).UTC().Format(time.RFC3339)
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetAtEpoch, 10))
			w.Header().Set("X-RateLimit-Reset-At", iso)
			if !strings.Contains(lastErr, "resets at ") {
				lastErr = fmt.Sprintf("%s (resets at %s)", lastErr, iso)
			}
		}
	}
	if retryAfterSec > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfterSec))
	}
	writeJSONError(w, lastStatus, lastErrCode, lastErr)
}

func (s *Server) getConvMeta(uid, sessionKey string) protocol.HarnessMeta {
	key := strings.TrimSpace(uid) + "|" + strings.TrimSpace(sessionKey)
	now := time.Now().Unix()
	s.convMu.Lock()
	defer s.convMu.Unlock()
	if strings.TrimSpace(sessionKey) == "" {
		cid := protocol.UUIDv7()
		return protocol.HarnessMeta{
			ConversationID:  cid,
			ContextWindowID: protocol.ContextWindowID(cid),
		}
	}
	st := s.convs[key]
	if st == nil {
		if len(s.convs) > 2048 {
			clear(s.convs)
		}
		cid := protocol.UUIDv7()
		st = &convState{
			convID:          cid,
			contextWindowID: protocol.ContextWindowID(cid),
			updatedAt:       now,
		}
		s.convs[key] = st
	}
	st.updatedAt = now
	return protocol.HarnessMeta{
		ConversationID:    st.convID,
		ContextWindowID:   st.contextWindowID,
		StepIndex:         st.stepIndex,
		PreviousMessageID: st.lastMsgID,
	}
}

func (s *Server) advanceConvState(uid, sessionKey, msgID string) {
	if strings.TrimSpace(sessionKey) == "" || strings.TrimSpace(msgID) == "" {
		return
	}
	key := strings.TrimSpace(uid) + "|" + strings.TrimSpace(sessionKey)
	s.convMu.Lock()
	defer s.convMu.Unlock()
	if st := s.convs[key]; st != nil {
		st.stepIndex++
		st.lastMsgID = msgID
		st.updatedAt = time.Now().Unix()
	}
}

func (s *Server) doUpstreamChat(ctx context.Context, acc *store.Account, cnOverride string, payload map[string]any, sessionKey, turnRequestID string) (*http.Response, string, error) {
	hm := s.getConvMeta(acc.UID, sessionKey)
	msgID := protocol.UUIDv7Hex()
	// Always build plain JSON here; DoRequest compresses via Node zlib.gzipSync
	// when the Node bridge is active, or Go gzip when falling back to Go transport.
	if acc.IsDesktopChannel() {
		bodyBytes, err := protocol.BuildDesktopChatBody(payload, acc.UID, hm.ConversationID)
		if err != nil {
			return nil, msgID, err
		}
		url := protocol.DesktopChatURL()
		if ov := strings.TrimRight(strings.TrimSpace(cnOverride), "/"); ov != "" {
			url = ov + protocol.ChatPath
		}
		hdr := protocol.BuildDesktopChatHeaders(protocol.DesktopChatHeaderParams{
			Domain:         acc.Domain,
			UID:            acc.UID,
			AccessToken:    acc.AccessToken,
			EnterpriseID:   acc.EnterpriseID,
			Arch:           acc.Arch,
			DeviceID:       acc.DeviceID,
			MachineID:      acc.MachineID,
			ConversationID: hm.ConversationID,
			TurnRequestID:  turnRequestID,
			MessageID:      msgID,
		})
		resp, err := s.pool.DoRequestWithStyle(ctx, acc, http.MethodPost, url, hdr, bodyBytes, 5*time.Minute, false, true)
		if err != nil {
			return nil, msgID, err
		}
		return unwrapGzipResponse(resp), msgID, nil
	}
	bodyBytes, err := protocol.BuildChatBodyWithHarness(payload, acc.ClientVersion, hm, false)
	if err != nil {
		return nil, msgID, err
	}
	url := protocol.UpstreamBase(acc.Realm, cnOverride) + protocol.ChatPath
	devTok, devSrc, devPlat := s.pool.ResolveDeviceTokenWithPlatformContext(ctx, acc)
	if devTok == "" && strings.ToLower(strings.TrimSpace(acc.Realm)) != "intl" {
		return nil, msgID, store.ErrMissingDeviceToken
	}
	if err := s.pool.CheckDeviceTokenCollision(acc.UID, devTok, devSrc); err != nil {
		log.Printf("[device-token] collision blocked: %v", err)
		return nil, msgID, err
	}
	if devTok != "" {
		log.Printf("[device-token] chat uid=%s src=%s %s plat=%s", acc.UID, devSrc, store.DeviceTokenFingerprint(devTok), devPlat)
	}
	effPlat, effOS := protocol.AlignPlatformForDeviceToken(acc.ClientPlatform, acc.OS, devPlat, devTok != "")
	hdr := protocol.BuildChatHeaders(protocol.ChatHeaderParams{
		Realm:          acc.Realm,
		Domain:         acc.Domain,
		UID:            acc.UID,
		AccessToken:    acc.AccessToken,
		EnterpriseID:   acc.EnterpriseID,
		ClientVersion:  acc.ClientVersion,
		ClientPlatform: effPlat,
		ClientProduct:  acc.ClientProduct,
		OS:             effOS,
		Arch:           acc.Arch,
		NodeVersion:    s.pool.NodeVersion(),
		DeviceToken:    devTok,
		ConversationID: hm.ConversationID,
		TurnRequestID:  turnRequestID,
		MessageID:      msgID,
	})
	resp, err := s.pool.DoRequestWithStyle(ctx, acc, http.MethodPost, url, hdr, bodyBytes, 5*time.Minute, true, true)
	if err != nil {
		return nil, msgID, err
	}
	return unwrapGzipResponse(resp), msgID, nil
}

func unwrapGzipResponse(resp *http.Response) *http.Response {
	// Safely unwrap gzip-encoded upstream responses so 11140/error detection
	// and SSE parsing never choke on compressed bytes when DisableCompression=true.
	if strings.EqualFold(strings.TrimSpace(resp.Header.Get("Content-Encoding")), "gzip") && resp.Body != nil {
		zr, zErr := gzip.NewReader(resp.Body)
		if zErr == nil {
			origBody := resp.Body
			resp.Body = &gzipCloseReader{Reader: zr, orig: origBody}
			resp.Header.Del("Content-Encoding")
		}
	}
	return resp
}

type gzipCloseReader struct {
	*gzip.Reader
	orig io.ReadCloser
}

func (g *gzipCloseReader) Close() error {
	e1 := g.Reader.Close()
	e2 := g.orig.Close()
	if e1 != nil {
		return e1
	}
	return e2
}

type usageStats struct {
	PromptTokens        int
	CompletionTokens    int
	CachedTokens        int
	CacheCreationTokens int
	ReasoningTokens     int
	Credits             float64
	HasCredits          bool
	TTFTMs              int64
}

func floatFromAny(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		if n >= 0 {
			return n, true
		}
	case int:
		if n >= 0 {
			return float64(n), true
		}
	case json.Number:
		if f, err := n.Float64(); err == nil && f >= 0 {
			return f, true
		}
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(n), 64); err == nil && f >= 0 {
			return f, true
		}
	}
	return 0, false
}

func intFromAny(v any) int {
	switch n := v.(type) {
	case float64:
		if n > 0 {
			return int(n)
		}
	case int:
		if n > 0 {
			return n
		}
	case json.Number:
		if i, err := n.Int64(); err == nil && i > 0 {
			return int(i)
		}
	}
	return 0
}

func extractUsage(u map[string]any, dst *usageStats) {
	if u == nil || dst == nil {
		return
	}
	if n := intFromAny(u["prompt_tokens"]); n > 0 {
		dst.PromptTokens = n
	}
	if n := intFromAny(u["completion_tokens"]); n > 0 {
		dst.CompletionTokens = n
	}
	if n := intFromAny(u["cached_tokens"]); n > 0 {
		dst.CachedTokens = n
	}
	if n := intFromAny(u["prompt_cache_hit_tokens"]); n > 0 {
		dst.CachedTokens = n
	}
	if n := intFromAny(u["cache_read_input_tokens"]); n > 0 {
		dst.CachedTokens = n
	}
	if n := intFromAny(u["cache_creation_input_tokens"]); n > 0 {
		dst.CacheCreationTokens = n
	}
	if details, ok := u["prompt_tokens_details"].(map[string]any); ok {
		if n := intFromAny(details["cached_tokens"]); n > 0 {
			dst.CachedTokens = n
		}
		if n := intFromAny(details["cache_creation_tokens"]); n > 0 {
			dst.CacheCreationTokens = n
		}
	}
	if details, ok := u["completion_tokens_details"].(map[string]any); ok {
		if n := intFromAny(details["reasoning_tokens"]); n > 0 {
			dst.ReasoningTokens = n
		}
	}
	// Upstream returns the billable amount as a positive number on the usage
	// object (observed keys: credit). Keep the first positive value seen:
	// the last usage chunk of a stream is an aggregated tail and is allowed to
	// repeat the same amount, but a later partial value must not overwrite it.
	for _, key := range []string{"credit", "credits", "credit_cost", "used_credits", "consumed_credits"} {
		if f, ok := floatFromAny(u[key]); ok && f > 0 {
			if !dst.HasCredits || f > dst.Credits {
				dst.Credits = f
				dst.HasCredits = true
			}
			break
		}
	}
}

func chunkHasDeltaContent(chunk map[string]any) bool {
	choices, _ := chunk["choices"].([]any)
	for _, chAny := range choices {
		ch, ok := chAny.(map[string]any)
		if !ok {
			continue
		}
		delta, _ := ch["delta"].(map[string]any)
		if delta == nil {
			continue
		}
		if s, ok := delta["content"].(string); ok && s != "" {
			return true
		}
		if s, ok := delta["reasoning_content"].(string); ok && s != "" {
			return true
		}
		if tcs, ok := delta["tool_calls"].([]any); ok && len(tcs) > 0 {
			return true
		}
	}
	return false
}

func streamSSEPassthrough(w http.ResponseWriter, body io.Reader, started time.Time) (usage usageStats, err error) {
	flusher, _ := w.(http.Flusher)
	headerSent := false
	ensureSSEHeaders := func() {
		if headerSent {
			return
		}
		headerSent = true
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
	}

	var nonDataLines []string
	dataChunks := 0

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64<<10), 4<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data:") {
			dataChunks++
			ensureSSEHeaders()
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data != "" && data != "[DONE]" {
				var chunk map[string]any
				if json.Unmarshal([]byte(data), &chunk) == nil && chunk != nil {
					if usage.TTFTMs == 0 && !started.IsZero() && chunkHasDeltaContent(chunk) {
						ms := time.Since(started).Milliseconds()
						if ms < 1 {
							ms = 1
						}
						usage.TTFTMs = ms
					}
					if u, ok := chunk["usage"].(map[string]any); ok {
						extractUsage(u, &usage)
					}
				}
			}
			_, _ = io.WriteString(w, "data: "+data+"\n\n")
			if flusher != nil {
				flusher.Flush()
			}
			if data == "[DONE]" {
				return usage, nil
			}
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, ":") && !strings.HasPrefix(trimmed, "event:") && !strings.HasPrefix(trimmed, "id:") && !strings.HasPrefix(trimmed, "retry:") {
			nonDataLines = append(nonDataLines, trimmed)
		}
	}
	if sErr := scanner.Err(); sErr != nil {
		if errors.Is(sErr, context.Canceled) && dataChunks > 0 && usage.PromptTokens > 0 {
			return usage, nil
		}
		return usage, sErr
	}
	if dataChunks == 0 && len(nonDataLines) > 0 {
		rawErr := strings.Join(nonDataLines, " ")
		if looksLikeJSONError(rawErr) {
			err := fmt.Errorf("上游在 200 响应中返回非 SSE 错误: %s", shortErr(rawErr))
			writeJSONError(w, http.StatusBadGateway, "upstream_error", err.Error())
			return usage, err
		}
	}
	ensureSSEHeaders()
	return usage, nil
}

func looksLikeJSONError(s string) bool {
	var obj map[string]any
	if json.Unmarshal([]byte(s), &obj) != nil || obj == nil {
		return false
	}
	if _, ok := obj["error"]; ok {
		return true
	}
	if code, ok := obj["code"]; ok {
		cs := strings.TrimSpace(fmt.Sprint(code))
		if cs != "" && cs != "0" && cs != "<nil>" {
			return true
		}
	}
	return false
}

type aggToolCall struct {
	ID   string
	Type string
	Name string
	Args strings.Builder
}

func aggregateSSE(body io.Reader, clientModel string) (map[string]any, usageStats, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64<<10), 4<<20)

	var id, finishReason string
	var created int64
	var content, reasoning strings.Builder
	toolCalls := make(map[int]*aggToolCall)
	var toolOrder []int
	var usage usageStats

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}
		var chunk map[string]any
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue
		}
		if id == "" {
			if s, ok := chunk["id"].(string); ok {
				id = s
			}
		}
		if created == 0 {
			if f, ok := chunk["created"].(float64); ok {
				created = int64(f)
			}
		}
		if u, ok := chunk["usage"].(map[string]any); ok {
			extractUsage(u, &usage)
		}
		choices, _ := chunk["choices"].([]any)
		for _, chAny := range choices {
			ch, ok := chAny.(map[string]any)
			if !ok {
				continue
			}
			if fr, ok := ch["finish_reason"].(string); ok && fr != "" {
				finishReason = fr
			}
			delta, _ := ch["delta"].(map[string]any)
			if delta == nil {
				continue
			}
			if s, ok := delta["content"].(string); ok {
				content.WriteString(s)
			}
			if s, ok := delta["reasoning_content"].(string); ok {
				reasoning.WriteString(s)
			}
			if tcs, ok := delta["tool_calls"].([]any); ok {
				for _, tcAny := range tcs {
					tc, ok := tcAny.(map[string]any)
					if !ok {
						continue
					}
					idx := 0
					if f, ok := tc["index"].(float64); ok {
						idx = int(f)
					}
					entry := toolCalls[idx]
					if entry == nil {
						entry = &aggToolCall{Type: "function"}
						toolCalls[idx] = entry
						toolOrder = append(toolOrder, idx)
					}
					if s, ok := tc["id"].(string); ok && s != "" {
						entry.ID = s
					}
					if s, ok := tc["type"].(string); ok && s != "" {
						entry.Type = s
					}
					if fn, ok := tc["function"].(map[string]any); ok {
						if s, ok := fn["name"].(string); ok && s != "" {
							entry.Name += s
						}
						if s, ok := fn["arguments"].(string); ok {
							entry.Args.WriteString(s)
						}
					}
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, usage, err
	}
	if id == "" {
		id = "chatcmpl-" + protocol.NewHexID(8)
	}
	if created == 0 {
		created = time.Now().Unix()
	}
	if finishReason == "" {
		if len(toolOrder) > 0 {
			finishReason = "tool_calls"
		} else {
			finishReason = "stop"
		}
	}

	msg := map[string]any{
		"role":    "assistant",
		"content": content.String(),
	}
	if reasoning.Len() > 0 {
		msg["reasoning_content"] = reasoning.String()
	}
	if len(toolOrder) > 0 {
		outTCs := make([]map[string]any, 0, len(toolOrder))
		for _, idx := range toolOrder {
			tc := toolCalls[idx]
			tcID := tc.ID
			if tcID == "" {
				tcID = "call_" + protocol.NewHexID(6)
			}
			outTCs = append(outTCs, map[string]any{
				"id":   tcID,
				"type": tc.Type,
				"function": map[string]any{
					"name":      tc.Name,
					"arguments": tc.Args.String(),
				},
			})
		}
		msg["tool_calls"] = outTCs
	}

	outUsage := map[string]any{
		"prompt_tokens":     usage.PromptTokens,
		"completion_tokens": usage.CompletionTokens,
		"total_tokens":      usage.PromptTokens + usage.CompletionTokens,
	}
	if usage.CachedTokens > 0 || usage.CacheCreationTokens > 0 {
		details := map[string]any{}
		if usage.CachedTokens > 0 {
			details["cached_tokens"] = usage.CachedTokens
		}
		if usage.CacheCreationTokens > 0 {
			details["cache_creation_tokens"] = usage.CacheCreationTokens
		}
		outUsage["prompt_tokens_details"] = details
	}
	if usage.ReasoningTokens > 0 {
		outUsage["completion_tokens_details"] = map[string]any{
			"reasoning_tokens": usage.ReasoningTokens,
		}
	}

	return map[string]any{
		"id":      id,
		"object":  "chat.completion",
		"created": created,
		"model":   clientModel,
		"choices": []map[string]any{
			{
				"index":         0,
				"message":       msg,
				"finish_reason": finishReason,
			},
		},
		"usage": outUsage,
	}, usage, nil
}

func stablePromptText(s string) string {
	lines := strings.Split(s, "\n")
	kept := make([]string, 0, len(lines))
	for _, ln := range lines {
		trim := strings.TrimSpace(ln)
		low := strings.ToLower(trim)
		if strings.HasPrefix(low, "conversation started:") ||
			strings.HasPrefix(low, "current time:") ||
			strings.HasPrefix(low, "current date:") {
			continue
		}
		kept = append(kept, ln)
	}
	return strings.Join(kept, "\n")
}

func stableMessageForKey(msg any) any {
	m, ok := msg.(map[string]any)
	if !ok || m == nil {
		return msg
	}
	role, _ := m["role"].(string)
	roleLow := strings.ToLower(strings.TrimSpace(role))
	if roleLow != "system" && roleLow != "developer" {
		return msg
	}
	switch c := m["content"].(type) {
	case string:
		cp := make(map[string]any, len(m))
		for k, v := range m {
			cp[k] = v
		}
		cp["content"] = stablePromptText(c)
		return cp
	case []any:
		parts := make([]any, len(c))
		for i, raw := range c {
			if p, ok := raw.(map[string]any); ok && p["type"] == "text" {
				if txt, ok := p["text"].(string); ok {
					pcp := make(map[string]any, len(p))
					for k, v := range p {
						pcp[k] = v
					}
					pcp["text"] = stablePromptText(txt)
					parts[i] = pcp
					continue
				}
			}
			parts[i] = raw
		}
		cp := make(map[string]any, len(m))
		for k, v := range m {
			cp[k] = v
		}
		cp["content"] = parts
		return cp
	default:
		return msg
	}
}

func deriveSessionKey(r *http.Request, payload map[string]any) string {
	if sid := strings.TrimSpace(r.Header.Get("X-Session-ID")); sid != "" {
		return sid
	}
	msgs, _ := payload["messages"].([]any)
	if len(msgs) == 0 {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(msgs) && i < 2; i++ {
		raw, _ := json.Marshal(stableMessageForKey(msgs[i]))
		b.Write(raw)
	}
	if b.Len() == 0 {
		return ""
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:8])
}

func parseRetryAfter(val string) (time.Duration, bool) {
	s := strings.TrimSpace(val)
	if s == "" {
		return 0, false
	}
	if sec, err := strconv.Atoi(s); err == nil {
		if sec <= 0 {
			return 0, false
		}
		if sec > 3600 {
			sec = 3600
		}
		return time.Duration(sec) * time.Second, true
	}
	if t, err := http.ParseTime(s); err == nil {
		d := time.Until(t)
		if d <= 0 {
			return 0, false
		}
		if d > 3600*time.Second {
			d = 3600 * time.Second
		}
		return d, true
	}
	return 0, false
}

func shortErr(s string) string {
	t := strings.TrimSpace(s)
	r := []rune(t)
	if len(r) > 180 {
		return string(r[:180]) + "…"
	}
	return t
}
