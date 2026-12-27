package protocol

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	CLIVersion          = "2.192.0"
	SDKVersion          = "7.39.0"
	NodeVersion         = "v22.21.1"
	ClientProduct       = "CodeBuddy"
	FeatureModule       = "cli_local"
	AgentCore           = "agent-cli"
	AgentRuntime        = "other"
	TuringClientFailure = "-100005"

	CNDefaultBase       = "https://copilot.tencent.com"
	IntlDefaultBase     = "https://www.workbuddy.ai"
	CNDefaultDomain     = "copilot.tencent.com"
	IntlDefaultDomain   = "www.workbuddy.ai"
	ChatPath            = "/v2/chat/completions"
	RefreshPath         = "/v2/plugin/auth/token/refresh"
	ResourceSummaryPath = "/billing/meter/get-user-resource-summary"
)

var procStartMs = time.Now().UnixMilli()

var cliBodyDropFields = []string{
	"metadata",
	"conversation_id",
	"previous_response_id",
	"store",
	"prompt_cache_retention",
}

func DefaultDomain(realm string) string {
	if strings.EqualFold(strings.TrimSpace(realm), "intl") {
		return IntlDefaultDomain
	}
	return CNDefaultDomain
}

func UpstreamBase(realm, cnOverride string) string {
	if strings.EqualFold(strings.TrimSpace(realm), "intl") {
		return IntlDefaultBase
	}
	if ov := strings.TrimRight(strings.TrimSpace(cnOverride), "/"); ov != "" {
		return ov
	}
	return CNDefaultBase
}

func RealmFromHint(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
		s = strings.ToLower(u.Hostname())
	}
	for _, dom := range []string{"copilot.tencent.com", "codebuddy.cn", "workbuddy.cn"} {
		if s == dom || strings.HasSuffix(s, "."+dom) {
			return "cn"
		}
	}
	for _, dom := range []string{"workbuddy.ai", "codebuddy.ai"} {
		if s == dom || strings.HasSuffix(s, "."+dom) {
			return "intl"
		}
	}
	return ""
}

func NormalizePlatform(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "win32", "windows", "win":
		return "windows"
	case "darwin", "macos", "mac":
		return "macos"
	case "linux":
		return "linux"
	default:
		return "linux"
	}
}

func StainlessOS(raw string) string {
	switch NormalizePlatform(raw) {
	case "windows":
		return "Windows"
	case "macos":
		return "MacOS"
	default:
		return "Linux"
	}
}

func StainlessArch(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "aarch64", "arm64":
		return "arm64"
	case "i386", "i686", "ia32", "386":
		return "ia32"
	default:
		return "x64"
	}
}

func SanitizeHeader(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 32 && c != 127 {
			b.WriteByte(c)
		}
	}
	return strings.TrimSpace(b.String())
}

func NewHexID(nBytes int) string {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
		return hex.EncodeToString(sum[:nBytes])
	}
	return hex.EncodeToString(buf)
}

func UUIDv7() string {
	ms := uint64(time.Now().UnixMilli()) & 0xFFFFFFFFFFFF
	var b [16]byte
	_, _ = rand.Read(b[6:])
	b[0] = byte(ms >> 40)
	b[1] = byte(ms >> 32)
	b[2] = byte(ms >> 24)
	b[3] = byte(ms >> 16)
	b[4] = byte(ms >> 8)
	b[5] = byte(ms)
	b[6] = (b[6] & 0x0F) | 0x70
	b[8] = (b[8] & 0x3F) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func DeriveConversationID(uid, sessionKey string) string {
	key := strings.TrimSpace(sessionKey)
	if key == "" {
		return UUIDv7()
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(uid) + "|" + key))
	var b [16]byte
	copy(b[:], sum[:16])
	b[6] = (b[6] & 0x0F) | 0x40
	b[8] = (b[8] & 0x3F) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func ContextWindowID(seed string) string {
	ts := uint64(procStartMs) & 0xFFFFFFFFFFFF
	sum := sha256.Sum256([]byte(seed))
	var b [16]byte
	copy(b[:], sum[:16])
	b[0] = byte(ts >> 40)
	b[1] = byte(ts >> 32)
	b[2] = byte(ts >> 24)
	b[3] = byte(ts >> 16)
	b[4] = byte(ts >> 8)
	b[5] = byte(ts)
	b[6] = (b[6] & 0x0F) | 0x70
	b[8] = (b[8] & 0x3F) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func ApplyTraceHeaders(h http.Header, withParent bool) {
	trace := NewHexID(16)
	span := NewHexID(8)
	h.Set("X-Trace-ID", trace)
	h["traceparent"] = []string{"00-" + trace + "-" + span + "-01"}
	h.Set("X-B3-TraceId", trace)
	h.Set("X-B3-SpanId", span)
	h.Set("X-B3-Sampled", "1")
	if withParent {
		parent := NewHexID(8)
		h.Set("X-B3-ParentSpanId", parent)
		h["b3"] = []string{trace + "-" + span + "-1-" + parent}
		return
	}
	h["b3"] = []string{trace + "-" + span + "-1"}
}

// ApplyTuringHeaders follows official @tencent-ai/codebuddy-code@2.192.0 rules:
// - Own per-account device token -> X-Device-Token
// - Windows/macOS without token -> X-Device-Token-Error: -100005
// - Linux (no official native binary in vendor/turing/) -> emit neither header.
func ApplyTuringHeaders(h http.Header, clientPlatform, ownDeviceToken string) {
	tok := SanitizeHeader(ownDeviceToken)
	if tok != "" {
		h.Set("X-Device-Token", tok)
		return
	}
	plat := NormalizePlatform(clientPlatform)
	if plat == "windows" || plat == "macos" {
		h.Set("X-Device-Token-Error", TuringClientFailure)
	}
}

type ChatHeaderParams struct {
	Realm          string
	Domain         string
	UID            string
	AccessToken    string
	EnterpriseID   string
	ClientVersion  string
	ClientPlatform string
	ClientProduct  string
	OS             string
	Arch           string
	DeviceToken    string
	ConversationID string
	TurnRequestID  string
}

func BuildChatHeaders(p ChatHeaderParams) http.Header {
	ver := SanitizeHeader(p.ClientVersion)
	if ver == "" {
		ver = CLIVersion
	}
	platSrc := p.ClientPlatform
	if strings.TrimSpace(platSrc) == "" {
		platSrc = p.OS
	}
	plat := NormalizePlatform(platSrc)
	osSrc := p.OS
	if strings.TrimSpace(osSrc) == "" {
		osSrc = plat
	}
	prod := SanitizeHeader(p.ClientProduct)
	if prod == "" {
		prod = ClientProduct
	}
	domain := SanitizeHeader(p.Domain)
	if domain == "" {
		domain = DefaultDomain(p.Realm)
	}
	conv := SanitizeHeader(p.ConversationID)
	if conv == "" {
		conv = UUIDv7()
	}
	turn := SanitizeHeader(p.TurnRequestID)
	if turn == "" {
		turn = NewHexID(16)
	}
	msg := NewHexID(16)
	privateData := "false"
	if strings.TrimSpace(p.EnterpriseID) != "" {
		privateData = "true"
	}

	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set("Content-Encoding", "gzip")
	h.Set("Accept", "text/event-stream")
	h.Set("Accept-Encoding", "gzip")
	h.Set("Authorization", "Bearer "+SanitizeHeader(p.AccessToken))
	h.Set("User-Agent", "CLI/"+ver+" "+prod+"/"+ver)
	h.Set("X-User-Id", SanitizeHeader(p.UID))
	h.Set("X-Domain", domain)
	h.Set("X-Product", "SaaS")
	h.Set("X-Agent-Intent", "craft")
	h.Set("X-Agent-Purpose", "conversation")
	h.Set("X-Agent-Runtime", AgentRuntime)
	h.Set("X-Agent-Core", AgentCore)
	h.Set("X-Agent-Type", "main")
	h.Set("X-Feature-Module", FeatureModule)
	h.Set("X-IDE-Type", "CLI")
	h.Set("X-IDE-Name", "CLI")
	h.Set("X-IDE-Version", ver)
	h.Set("X-Client-Version", ver)
	h.Set("X-Client-Platform", plat)
	h.Set("X-Client-Product", prod)
	h.Set("X-Private-Data", privateData)
	h.Set("X-Conversation-ID", conv)
	h.Set("X-Conversation-Request-ID", turn)
	h.Set("X-Root-Request-ID", turn)
	h.Set("X-Conversation-Message-ID", msg)
	h.Set("X-Request-ID", msg)
	if ent := SanitizeHeader(p.EnterpriseID); ent != "" {
		h.Set("X-Enterprise-Id", ent)
		h.Set("X-Tenant-Id", ent)
	}
	// Preserve lowercase OpenAI Node SDK 7.39.0 header names on the wire.
	h["x-stainless-lang"] = []string{"js"}
	h["x-stainless-package-version"] = []string{SDKVersion}
	h["x-stainless-os"] = []string{StainlessOS(osSrc)}
	h["x-stainless-arch"] = []string{StainlessArch(p.Arch)}
	h["x-stainless-runtime"] = []string{"node"}
	h["x-stainless-runtime-version"] = []string{NodeVersion}
	h["x-stainless-retry-count"] = []string{"0"}
	h["x-stainless-timeout"] = []string{"1200"}

	ApplyTuringHeaders(h, plat, p.DeviceToken)
	ApplyTraceHeaders(h, true)
	return h
}

type RefreshHeaderParams struct {
	Realm             string
	Domain            string
	UID               string
	RefreshToken      string
	EnterpriseID      string
	ClientVersion     string
	ClientPlatform    string
	ClientProduct     string
	OS                string
	AuthRefreshSource string
	DeviceToken       string
}

func BuildRefreshHeaders(p RefreshHeaderParams) http.Header {
	ver := SanitizeHeader(p.ClientVersion)
	if ver == "" {
		ver = CLIVersion
	}
	platSrc := p.ClientPlatform
	if strings.TrimSpace(platSrc) == "" {
		platSrc = p.OS
	}
	plat := NormalizePlatform(platSrc)
	prod := SanitizeHeader(p.ClientProduct)
	if prod == "" {
		prod = ClientProduct
	}
	src := SanitizeHeader(p.AuthRefreshSource)
	if src == "" {
		src = "plugin"
	}
	domain := SanitizeHeader(p.Domain)
	if domain == "" {
		domain = DefaultDomain(p.Realm)
	}
	lang := "zh-CN"
	if strings.EqualFold(strings.TrimSpace(p.Realm), "intl") {
		lang = "en-US"
	}

	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set("Accept", "application/json, text/plain, */*")
	h.Set("Accept-Encoding", "gzip")
	h.Set("Accept-Language", lang)
	h.Set("User-Agent", "CLI/"+ver)
	h.Set("X-User-Id", SanitizeHeader(p.UID))
	h.Set("X-Domain", domain)
	h.Set("X-Product", "SaaS")
	h.Set("X-Refresh-Token", SanitizeHeader(p.RefreshToken))
	h.Set("X-Auth-Refresh-Source", src)
	h.Set("X-IDE-Type", "CLI")
	h.Set("X-IDE-Name", "CLI")
	h.Set("X-IDE-Version", ver)
	h.Set("X-Client-Version", ver)
	h.Set("X-Client-Platform", plat)
	h.Set("X-Client-Product", prod)
	if ent := SanitizeHeader(p.EnterpriseID); ent != "" {
		h.Set("X-Enterprise-Id", ent)
		h.Set("X-Tenant-Id", ent)
	} else {
		h.Set("X-No-Enterprise-Id", "true")
	}
	ApplyTuringHeaders(h, plat, p.DeviceToken)
	ApplyTraceHeaders(h, false)
	return h
}

type BillingHeaderParams struct {
	Realm          string
	Domain         string
	UID            string
	AccessToken    string
	EnterpriseID   string
	ClientVersion  string
	ClientPlatform string
	ClientProduct  string
	OS             string
}

func BuildBillingHeaders(p BillingHeaderParams) http.Header {
	ver := SanitizeHeader(p.ClientVersion)
	if ver == "" {
		ver = CLIVersion
	}
	platSrc := p.ClientPlatform
	if strings.TrimSpace(platSrc) == "" {
		platSrc = p.OS
	}
	plat := NormalizePlatform(platSrc)
	prod := SanitizeHeader(p.ClientProduct)
	if prod == "" {
		prod = ClientProduct
	}
	domain := SanitizeHeader(p.Domain)
	if domain == "" {
		domain = DefaultDomain(p.Realm)
	}
	lang := "zh-CN"
	if strings.EqualFold(strings.TrimSpace(p.Realm), "intl") {
		lang = "en-US"
	}

	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set("Accept", "application/json, text/plain, */*")
	h.Set("Accept-Encoding", "gzip")
	h.Set("Accept-Language", lang)
	h.Set("User-Agent", "CLI/"+ver)
	h.Set("Authorization", "Bearer "+SanitizeHeader(p.AccessToken))
	h.Set("X-User-Id", SanitizeHeader(p.UID))
	h.Set("X-Domain", domain)
	h.Set("X-Product", "SaaS")
	h.Set("X-IDE-Type", "CLI")
	h.Set("X-IDE-Name", "CLI")
	h.Set("X-IDE-Version", ver)
	h.Set("X-Client-Version", ver)
	h.Set("X-Client-Platform", plat)
	h.Set("X-Client-Product", prod)
	if ent := SanitizeHeader(p.EnterpriseID); ent != "" {
		h.Set("X-Enterprise-Id", ent)
		h.Set("X-Tenant-Id", ent)
	} else {
		h.Set("X-No-Enterprise-Id", "true")
	}
	ApplyTraceHeaders(h, false)
	return h
}

func BuildChatBody(rawBody map[string]any, cliVer, convID string) ([]byte, error) {
	data := make(map[string]any, len(rawBody)+4)
	for k, v := range rawBody {
		data[k] = v
	}
	for _, drop := range cliBodyDropFields {
		delete(data, drop)
	}
	data["cache_retention"] = "long"
	// Always request upstream streaming so we can cleanly pass through or aggregate SSE.
	data["stream"] = true
	if _, has := data["reasoning_summary"]; !has && reasoningRequested(data) {
		data["reasoning_summary"] = "auto"
	}
	if _, has := data["extra_vars"]; !has {
		ver := strings.TrimSpace(cliVer)
		if ver == "" {
			ver = CLIVersion
		}
		hmRaw, _ := json.Marshal(struct {
			SchemaVersion   int            `json:"schemaVersion"`
			HarnessVersion  string         `json:"harnessVersion"`
			StepIndex       int            `json:"stepIndex"`
			ContextWindowID string         `json:"contextWindowId"`
			Agent           map[string]int `json:"agent"`
		}{
			SchemaVersion:   1,
			HarnessVersion:  ver,
			StepIndex:       0,
			ContextWindowID: ContextWindowID(convID),
			Agent:           map[string]int{"depth": 0},
		})
		data["extra_vars"] = map[string]any{
			"initiator":       messageInitiator(data),
			"interactionType": "chat",
			"harnessMetadata": string(hmRaw),
		}
	}
	plain, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(plain); err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func reasoningRequested(data map[string]any) bool {
	if th, ok := data["thinking"].(map[string]any); ok {
		t := strings.ToLower(strings.TrimSpace(fmt.Sprint(th["type"])))
		if t == "disabled" {
			return false
		}
		if t == "enabled" {
			return true
		}
	}
	isActive := func(v any) bool {
		s, ok := v.(string)
		if !ok {
			return false
		}
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "", "none", "off", "disabled", "disable":
			return false
		default:
			return true
		}
	}
	if isActive(data["reasoning_effort"]) || isActive(data["reasoningEffort"]) {
		return true
	}
	if r, ok := data["reasoning"].(map[string]any); ok && isActive(r["effort"]) {
		return true
	}
	return false
}

func messageInitiator(data map[string]any) string {
	msgs, ok := data["messages"].([]any)
	if !ok {
		return "user"
	}
	for i := len(msgs) - 1; i >= 0; i-- {
		m, ok := msgs[i].(map[string]any)
		if !ok {
			continue
		}
		role := strings.ToLower(strings.TrimSpace(fmt.Sprint(m["role"])))
		if role == "system" {
			continue
		}
		if role == "tool" || role == "assistant" {
			return "agent"
		}
		if parts, ok := m["content"].([]any); ok {
			for _, part := range parts {
				if pm, ok := part.(map[string]any); ok && strings.EqualFold(fmt.Sprint(pm["type"]), "tool_result") {
					return "agent"
				}
			}
		}
		return "user"
	}
	return "user"
}

// PreviewHeaders returns a redacted snapshot suitable for the dashboard inspector drawer.
func PreviewHeaders(p ChatHeaderParams) map[string]string {
	cp := p
	if len(cp.AccessToken) > 12 {
		cp.AccessToken = cp.AccessToken[:6] + "…" + cp.AccessToken[len(cp.AccessToken)-4:]
	} else if cp.AccessToken != "" {
		cp.AccessToken = "***"
	}
	h := BuildChatHeaders(cp)
	out := make(map[string]string, len(h))
	for k, vals := range h {
		if len(vals) > 0 {
			out[k] = vals[0]
		}
	}
	return out
}
