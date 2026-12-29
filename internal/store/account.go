package store

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"codebuddy-cli-proxy/internal/config"
	"codebuddy-cli-proxy/internal/protocol"
)

type CreditSummary struct {
	Remain     float64 `json:"remain"`
	Used       float64 `json:"used"`
	Size       float64 `json:"size"`
	IsPaidUser bool    `json:"isPaidUser"`
	UpdatedAt  int64   `json:"updatedAt"`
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
	DeviceReportedFP  string         `json:"deviceReportedFp,omitempty"`
	DeviceToken       string                    `json:"deviceToken,omitempty"`
	TuringChannel     string                    `json:"turingChannel,omitempty"`
	TuringFeeder      *config.DeviceTokenFeeder `json:"-"`
	ClientVersion     string         `json:"clientVersion,omitempty"`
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
	LastSuccessAt     int64          `json:"lastSuccessAt,omitempty"`
	Credits           *CreditSummary `json:"credits,omitempty"`
	Note              string         `json:"note,omitempty"`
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
	LastErrorAt       int64             `json:"lastErrorAt,omitempty"`
	Credits           *CreditSummary    `json:"credits,omitempty"`
	Note              string            `json:"note,omitempty"`
	Inflight          int               `json:"inflight"`
	BalanceUntil      int64             `json:"balanceUntil,omitempty"`
	ModelCooldowns    map[string]int64  `json:"modelCooldowns,omitempty"`
	Status            string            `json:"status"`
	TuringMode        string            `json:"turingMode"`
	PreviewHeaders    map[string]string `json:"previewHeaders"`
	AddedAt           int64             `json:"addedAt"`
	LastImportedAt    int64             `json:"lastImportedAt,omitempty"`
	UpdatedAt         int64             `json:"updatedAt"`
}

type jwtClaims struct {
	Sub          string          `json:"sub"`
	Iss          string          `json:"iss"`
	Exp          json.RawMessage `json:"exp"`
	EnterpriseID string          `json:"enterprise_id"`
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

		a := &Account{
			UID:               uid,
			Nickname:          pickFromLayers(layers, "nickname", "email"),
			Realm:             realm,
			Domain:            domain,
			AccessToken:       token,
			RefreshToken:      pickFromLayers(layers, "refreshToken", "refresh_token"),
			ExpiresAt:         exp,
			EnterpriseID:      entID,
			DeviceID:          pickFromLayers(layers, "deviceId", "device_id"),
			DeviceName:        pickFromLayers(layers, "deviceName", "device_name"),
			DeviceToken:       pickFromLayers(layers, "deviceToken", "device_token"),
			TuringChannel:     strings.TrimSpace(pickFromLayers(layers, "turingChannel", "turing_channel")),
			ClientVersion:     cliVer,
			ClientPlatform:    plat,
			ClientProduct:     cliProd,
			AuthRefreshSource: refreshSrc,
			OS:                osRaw,
			Arch:              arch,
			ProtocolRev:       pickFromLayers(layers, "protocolRev", "protocol_rev"),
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
		if len(a.Note) > 200 {
			a.Note = a.Note[:200]
		}
		if rem := pickAnyFromLayers(layers, "creditsRemain", "credits_remain"); rem != nil {
			if f, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(rem)), 64); err == nil {
				a.Credits = &CreditSummary{Remain: f, Size: f, UpdatedAt: now}
			}
		}
		accounts = append(accounts, a)
	}
	if len(accounts) == 0 {
		return nil, warnings, errors.New("没有解析出任何可用账号")
	}
	return accounts, warnings, nil
}
