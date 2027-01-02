package protocol

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
)

// WorkBuddy desktop (CN) protocol, mirrored from the official desktop client
// traffic (see magpie's workbuddy plugin): same domain/UA/IDE headers as the
// desktop app, no Turing device token at all.
const (
	DesktopOrigin  = "https://www.workbuddy.cn"
	DesktopDomain  = "www.workbuddy.cn"
	DesktopVersion = "5.13.1"
	DesktopUA      = "WorkBuddy/5.13.1 WorkBuddy/5.13.1 CLI/2.185.0"
	DesktopNodeVer = "v22.21.1"
)

func desktopBaseURL(override string) string {
	if ov := strings.TrimRight(strings.TrimSpace(override), "/"); ov != "" {
		return ov
	}
	return DesktopOrigin
}

func DesktopChatURL() string    { return DesktopOrigin + ChatPath }
func DesktopRefreshURL() string { return DesktopOrigin + RefreshPath }
func DesktopBillingURL() string { return DesktopOrigin + ResourceSummaryPath }

func DesktopChatURLWithOverride(override string) string {
	return desktopBaseURL(override) + ChatPath
}

func DesktopRefreshURLWithOverride(override string) string {
	return desktopBaseURL(override) + RefreshPath
}

func DesktopBillingURLWithOverride(override string) string {
	return desktopBaseURL(override) + ResourceSummaryPath
}

// BuildDesktopChatBody mirrors the WorkBuddy desktop outbound body: no CLI
// harness fields, stream_options.include_usage, a leading system message, and
// an account-scoped prompt_cache_key (same shape as the desktop traffic).
func BuildDesktopChatBody(rawBody map[string]any, uid, conversation string) ([]byte, error) {
	data := make(map[string]any, len(rawBody)+4)
	for k, v := range rawBody {
		data[k] = v
	}
	for _, drop := range cliBodyDropFields {
		delete(data, drop)
	}
	delete(data, "cache_retention")
	delete(data, "extra_vars")
	data["stream"] = true
	if _, has := data["stream_options"]; !has {
		data["stream_options"] = map[string]any{"include_usage": true}
	}
	if msgs, ok := data["messages"]; ok {
		data["messages"] = SanitizeMessages(msgs)
		if list, ok := data["messages"].([]any); ok && len(list) > 0 {
			hasSys := false
			if first, ok := list[0].(map[string]any); ok {
				if role, _ := first["role"].(string); strings.EqualFold(strings.TrimSpace(role), "system") {
					hasSys = true
				}
			}
			if !hasSys {
				sys := map[string]any{"role": "system", "content": "You are a helpful AI assistant."}
				data["messages"] = append([]any{sys}, list...)
			}
		}
	}
	if tools, ok := data["tools"]; ok {
		data["tools"] = SanitizeTools(tools)
	}
	if _, has := data["reasoning_summary"]; !has && reasoningRequested(data) {
		data["reasoning_summary"] = "auto"
	}
	if _, has := data["prompt_cache_key"]; !has {
		data["prompt_cache_key"] = desktopCacheKey(uid, conversation)
	}
	return json.Marshal(data)
}

func desktopCacheKey(uid, conversation string) string {
	uid8 := uid
	if len(uid8) > 8 {
		uid8 = uid8[:8]
	}
	if uid8 == "" {
		uid8 = "-"
	}
	sum := sha256.Sum256([]byte(uid + "|" + conversation))
	return "wb2a-" + uid8 + "-" + hex.EncodeToString(sum[:16])
}

func desktopDeviceName(deviceID string) string {
	var b strings.Builder
	for _, r := range deviceID {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			b.WriteRune(r)
		}
		if b.Len() >= 8 {
			break
		}
	}
	if b.Len() == 0 {
		return "workbuddy-desktop"
	}
	return "win-" + b.String()
}

func applyDesktopDeviceHeaders(h http.Header, deviceID, machineID string) {
	if id := SanitizeHeader(deviceID); id != "" {
		h.Set("X-Device-Id", id)
		h.Set("X-Channel-Device-Id", id)
		h.Set("X-Device-Name", desktopDeviceName(id))
	}
	if mid := SanitizeHeader(machineID); mid != "" {
		h.Set("X-Machine-Id", mid)
	}
}

type DesktopChatHeaderParams struct {
	Domain         string
	UID            string
	AccessToken    string
	EnterpriseID   string
	Arch           string
	DeviceID       string
	MachineID      string
	ConversationID string
	TurnRequestID  string
	MessageID      string
}

// BuildDesktopChatHeaders mirrors the desktop client's chat request headers.
func BuildDesktopChatHeaders(p DesktopChatHeaderParams) http.Header {
	conv := SanitizeHeader(p.ConversationID)
	if conv == "" {
		conv = UUIDv7()
	}
	turn := SanitizeHeader(p.TurnRequestID)
	if turn == "" {
		turn = UUIDv7Hex()
	}
	msg := SanitizeHeader(p.MessageID)
	if msg == "" {
		msg = UUIDv7Hex()
	}
	domain := SanitizeHeader(p.Domain)
	if domain == "" {
		domain = DesktopDomain
	}
	arch := SanitizeHeader(p.Arch)
	if arch == "" {
		arch = "x64"
	}

	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set("Accept", "text/event-stream")
	h.Set("Accept-Encoding", "gzip")
	h.Set("Authorization", "Bearer "+SanitizeHeader(p.AccessToken))
	h.Set("User-Agent", DesktopUA)
	if uid := SanitizeHeader(p.UID); uid != "" {
		h.Set("X-User-Id", uid)
	}
	h.Set("X-Domain", domain)
	h.Set("X-Product", "SaaS")
	h.Set("X-IDE-Type", "WorkBuddy")
	h.Set("X-IDE-Name", "WorkBuddy")
	h.Set("X-IDE-Version", DesktopVersion)
	h.Set("X-Agent-Intent", "craft")
	h.Set("X-Agent-Purpose", "conversation")
	h.Set("X-Agent-Type", "main")
	h.Set("X-Agent-Runtime", "local-agent")
	h.Set("X-Private-Data", "true")
	h.Set("X-Requested-With", "XMLHttpRequest")
	h.Set("X-Stainless-Retry-Count", "0")
	h.Set("X-Stainless-Timeout", "1200")
	h.Set("X-Stainless-Lang", "js")
	h.Set("X-Stainless-Package-Version", SDKVersion)
	h.Set("X-Stainless-OS", "Windows")
	h.Set("X-Stainless-Arch", arch)
	h.Set("X-Stainless-Runtime", "node")
	h.Set("X-Stainless-Runtime-Version", DesktopNodeVer)
	h.Set("X-Conversation-ID", conv)
	h.Set("X-Conversation-Request-ID", turn)
	h.Set("X-Root-Request-ID", turn)
	h.Set("X-Conversation-Message-ID", msg)
	h.Set("X-Request-ID", msg)
	if ent := SanitizeHeader(p.EnterpriseID); ent != "" {
		h.Set("X-Enterprise-Id", ent)
		h.Set("X-Tenant-Id", ent)
	}
	applyDesktopDeviceHeaders(h, p.DeviceID, p.MachineID)
	ApplyTraceHeaders(h, true)
	return h
}

type DesktopRefreshHeaderParams struct {
	Domain        string
	UID           string
	AccessToken   string
	RefreshToken  string
	EnterpriseID  string
	DeviceID      string
	MachineID     string
	RequestID     string
	RequestedWith bool
}

// BuildDesktopRefreshHeaders mirrors headers::refresh for a desktop account:
// framework headers + Authorization + X-Auth-Refresh-Source: plugin +
// X-Refresh-Token, with the same device headers bound at login.
func BuildDesktopRefreshHeaders(p DesktopRefreshHeaderParams) http.Header {
	domain := SanitizeHeader(p.Domain)
	if domain == "" {
		domain = DesktopDomain
	}
	reqID := SanitizeHeader(p.RequestID)
	if reqID == "" {
		reqID = NewHexID(16)
	}
	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set("Accept", "application/json, text/plain, */*")
	h.Set("Accept-Encoding", "gzip")
	h.Set("User-Agent", DesktopUA)
	h.Set("X-Requested-With", "XMLHttpRequest")
	h.Set("X-Request-ID", reqID)
	h.Set("X-Product", "SaaS")
	if at := SanitizeHeader(p.AccessToken); at != "" {
		h.Set("Authorization", "Bearer "+at)
	}
	if uid := SanitizeHeader(p.UID); uid != "" {
		h.Set("X-User-Id", uid)
	}
	h.Set("X-Domain", domain)
	if ent := SanitizeHeader(p.EnterpriseID); ent != "" {
		h.Set("X-Enterprise-Id", ent)
		h.Set("X-Tenant-Id", ent)
	}
	h.Set("X-Auth-Refresh-Source", "plugin")
	h.Set("X-Refresh-Token", SanitizeHeader(p.RefreshToken))
	applyDesktopDeviceHeaders(h, p.DeviceID, p.MachineID)
	return h
}

type DesktopBillingHeaderParams struct {
	Domain       string
	UID          string
	AccessToken  string
	EnterpriseID string
	DeviceID     string
	MachineID    string
}

// BuildDesktopBillingHeaders mirrors headers::billing for a desktop account.
func BuildDesktopBillingHeaders(p DesktopBillingHeaderParams) http.Header {
	domain := SanitizeHeader(p.Domain)
	if domain == "" {
		domain = DesktopDomain
	}
	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set("Accept", "application/json, text/plain, */*")
	h.Set("Accept-Encoding", "gzip")
	h.Set("Accept-Language", "zh-CN")
	h.Set("User-Agent", DesktopUA)
	h.Set("X-Requested-With", "XMLHttpRequest")
	h.Set("X-Request-ID", NewHexID(16))
	h.Set("X-Product", "SaaS")
	if at := SanitizeHeader(p.AccessToken); at != "" {
		h.Set("Authorization", "Bearer "+at)
	}
	if uid := SanitizeHeader(p.UID); uid != "" {
		h.Set("X-User-Id", uid)
	}
	h.Set("X-Domain", domain)
	if ent := SanitizeHeader(p.EnterpriseID); ent != "" {
		h.Set("X-Enterprise-Id", ent)
		h.Set("X-Tenant-Id", ent)
	}
	applyDesktopDeviceHeaders(h, p.DeviceID, p.MachineID)
	return h
}

// PreviewDesktopHeaders returns a redacted snapshot of desktop chat headers
// for the dashboard inspector drawer.
func PreviewDesktopHeaders(p DesktopChatHeaderParams) map[string]string {
	cp := p
	cp.AccessToken = redactSecret(cp.AccessToken)
	return headersToPreviewMap(BuildDesktopChatHeaders(cp))
}
