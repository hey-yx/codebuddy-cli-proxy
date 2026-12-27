package server

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"codebuddy-cli-proxy/internal/protocol"
	"codebuddy-cli-proxy/internal/store"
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
	turnRequestID := protocol.NewHexID(16)
	tried := make(map[string]bool)
	var lastErr string
	lastStatus := http.StatusServiceUnavailable
	refreshed := make(map[string]bool)

	for attempt := 0; attempt < 6; attempt++ {
		acc, release, pickErr := s.pool.Pick(realm, upstreamModel, sessionKey, tried)
		if pickErr != nil {
			if lastErr == "" {
				lastErr = pickErr.Error()
			}
			if errors.Is(pickErr, store.ErrPoolHold) {
				lastStatus = http.StatusTooManyRequests
			}
			break
		}

		// Ensure token has >120s left before calling upstream.
		if acc.ExpiresAt > 0 && acc.ExpiresAt <= time.Now().Unix()+120 && acc.RefreshToken != "" && !refreshed[acc.UID] {
			refreshed[acc.UID] = true
			if updated, rErr := s.pool.Refresh(r.Context(), acc.UID, true); rErr == nil {
				acc = updated
			}
		}

		resp, err := s.doUpstreamChat(r.Context(), acc, cfg.CNChatUpstream, payload, sessionKey, turnRequestID)
		if err != nil {
			release()
			tried[acc.UID] = true
			lastErr = err.Error()
			lastStatus = http.StatusBadGateway
			s.pool.NoteError(acc.UID, lastErr)
			continue
		}

		if resp.StatusCode == http.StatusUnauthorized && acc.RefreshToken != "" && !refreshed[acc.UID] {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			refreshed[acc.UID] = true
			if _, rErr := s.pool.Refresh(r.Context(), acc.UID, true); rErr == nil {
				release()
				attempt--
				continue
			}
			release()
			tried[acc.UID] = true
			lastErr = "上游返回 401 且自动刷新失败"
			lastStatus = http.StatusUnauthorized
			continue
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
					Stream:      clientStream,
					Error:       "11140 封禁，已立即停手防连坐",
				})
				writeJSONError(w, http.StatusForbidden, "account_restricted", "上游风控封禁 (11140)，已停止换号并暂停该区域派发")
				return
			}
			if resp.StatusCode == http.StatusPaymentRequired || strings.Contains(errText, `"14018"`) || strings.Contains(errText, `:14018`) {
				s.pool.NoteBalanceExhausted(acc.UID, errText)
				release()
				tried[acc.UID] = true
				continue
			}
			if resp.StatusCode == http.StatusTooManyRequests {
				wait := parseRetryAfter(resp.Header.Get("Retry-After"))
				s.pool.NoteModelCooldown(acc.UID, upstreamModel, wait, errText)
				release()
				tried[acc.UID] = true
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
		s.pool.NoteSuccess(acc.UID, upstreamModel)

		var pt, ct int
		var streamErr error
		if clientStream {
			pt, ct, streamErr = streamSSEPassthrough(w, resp.Body)
		} else {
			var out map[string]any
			out, pt, ct, streamErr = aggregateSSE(resp.Body, reqModel)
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
			Model:            upstreamModel,
			Realm:            realm,
			UID:              acc.UID,
			AccountName:      acc.Nickname,
			Status:           status,
			LatencyMs:        time.Since(start).Milliseconds(),
			PromptTokens:     pt,
			CompletionTokens: ct,
			Stream:           clientStream,
			Error:            errMsg,
		})
		return
	}

	s.recordRequest(RequestLog{
		Model:     upstreamModel,
		Realm:     realm,
		Status:    lastStatus,
		LatencyMs: time.Since(start).Milliseconds(),
		Stream:    clientStream,
		Error:     lastErr,
	})
	if lastErr == "" {
		lastErr = "没有可用账号"
	}
	writeJSONError(w, lastStatus, "service_unavailable", lastErr)
}

func (s *Server) doUpstreamChat(ctx context.Context, acc *store.Account, cnOverride string, payload map[string]any, sessionKey, turnRequestID string) (*http.Response, error) {
	convID := protocol.DeriveConversationID(acc.UID, sessionKey)
	bodyBytes, err := protocol.BuildChatBody(payload, acc.ClientVersion, convID)
	if err != nil {
		return nil, err
	}
	url := protocol.UpstreamBase(acc.Realm, cnOverride) + protocol.ChatPath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header = protocol.BuildChatHeaders(protocol.ChatHeaderParams{
		Realm:          acc.Realm,
		Domain:         acc.Domain,
		UID:            acc.UID,
		AccessToken:    acc.AccessToken,
		EnterpriseID:   acc.EnterpriseID,
		ClientVersion:  acc.ClientVersion,
		ClientPlatform: acc.ClientPlatform,
		ClientProduct:  acc.ClientProduct,
		OS:             acc.OS,
		Arch:           acc.Arch,
		DeviceToken:    acc.DeviceToken,
		ConversationID: convID,
		TurnRequestID:  turnRequestID,
	})
	cl, err := s.pool.ClientFor(acc, 5*time.Minute)
	if err != nil {
		return nil, err
	}
	resp, err := cl.Do(req)
	if err != nil {
		return nil, err
	}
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
	return resp, nil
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

func streamSSEPassthrough(w http.ResponseWriter, body io.Reader) (promptTokens, completionTokens int, err error) {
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
				var chunk struct {
					Usage *struct {
						PromptTokens     int `json:"prompt_tokens"`
						CompletionTokens int `json:"completion_tokens"`
					} `json:"usage"`
				}
				if json.Unmarshal([]byte(data), &chunk) == nil && chunk.Usage != nil {
					if chunk.Usage.PromptTokens > 0 {
						promptTokens = chunk.Usage.PromptTokens
					}
					if chunk.Usage.CompletionTokens > 0 {
						completionTokens = chunk.Usage.CompletionTokens
					}
				}
			}
			_, _ = io.WriteString(w, "data: "+data+"\n\n")
			if flusher != nil {
				flusher.Flush()
			}
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, ":") && !strings.HasPrefix(trimmed, "event:") && !strings.HasPrefix(trimmed, "id:") && !strings.HasPrefix(trimmed, "retry:") {
			nonDataLines = append(nonDataLines, trimmed)
		}
	}
	if sErr := scanner.Err(); sErr != nil {
		return promptTokens, completionTokens, sErr
	}
	if dataChunks == 0 && len(nonDataLines) > 0 {
		rawErr := strings.Join(nonDataLines, " ")
		if looksLikeJSONError(rawErr) {
			err := fmt.Errorf("上游在 200 响应中返回非 SSE 错误: %s", shortErr(rawErr))
			writeJSONError(w, http.StatusBadGateway, "upstream_error", err.Error())
			return promptTokens, completionTokens, err
		}
	}
	ensureSSEHeaders()
	return promptTokens, completionTokens, nil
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
	ID       string
	Type     string
	Name     string
	Args     strings.Builder
}

func aggregateSSE(body io.Reader, clientModel string) (map[string]any, int, int, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64<<10), 4<<20)

	var id, finishReason string
	var created int64
	var content, reasoning strings.Builder
	toolCalls := make(map[int]*aggToolCall)
	var toolOrder []int
	var pt, ct int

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
			if f, ok := u["prompt_tokens"].(float64); ok && int(f) > 0 {
				pt = int(f)
			}
			if f, ok := u["completion_tokens"].(float64); ok && int(f) > 0 {
				ct = int(f)
			}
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
		return nil, pt, ct, err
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
		"usage": map[string]any{
			"prompt_tokens":     pt,
			"completion_tokens": ct,
			"total_tokens":      pt + ct,
		},
	}, pt, ct, nil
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
		raw, _ := json.Marshal(msgs[i])
		b.Write(raw)
	}
	if b.Len() == 0 {
		return ""
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:8])
}

func parseRetryAfter(val string) time.Duration {
	s := strings.TrimSpace(val)
	if s == "" {
		return 60 * time.Second
	}
	if sec, err := strconv.Atoi(s); err == nil && sec > 0 {
		if sec > 3600 {
			sec = 3600
		}
		return time.Duration(sec) * time.Second
	}
	return 60 * time.Second
}

func shortErr(s string) string {
	t := strings.TrimSpace(s)
	r := []rune(t)
	if len(r) > 180 {
		return string(r[:180]) + "…"
	}
	return t
}
