package store

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"workbuddy2api-pure/internal/config"
	"workbuddy2api-pure/internal/protocol"
)

type CreditSummary struct {
	Remain     float64 `json:"remain"`
	Used       float64 `json:"used"`
	Size       float64 `json:"size"`
	IsPaidUser bool    `json:"isPaidUser"`
	UpdatedAt  int64   `json:"updatedAt"`
}

type CreditHistoryItem struct {
	Remain     float64 `json:"remain"`
	Used       float64 `json:"used"`
	Size       float64 `json:"size"`
	Delta      float64 `json:"delta,omitempty"`
	IsPaidUser bool    `json:"isPaidUser,omitempty"`
	At         int64   `json:"at"`
}

// ModelCap persists an upstream model-level quota/rate-limit reset wall clock
// (e.g. HTTP 429 / code 6004) so cooldowns survive restarts.
type ModelCap struct {
	Code    int    `json:"code,omitempty"`
	Reason  string `json:"reason,omitempty"`
	HitAt   int64  `json:"hitAt"`
	ResetAt int64  `json:"resetAt"`
}

type ModelCooldownView struct {
	Model   string `json:"model"`
	ResetAt int64  `json:"resetAt"`
	HitAt   int64  `json:"hitAt,omitempty"`
	Code    int    `json:"code,omitempty"`
	Reason  string `json:"reason,omitempty"`
	IsCap   bool   `json:"isCap,omitempty"`
}

type Account struct {
	UID               string         `json:"uid"`
	Nickname          string         `json:"nickname,omitempty"`
	Realm             string         `json:"realm"`
	Domain            string         `json:"domain"`
	AccessToken       string         `json:"accessToken"`
	RefreshToken      string         `json:"refreshToken,omitempty"`
	ExpiresAt         int64          `json:"expiresAt,omitempty"`
	EnterpriseID      string         `json:"enterpriseId,omitempty"`
	DeviceID          string         `json:"deviceId,omitempty"`
	DeviceName        string         `json:"deviceName,omitempty"`
	MachineID         string         `json:"machineId,omitempty"`
	DeviceReportedFP  string         `json:"deviceReportedFp,omitempty"`
	DeviceToken       string                    `json:"deviceToken,omitempty"`
	TuringChannel     string                    `json:"turingChannel,omitempty"`
	TuringFeeder      *config.DeviceTokenFeeder `json:"-"`
	AuthChannel       string                    `json:"authChannel,omitempty"`
	ClientVersion     string                    `json:"clientVersion,omitempty"`
	ClientPlatform    string         `json:"clientPlatform,omitempty"`
	ClientProduct     string         `json:"clientProduct,omitempty"`
	AuthRefreshSource string         `json:"authRefreshSource,omitempty"`
	OS                string         `json:"os,omitempty"`
	Arch              string         `json:"arch,omitempty"`
	ProtocolRev       string         `json:"protocolRev,omitempty"`
	ProxySlot         string         `json:"proxySlot,omitempty"`
	ProxyURL          string         `json:"proxyUrl,omitempty"`
	Priority          int            `json:"priority,omitempty"`
	Enabled           bool           `json:"enabled"`
	Banned            bool           `json:"banned,omitempty"`
	BannedAt          int64          `json:"bannedAt,omitempty"`
	BannedReason      string         `json:"bannedReason,omitempty"`
	RefreshRevoked    bool           `json:"refreshRevoked,omitempty"`
	RevokedAt         int64          `json:"revokedAt,omitempty"`
	LastAuthError     string         `json:"lastAuthError,omitempty"`
	LastRefreshedAt   int64          `json:"lastRefreshedAt,omitempty"`
	LastSuccessAt     int64               `json:"lastSuccessAt,omitempty"`
	Credits           *CreditSummary      `json:"credits,omitempty"`
	CreditHistory     []CreditHistoryItem `json:"creditHistory,omitempty"`
	ModelCaps         map[string]ModelCap `json:"modelCaps,omitempty"`
	Note              string              `json:"note,omitempty"`
	AddedAt           int64          `json:"addedAt"`
	LastImportedAt    int64          `json:"lastImportedAt,omitempty"`
	UpdatedAt         int64          `json:"updatedAt"`
}

type AccountView struct {
	UID               string            `json:"uid"`
	Nickname          string            `json:"nickname"`
	Realm             string            `json:"realm"`
	Domain            string            `json:"domain"`
	ExpiresAt         int64             `json:"expiresAt"`
	HasRefreshToken   bool              `json:"hasRefreshToken"`
	HasDeviceToken    bool              `json:"hasDeviceToken"`
	EnterpriseID      string            `json:"enterpriseId,omitempty"`
	DeviceID          string            `json:"deviceId,omitempty"`
	DeviceName        string            `json:"deviceName,omitempty"`
	ClientVersion     string            `json:"clientVersion"`
	ClientPlatform    string            `json:"clientPlatform"`
	ClientProduct     string            `json:"clientProduct"`
	AuthRefreshSource string            `json:"authRefreshSource"`
	AuthChannel       string            `json:"authChannel,omitempty"`
	TuringChannel     string            `json:"turingChannel,omitempty"`
	IsCLIChannel      bool              `json:"isCliChannel,omitempty"`
	OS                string            `json:"os"`
	Arch              string            `json:"arch"`
	ProtocolRev       string            `json:"protocolRev,omitempty"`
	ProxySlot         string            `json:"proxySlot,omitempty"`
	ProxyURL          string            `json:"proxyUrl,omitempty"`
	EffectiveProxy    string            `json:"effectiveProxy,omitempty"`
	Priority          int               `json:"priority"`
	Enabled           bool              `json:"enabled"`
	Banned            bool              `json:"banned"`
	BannedAt          int64             `json:"bannedAt,omitempty"`
	BannedReason      string            `json:"bannedReason,omitempty"`
	RefreshRevoked    bool              `json:"refreshRevoked"`
	RevokedAt         int64             `json:"revokedAt,omitempty"`
	LastAuthError     string            `json:"lastAuthError,omitempty"`
	LastRefreshedAt   int64             `json:"lastRefreshedAt,omitempty"`
	LastSuccessAt     int64             `json:"lastSuccessAt,omitempty"`
	LastError         string            `json:"lastError,omitempty"`
	LastErrorAt       int64               `json:"lastErrorAt,omitempty"`
	Credits           *CreditSummary      `json:"credits,omitempty"`
	CreditHistory     []CreditHistoryItem `json:"creditHistory,omitempty"`
	ModelCaps         map[string]ModelCap `json:"modelCaps,omitempty"`
	Note              string              `json:"note,omitempty"`
	Inflight             int                 `json:"inflight"`
	BalanceUntil         int64               `json:"balanceUntil,omitempty"`
	ModelCooldowns       map[string]int64    `json:"modelCooldowns,omitempty"`
	ModelCooldownDetails []ModelCooldownView `json:"modelCooldownDetails,omitempty"`
	Status               string              `json:"status"`
	TuringMode        string            `json:"turingMode"`
	PreviewHeaders    map[string]string `json:"previewHeaders"`
	AddedAt           int64             `json:"addedAt"`
	LastImportedAt    int64             `json:"lastImportedAt,omitempty"`
	UpdatedAt         int64             `json:"updatedAt"`
}

type jwtClaims struct {
	Sub               string          `json:"sub"`
	Iss               string          `json:"iss"`
	Exp               json.RawMessage `json:"exp"`
	EnterpriseID      string          `json:"enterprise_id"`
	Nickname          string          `json:"nickname"`
	PreferredUsername string          `json:"preferred_username"`
	Email             string          `json:"email"`
}

var safeUIDRe = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

func sanitizeUID(raw string) string {
	s := safeUIDRe.ReplaceAllString(strings.TrimSpace(raw), "_")
	return strings.Trim(s, "_ ")
}

func parseJWTClaims(token string) jwtClaims {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 {
		return jwtClaims{}
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return jwtClaims{}
	}
	var c jwtClaims
	_ = json.Unmarshal(raw, &c)
	return c
}

func parseEpoch(raw any) int64 {
	if raw == nil {
		return 0
	}
	switch v := raw.(type) {
	case json.RawMessage:
		s := strings.Trim(strings.TrimSpace(string(v)), `"`)
		if s == "" || s == "null" {
			return 0
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return normalizeEpochFloat(f)
		}
		return parseTimeString(s)
	case float64:
		return normalizeEpochFloat(v)
	case int64:
		return normalizeEpochFloat(float64(v))
	case int:
		return normalizeEpochFloat(float64(v))
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return 0
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return normalizeEpochFloat(f)
		}
		return parseTimeString(s)
	default:
		return 0
	}
}

func normalizeEpochFloat(f float64) int64 {
	if f <= 0 {
		return 0
	}
	if f > 1e12 {
		return int64(f / 1000.0)
	}
	return int64(f)
}

func parseTimeString(s string) int64 {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Unix()
		}
	}
	return 0
}

func mapString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			s := strings.TrimSpace(fmt.Sprint(v))
			if s != "" && s != "<nil>" {
				return s
			}
		}
	}
	return ""
}

func pickFromLayers(layers []map[string]any, keys ...string) string {
	for _, layer := range layers {
		if layer == nil {
			continue
		}
		if s := mapString(layer, keys...); s != "" {
			return s
		}
	}
	return ""
}

func isCLIChannelToken(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return false
	}
	return s == "cli" ||
		strings.HasPrefix(s, "cli-") ||
		strings.HasPrefix(s, "cli_") ||
		strings.HasSuffix(s, "-cli") ||
		strings.HasSuffix(s, "_cli")
}

// IsCLIChannel reports whether the account originated from a CLI authorization/protocol channel.
func (a *Account) IsCLIChannel() bool {
	if a == nil {
		return false
	}
	if strings.Contains(strings.ToLower(strings.TrimSpace(a.AuthChannel)), "cli") {
		return true
	}
	if strings.Contains(strings.ToLower(strings.TrimSpace(a.ProtocolRev)), "cli") {
		return true
	}
	return isCLIChannelToken(a.TuringChannel)
}

// IsDesktopChannel reports whether the account was authorized through the
// WorkBuddy desktop channel and should speak the desktop protocol.
func (a *Account) IsDesktopChannel() bool {
	if a == nil {
		return false
	}
	ch := strings.ToLower(strings.TrimSpace(a.AuthChannel))
	if ch == "workbuddy" || ch == "desktop" || strings.Contains(ch, "desktop") {
		return true
	}
	rev := strings.ToLower(strings.TrimSpace(a.ProtocolRev))
	if strings.Contains(rev, "desktop") || strings.HasPrefix(rev, "workbuddy") {
		return true
	}
	return false
}

func isOSPlatformName(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "linux", "darwin", "macos", "mac", "osx", "win32", "windows", "win", "unix":
		return true
	default:
		return false
	}
}

func normalizeAuthChannel(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	switch strings.ToLower(s) {
	case "cli", "codebuddy-cli", "workbuddy-cli":
		return "CLI"
	case "workbuddy", "workbuddy-desktop", "desktop":
		return "WorkBuddy"
	default:
		return s
	}
}

func parseAuthChannel(layers []map[string]any, protocolRev string) string {
	if s := pickFromLayers(
		layers,
		"authChannel", "auth_channel",
		"oauthPlatform", "oauth_platform",
		"loginChannel", "login_channel",
		"sourceChannel", "source_channel",
		"ideType", "ide_type",
		"channel",
	); s != "" {
		return normalizeAuthChannel(s)
	}
	if s := pickFromLayers(layers, "platform"); s != "" && !isOSPlatformName(s) {
		return normalizeAuthChannel(s)
	}
	if strings.Contains(strings.ToLower(strings.TrimSpace(protocolRev)), "cli") {
		return "CLI"
	}
	if ua := strings.ToLower(strings.TrimSpace(pickFromLayers(layers, "authUserAgent", "auth_user_agent"))); strings.HasPrefix(ua, "cli/") {
		return "CLI"
	}
	return ""
}

func parseNonNegFloat(raw any) (float64, bool) {
	if raw == nil {
		return 0, false
	}
	var f float64
	switch v := raw.(type) {
	case float64:
		f = v
	case float32:
		f = float64(v)
	case int:
		f = float64(v)
	case int64:
		f = float64(v)
	case uint:
		f = float64(v)
	case uint64:
		f = float64(v)
	case json.Number:
		parsed, err := v.Float64()
		if err != nil {
			return 0, false
		}
		f = parsed
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return 0, false
		}
		parsed, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, false
		}
		f = parsed
	default:
		return 0, false
	}
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 {
		return 0, false
	}
	return f, true
}

func parseBoolAny(raw any) (bool, bool) {
	if raw == nil {
		return false, false
	}
	switch v := raw.(type) {
	case bool:
		return v, true
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false, false
		}
		return v != 0, true
	case int:
		return v != 0, true
	case int64:
		return v != 0, true
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true", "1", "yes":
			return true, true
		case "false", "0", "no":
			return false, true
		default:
			return false, false
		}
	default:
		return false, false
	}
}

func pickFloatFromLayers(layers []map[string]any, keys ...string) (float64, bool) {
	for _, layer := range layers {
		if layer == nil {
			continue
		}
		for _, k := range keys {
			if v, ok := layer[k]; ok && v != nil {
				if f, valid := parseNonNegFloat(v); valid {
					return f, true
				}
			}
		}
	}
	return 0, false
}

func pickBoolFromLayers(layers []map[string]any, keys ...string) (bool, bool) {
	for _, layer := range layers {
		if layer == nil {
			continue
		}
		for _, k := range keys {
			if v, ok := layer[k]; ok && v != nil {
				if b, valid := parseBoolAny(v); valid {
					return b, true
				}
			}
		}
	}
	return false, false
}

func parseImportedCredits(layers []map[string]any, now int64) *CreditSummary {
	var creditLayers []map[string]any
	if rawCredits := pickAnyFromLayers(layers, "credits", "creditSummary", "credit_summary"); rawCredits != nil {
		if cm, ok := rawCredits.(map[string]any); ok {
			creditLayers = append(creditLayers, cm)
		}
	}

	var remain, total, used float64
	var hasRemain, hasTotal, hasUsed bool

	if len(creditLayers) > 0 {
		remain, hasRemain = pickFloatFromLayers(creditLayers, "remain", "creditsRemain", "credits_remain", "balance")
		total, hasTotal = pickFloatFromLayers(creditLayers, "size", "total", "creditsTotal", "credits_total", "creditsSize", "credits_size")
		used, hasUsed = pickFloatFromLayers(creditLayers, "used", "creditsUsed", "credits_used")
	}
	if !hasRemain {
		remain, hasRemain = pickFloatFromLayers(layers, "creditsRemain", "credits_remain", "remainCredits", "remain_credits")
	}
	if !hasTotal {
		total, hasTotal = pickFloatFromLayers(layers, "creditsTotal", "credits_total", "creditsSize", "credits_size", "totalCredits", "total_credits")
	}
	if !hasUsed {
		used, hasUsed = pickFloatFromLayers(layers, "creditsUsed", "credits_used", "usedCredits", "used_credits")
	}

	isPaid := false
	if len(creditLayers) > 0 {
		if b, ok := pickBoolFromLayers(creditLayers, "isPaidUser", "is_paid_user", "isPaid", "is_paid"); ok {
			isPaid = b
		}
	}
	if !isPaid {
		if b, ok := pickBoolFromLayers(layers, "isPaidUser", "is_paid_user", "isPaid", "is_paid"); ok {
			isPaid = b
		}
	}

	updatedAt := int64(0)
	if len(creditLayers) > 0 {
		updatedAt = parseEpoch(pickAnyFromLayers(creditLayers, "updatedAt", "updated_at"))
	}
	if updatedAt == 0 {
		updatedAt = parseEpoch(pickAnyFromLayers(layers, "creditsUpdatedAt", "credits_updated_at"))
	}
	if updatedAt == 0 {
		updatedAt = now
	}

	switch {
	case hasRemain && hasTotal:
		if hasUsed {
			sizeVal := round2(total)
			if total == 0 && remain+used > 0 {
				sizeVal = round2(remain + used)
			}
			return &CreditSummary{
				Remain:     round2(remain),
				Used:       round2(used),
				Size:       sizeVal,
				IsPaidUser: isPaid,
				UpdatedAt:  updatedAt,
			}
		}
		usedVal := 0.0
		sizeVal := 0.0
		if total > 0 {
			sizeVal = round2(total)
			if total >= remain {
				usedVal = round2(total - remain)
			}
		}
		return &CreditSummary{
			Remain:     round2(remain),
			Used:       usedVal,
			Size:       sizeVal,
			IsPaidUser: isPaid,
			UpdatedAt:  updatedAt,
		}
	case hasRemain && hasUsed:
		return &CreditSummary{
			Remain:     round2(remain),
			Used:       round2(used),
			Size:       round2(remain + used),
			IsPaidUser: isPaid,
			UpdatedAt:  updatedAt,
		}
	case hasTotal && hasUsed:
		return &CreditSummary{
			Remain:     round2(math.Max(0, total-used)),
			Used:       round2(used),
			Size:       round2(total),
			IsPaidUser: isPaid,
			UpdatedAt:  updatedAt,
		}
	case hasRemain:
		return &CreditSummary{
			Remain:     round2(remain),
			Used:       0,
			Size:       0,
			IsPaidUser: isPaid,
			UpdatedAt:  updatedAt,
		}
	default:
		return nil
	}
}

func pickAnyFromLayers(layers []map[string]any, keys ...string) any {
	for _, layer := range layers {
		if layer == nil {
			continue
		}
		for _, k := range keys {
			if v, ok := layer[k]; ok && v != nil {
				return v
			}
		}
	}
	return nil
}

// ParseImportPayload accepts account-oauth-hub clean/86json exports, workbuddy-accounts
// wrappers ({"accounts": [...]}), bare JSON arrays, or single account objects.
func ParseImportPayload(raw []byte) ([]*Account, []string, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, nil, errors.New("导入内容为空")
	}
	var generic any
	if err := json.Unmarshal([]byte(trimmed), &generic); err != nil {
		return nil, nil, fmt.Errorf("JSON 解析失败: %w", err)
	}

	var rows []map[string]any
	switch v := generic.(type) {
	case []any:
		for i, item := range v {
			m, ok := item.(map[string]any)
			if !ok {
				return nil, nil, fmt.Errorf("第 %d 条记录不是 JSON 对象", i+1)
			}
			rows = append(rows, m)
		}
	case map[string]any:
		if arr, ok := v["accounts"].([]any); ok {
			for i, item := range arr {
				m, ok := item.(map[string]any)
				if !ok {
					return nil, nil, fmt.Errorf("accounts[%d] 不是 JSON 对象", i)
				}
				rows = append(rows, m)
			}
		} else {
			rows = append(rows, v)
		}
	default:
		return nil, nil, errors.New("不支持的导入格式，请提供账号对象或数组")
	}
	if len(rows) == 0 {
		return nil, nil, errors.New("未找到任何账号记录")
	}

	now := time.Now().Unix()
	var accounts []*Account
	var warnings []string

	for idx, row := range rows {
		authMap, _ := row["auth"].(map[string]any)
		acctMap, _ := row["account"].(map[string]any)
		dpMap, _ := row["deviceProfile"].(map[string]any)
		clientMap, _ := row["client"].(map[string]any)
		riskMap, _ := row["riskMeta"].(map[string]any)
		layers := []map[string]any{row, authMap, acctMap, dpMap, clientMap, riskMap}

		if prov := strings.ToLower(pickFromLayers(layers, "provider")); prov != "" {
			switch prov {
			case "workbuddy", "codebuddy", "workbuddy-cn", "codebuddy-cn", "workbuddy-intl", "codebuddy-intl":
			default:
				warnings = append(warnings, fmt.Sprintf("#%d 不支持的 provider (%s)，已跳过", idx+1, prov))
				continue
			}
		}

		token := pickFromLayers(layers, "accessToken", "access_token")
		if token == "" {
			warnings = append(warnings, fmt.Sprintf("#%d 缺少 accessToken，已跳过", idx+1))
			continue
		}
		if strings.Count(token, ".") != 2 && !strings.HasPrefix(token, "ck_") && !strings.HasPrefix(token, "pt_") {
			warnings = append(warnings, fmt.Sprintf("#%d accessToken 格式非法，已跳过", idx+1))
			continue
		}
		claims := parseJWTClaims(token)

		uid := sanitizeUID(pickFromLayers(layers, "uid", "userId", "user_id"))
		if uid == "" {
			uid = sanitizeUID(claims.Sub)
		}
		if uid == "" && (strings.HasPrefix(token, "ck_") || strings.HasPrefix(token, "pt_")) {
			head, _, _ := strings.Cut(token, ".")
			uid = sanitizeUID("apikey-" + head)
		}
		if uid == "" {
			warnings = append(warnings, fmt.Sprintf("#%d 无法确定 uid，已跳过", idx+1))
			continue
		}

		domain := pickFromLayers(layers, "domain")
		realm := strings.ToLower(pickFromLayers(layers, "realm"))
		if hint := protocol.RealmFromHint(claims.Iss); hint != "" {
			realm = hint
		} else if hint := protocol.RealmFromHint(domain); hint != "" && realm == "" {
			realm = hint
		}
		if realm != "cn" && realm != "intl" {
			realm = "cn"
		}
		if domain == "" {
			domain = protocol.DefaultDomain(realm)
		} else if dHint := protocol.RealmFromHint(domain); dHint != "" && dHint != realm {
			domain = protocol.DefaultDomain(realm)
		}

		exp := parseEpoch(pickAnyFromLayers(layers, "expiresAt", "expires_at"))
		if exp == 0 {
			exp = parseEpoch(claims.Exp)
		}
		entID := pickFromLayers(layers, "enterpriseId", "enterprise_id")
		if entID == "" {
			entID = claims.EnterpriseID
		}

		platRaw := pickFromLayers(layers, "clientPlatform", "client_platform", "os", "clientOs", "client_os")
		plat := protocol.NormalizePlatform(platRaw)
		osRaw := pickFromLayers(layers, "os", "clientOs", "client_os")
		if osRaw == "" {
			osRaw = plat
		}
		arch := protocol.StainlessArch(pickFromLayers(layers, "arch", "clientArch", "client_arch"))
		cliVer := pickFromLayers(layers, "clientVersion", "client_version", "ideVersion")
		if cliVer == "" {
			cliVer = protocol.CLIVersion
		}
		cliProd := pickFromLayers(layers, "clientProduct", "client_product")
		if cliProd == "" {
			cliProd = protocol.ClientProduct
		}
		refreshSrc := pickFromLayers(layers, "authRefreshSource", "auth_refresh_source")
		if refreshSrc == "" {
			refreshSrc = "plugin"
		}

		nickname := pickFromLayers(layers, "nickname", "email")
		if nickname == "" {
			if s := strings.TrimSpace(claims.Nickname); s != "" {
				nickname = s
			} else if s := strings.TrimSpace(claims.Email); s != "" {
				nickname = s
			} else if s := strings.TrimSpace(claims.PreferredUsername); s != "" {
				nickname = s
			}
		}

		protocolRev := pickFromLayers(layers, "protocolRev", "protocol_rev")
		a := &Account{
			UID:               uid,
			Nickname:          nickname,
			Realm:             realm,
			Domain:            domain,
			AccessToken:       token,
			RefreshToken:      pickFromLayers(layers, "refreshToken", "refresh_token"),
			ExpiresAt:         exp,
			EnterpriseID:      entID,
			DeviceID:          pickFromLayers(layers, "deviceId", "device_id"),
			DeviceName:        pickFromLayers(layers, "deviceName", "device_name"),
			MachineID:         pickFromLayers(layers, "machineId", "machine_id"),
			DeviceToken:       pickFromLayers(layers, "deviceToken", "device_token"),
			TuringChannel:     strings.TrimSpace(pickFromLayers(layers, "turingChannel", "turing_channel")),
			AuthChannel:       parseAuthChannel(layers, protocolRev),
			ClientVersion:     cliVer,
			ClientPlatform:    plat,
			ClientProduct:     cliProd,
			AuthRefreshSource: refreshSrc,
			OS:                osRaw,
			Arch:              arch,
			ProtocolRev:       protocolRev,
			Note:              pickFromLayers(layers, "note"),
			Enabled:           true,
			AddedAt:           now,
			LastImportedAt:    now,
			UpdatedAt:         now,
		}
		if priRaw := pickAnyFromLayers(layers, "priority"); priRaw != nil {
			if f, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(priRaw)), 64); err == nil {
				n := int(f)
				if n < MinAccountPriority {
					n = MinAccountPriority
				} else if n > MaxAccountPriority {
					n = MaxAccountPriority
				}
				a.Priority = n
			}
		}
		if rawFeeder := pickAnyFromLayers(layers, "turingFeeder", "deviceTokenFeeder"); rawFeeder != nil {
			if fm, ok := rawFeeder.(map[string]any); ok {
				fName := strings.TrimSpace(fmt.Sprint(fm["name"]))
				if fName == "" || fName == "<nil>" {
					fName = a.TuringChannel
				}
				fURL := strings.TrimSpace(fmt.Sprint(fm["url"]))
				if fURL == "<nil>" {
					fURL = ""
				}
				fKey := ""
				for _, kk := range []string{"apiKey", "api_key"} {
					if val, exists := fm[kk]; exists && val != nil {
						s := strings.TrimSpace(fmt.Sprint(val))
						if s != "" && s != "<nil>" {
							fKey = s
							break
						}
					}
				}
				enabled := true
				if ev, exists := fm["enabled"]; exists {
					if eb, ok := ev.(bool); ok {
						enabled = eb
					}
				}
				if fName != "" && fURL != "" {
					a.TuringFeeder = &config.DeviceTokenFeeder{
						Name:    fName,
						URL:     fURL,
						APIKey:  fKey,
						Enabled: &enabled,
					}
					if a.TuringChannel == "" {
						a.TuringChannel = fName
					}
				}
			}
		}
		if a.TuringFeeder == nil {
			if dtURL := strings.TrimSpace(pickFromLayers(layers, "deviceTokenUrl", "device_token_url", "turingFeederUrl", "turing_feeder_url")); dtURL != "" {
				if parsed, err := url.Parse(dtURL); err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" && len(dtURL) <= 512 && !strings.ContainsAny(dtURL, "\r\n\x00") {
					shortUID := a.UID
					if len(shortUID) > 8 {
						shortUID = shortUID[:8]
					}
					fName := a.TuringChannel
					if fName == "" {
						fName = "dt-" + shortUID
					} else if isAccountDirectLinkURL(dtURL) && !strings.HasSuffix(fName, "-"+shortUID) {
						fName = fName + "-" + shortUID
					}
					if len(fName) > 64 {
						fName = fName[:64]
					}
					enabled := true
					a.TuringFeeder = &config.DeviceTokenFeeder{
						Name:    fName,
						URL:     dtURL,
						Enabled: &enabled,
					}
					if a.TuringChannel == "" {
						a.TuringChannel = fName
					}
				}
			}
		}
		if len(a.Note) > 200 {
			a.Note = a.Note[:200]
		}
		if summary := parseImportedCredits(layers, now); summary != nil {
			a.Credits = summary
		}
		accounts = append(accounts, a)
	}
	if len(accounts) == 0 {
		return nil, warnings, errors.New("没有解析出任何可用账号")
	}
	return accounts, warnings, nil
}
