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
	"unicode/utf8"
)

const (
	CLIVersion           = "2.192.0"
	SDKVersion           = "7.39.0"
	NodeVersion          = "v22.21.1"
	ClientProduct        = "CodeBuddy"
	FeatureModule        = "cli_local"
	AgentCore            = "agent-cli"
	AgentRuntime         = "other"
	TuringClientFailure  = "-100005"
	CNDefaultBase        = "https://copilot.tencent.com"
	IntlDefaultBase      = "https://www.workbuddy.ai"
	CNDefaultDomain      = "copilot.tencent.com"
	IntlDefaultDomain    = "www.workbuddy.ai"
	ChatPath             = "/v2/chat/completions"
	ConfigPath           = "/v3/config"
	RefreshPath          = "/v2/plugin/auth/token/refresh"
	SessionReportPath    = "/v2/plugin/auth/sessions/report"
	SessionHeartbeatPath = "/v2/plugin/auth/sessions/heartbeat"
	ResourceSummaryPath  = "/billing/meter/get-user-resource-summary"
)

var procStartMs = time.Now().UnixMilli()

var cliBodyDropFields = []string{
	"metadata",
	"conversation_id",
	"previous_response_id",
	"store",
	"prompt_cache_retention",
	"service_tier",
}

func DefaultDomain(realm string) string {
	if strings.EqualFold(strings.TrimSpace(realm), "intl") {
		return IntlDefaultDomain
	}
	return CNDefaultDomain
}

// UpstreamDomain preserves the session domain verbatim (matching official CLI
// buildAuthHeaders, which sends e.g. "www.codebuddy.cn" as X-Domain).
func UpstreamDomain(realm, rawDomain string) string {
	dom := SanitizeHeader(rawDomain)
	if dom == "" {
		return DefaultDomain(realm)
	}
	return dom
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

// RefreshBase mirrors official CLI resolveRefreshTargetForSession:
// when a local override is set (tests/custom gateway), honor it; otherwise pin
// refresh to the account's session domain origin (e.g. https://www.codebuddy.cn).
func RefreshBase(realm, rawDomain, cnOverride string) string {
	if ov := strings.TrimRight(strings.TrimSpace(cnOverride), "/"); ov != "" {
		return ov
	}
	dom := SanitizeHeader(rawDomain)
	if dom != "" && !strings.ContainsAny(dom, "/\\@ \t") {
		if strings.HasPrefix(strings.ToLower(dom), "http://") || strings.HasPrefix(strings.ToLower(dom), "https://") {
			if u, err := url.Parse(dom); err == nil && u.Host != "" {
				return u.Scheme + "://" + u.Host
			}
		}
		return "https://" + dom
	}
	return UpstreamBase(realm, "")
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

// EncodeDeviceNameHeader mirrors official CLI encodeDeviceNameHeader:
// trim, cap at 64 Unicode code points, percent-encode like JS encodeURIComponent.
func EncodeDeviceNameHeader(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if utf8.RuneCountInString(s) > 64 {
		runes := []rune(s)
		s = string(runes[:64])
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '!' || c == '~' || c == '*' || c == '\'' || c == '(' || c == ')' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func NewHexID(nBytes int) string {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
		return hex.EncodeToString(sum[:nBytes])
	}
	return hex.EncodeToString(buf)
}

func UUIDv4() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
		copy(b[:], sum[:16])
	}
	b[6] = (b[6] & 0x0F) | 0x40
	b[8] = (b[8] & 0x3F) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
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

// UUIDv7Hex returns a 32-char lowercase UUIDv7 without dashes, matching the
// official CLI's X-Conversation-Request-ID / X-Conversation-Message-ID format.
func UUIDv7Hex() string {
	return strings.ReplaceAll(UUIDv7(), "-", "")
}

func DeriveConversationID(uid, sessionKey string) string {
	key := strings.TrimSpace(sessionKey)
	if key == "" {
		return UUIDv7()
	}
	ts := uint64(procStartMs) & 0xFFFFFFFFFFFF
	sum := sha256.Sum256([]byte(strings.TrimSpace(uid) + "|" + key))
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
// - Own per-account / live device token -> X-Device-Token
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

// AlignPlatformForDeviceToken keeps X-Client-Platform and x-stainless-os consistent
// when a real Turing X-Device-Token is attached to an account originally stored as linux
// (official CodeBuddy CLI ships native Turing SDK only on win32-x64 / darwin-*).
func AlignPlatformForDeviceToken(clientPlatform, osName, tokenPlatform string, hasToken bool) (string, string) {
	plat := NormalizePlatform(fallbackPlatformStr(clientPlatform, osName))
	if !hasToken || plat != "linux" {
		if strings.TrimSpace(osName) == "" {
			return plat, plat
		}
		return plat, osName
	}
	target := NormalizePlatform(tokenPlatform)
	if target != "windows" && target != "macos" {
		target = "windows"
	}
	return target, target
}

func fallbackPlatformStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func authUserAgent(prod, ver string) string {
	return prod + "/" + ver + " CLI/" + ver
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
	NodeVersion    string
	DeviceToken    string
	ConversationID string
	TurnRequestID  string
	MessageID      string
	PrivateData    string // optional explicit override ("true" / "false")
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
	nodeVer := SanitizeHeader(p.NodeVersion)
	if nodeVer == "" {
		nodeVer = NodeVersion
	}
	domain := UpstreamDomain(p.Realm, p.Domain)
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
	if priv := SanitizeHeader(p.PrivateData); priv != "" {
		h.Set("X-Private-Data", priv)
	} else if strings.TrimSpace(p.EnterpriseID) != "" {
		h.Set("X-Private-Data", "true")
	}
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
	h["x-stainless-runtime-version"] = []string{nodeVer}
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
	domain := UpstreamDomain(p.Realm, p.Domain)
	lang := "zh-CN"
	if strings.EqualFold(strings.TrimSpace(p.Realm), "intl") {
		lang = "en-US"
	}

	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set("Accept", "application/json, text/plain, */*")
	h.Set("Accept-Encoding", "gzip")
	h.Set("Accept-Language", lang)
	h.Set("User-Agent", authUserAgent(prod, ver))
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

type SessionHeaderParams struct {
	Realm          string
	Domain         string
	UID            string
	AccessToken    string
	EnterpriseID   string
	ClientVersion  string
	ClientPlatform string
	ClientProduct  string
	OS             string
	DeviceID       string
	DeviceName     string
}

func buildSessionBaseHeaders(p SessionHeaderParams) http.Header {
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
	domain := UpstreamDomain(p.Realm, p.Domain)
	lang := "zh-CN"
	if strings.EqualFold(strings.TrimSpace(p.Realm), "intl") {
		lang = "en-US"
	}

	h := make(http.Header)
	h.Set("Accept", "application/json, text/plain, */*")
	h.Set("Accept-Encoding", "gzip")
	h.Set("Accept-Language", lang)
	h.Set("Authorization", "Bearer "+SanitizeHeader(p.AccessToken))
	h.Set("User-Agent", authUserAgent(prod, ver))
	h.Set("X-Domain", domain)
	h.Set("X-Client-Version", ver)
	h.Set("X-Client-Platform", plat)
	h.Set("X-Client-Product", prod)
	if ent := SanitizeHeader(p.EnterpriseID); ent != "" {
		h.Set("X-Enterprise-Id", ent)
		h.Set("X-Tenant-Id", ent)
	}
	ApplyTraceHeaders(h, false)
	return h
}

// BuildSessionReportHeaders attaches X-Device-Id / X-Channel-Device-Id / X-Device-Name
// ONLY for /v2/plugin/auth/sessions/report (matching CliAuthHeaderInterceptor).
func BuildSessionReportHeaders(p SessionHeaderParams) http.Header {
	h := buildSessionBaseHeaders(p)
	if devID := SanitizeHeader(p.DeviceID); devID != "" {
		h.Set("X-Device-Id", devID)
		h.Set("X-Channel-Device-Id", devID)
	}
	if enc := EncodeDeviceNameHeader(p.DeviceName); enc != "" {
		h.Set("X-Device-Name", enc)
	}
	return h
}

// BuildSessionHeartbeatHeaders intentionally omits X-Device-Id / X-Channel-Device-Id /
// X-Device-Name because official CliAuthHeaderInterceptor strips them on non-report paths.
func BuildSessionHeartbeatHeaders(p SessionHeaderParams) http.Header {
	return buildSessionBaseHeaders(p)
}

// BuildConfigHeaders matches official CloudProductManager GET /v3/config headers.
func BuildConfigHeaders(p SessionHeaderParams) http.Header {
	h := buildSessionBaseHeaders(p)
	h.Set("X-User-Id", SanitizeHeader(p.UID))
	h.Set("Connection", "close")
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
	domain := UpstreamDomain(p.Realm, p.Domain)
	lang := "zh-CN"
	if strings.EqualFold(strings.TrimSpace(p.Realm), "intl") {
		lang = "en-US"
	}

	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set("Accept", "application/json, text/plain, */*")
	h.Set("Accept-Encoding", "gzip")
	h.Set("Accept-Language", lang)
	h.Set("User-Agent", authUserAgent(prod, ver))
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

type HarnessMeta struct {
	ConversationID    string
	ContextWindowID   string
	StepIndex         int
	PreviousMessageID string
	Depth             int
}

func BuildChatBody(rawBody map[string]any, cliVer, convID string) ([]byte, error) {
	return BuildChatBodyWithHarness(rawBody, cliVer, HarnessMeta{
		ConversationID:  convID,
		ContextWindowID: ContextWindowID(convID),
	}, true)
}

func BuildChatBodyWithHarness(rawBody map[string]any, cliVer string, hm HarnessMeta, compress bool) ([]byte, error) {
	data := make(map[string]any, len(rawBody)+4)
	for k, v := range rawBody {
		data[k] = v
	}
	for _, drop := range cliBodyDropFields {
		delete(data, drop)
	}
	data["cache_retention"] = "long"
	// Always request upstream streaming with usage so SSE passthrough/aggregation
	// consistently captures prompt/completion/cached token counts.
	data["stream"] = true
	data["stream_options"] = map[string]any{"include_usage": true}
	if msgs, ok := data["messages"]; ok {
		data["messages"] = SanitizeMessages(msgs)
	}
	if tools, ok := data["tools"]; ok {
		data["tools"] = SanitizeTools(tools)
	}
	if _, has := data["reasoning_summary"]; !has && reasoningRequested(data) {
		data["reasoning_summary"] = "auto"
	}
	if _, has := data["extra_vars"]; !has {
		ver := strings.TrimSpace(cliVer)
		if ver == "" {
			ver = CLIVersion
		}
		cwID := strings.TrimSpace(hm.ContextWindowID)
		if cwID == "" {
			cwID = ContextWindowID(hm.ConversationID)
		}
		payload := map[string]any{
			"schemaVersion":   1,
			"harnessVersion":  ver,
			"stepIndex":       hm.StepIndex,
			"contextWindowId": cwID,
			"agent":           map[string]int{"depth": hm.Depth},
		}
		if prev := strings.TrimSpace(hm.PreviousMessageID); prev != "" {
			payload["previous"] = map[string]string{"conversationMessageId": prev}
		}
		hmRaw, _ := json.Marshal(payload)
		data["extra_vars"] = map[string]any{
			"initiator":       messageInitiator(data),
			"interactionType": "prompt",
			"harnessMetadata": string(hmRaw),
		}
	}
	plain, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	if !compress {
		return plain, nil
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
	if len(cp.DeviceToken) > 12 {
		cp.DeviceToken = cp.DeviceToken[:6] + "…" + cp.DeviceToken[len(cp.DeviceToken)-4:]
	} else if cp.DeviceToken != "" {
		cp.DeviceToken = "***"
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
