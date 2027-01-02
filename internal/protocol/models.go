package protocol

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type ModelInfo struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Realm         string `json:"realm"`
	Credits       string `json:"credits,omitempty"`
	ContextLength int    `json:"context_length,omitempty"`
	Reasoning     bool   `json:"reasoning,omitempty"`
	Vision        bool   `json:"vision,omitempty"`
}

var (
	modelsMu         sync.RWMutex
	dynamicModels    = make(map[string][]ModelInfo)
	dynamicUpdatedAt = make(map[string]int64)
	modelsCachePath  string
)

type modelsCacheFile struct {
	UpdatedAt map[string]int64       `json:"updated_at"`
	Models    map[string][]ModelInfo `json:"models"`
}

// Static model catalog synced from official /v3/config snapshots (2027-01-01)
// used as fallback before a live /v3/config response is cached.
var cnModels = []ModelInfo{
	{ID: "fast-model", Name: "快速", Realm: "cn", Credits: "x0.15", ContextLength: 300000, Reasoning: true, Vision: true},
	{ID: "balanced-model", Name: "均衡", Realm: "cn", Credits: "x0.50", ContextLength: 300000, Reasoning: true, Vision: true},
	{ID: "deep-model", Name: "极致", Realm: "cn", Credits: "x1.00", ContextLength: 300000, Reasoning: true, Vision: true},
	{ID: "hy4std", Name: "Hy4", Realm: "cn", Credits: "x0.29", ContextLength: 960000, Reasoning: true, Vision: true},
	{ID: "hy4.1-flash", Name: "Hy4.1 flash", Realm: "cn", Credits: "x0.00", ContextLength: 960000, Reasoning: true, Vision: true},
	{ID: "hy4.1-flash-paid", Name: "Hy4.1 flash", Realm: "cn", Credits: "x0.03", ContextLength: 960000, Reasoning: true, Vision: true},
	{ID: "deepseek-v4.1-flash", Name: "DeepSeek-V4.1-Flash", Realm: "cn", Credits: "x0.00", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "deepseek-v4.1-flash-paid", Name: "DeepSeek-V4.1-Flash", Realm: "cn", Credits: "x0.11", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "kimi-k3.2-flash", Name: "Kimi-K3.2-Flash", Realm: "cn", Credits: "x0.10", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "minimax-m4", Name: "MiniMax-M4", Realm: "cn", Credits: "x0.35", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "qwen4-max", Name: "Qwen4-Max", Realm: "cn", Credits: "x0.53", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "minimax-m4-highspeed", Name: "MiniMax-M4-Highspeed", Realm: "cn", Credits: "x0.7", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "glm-5.4", Name: "GLM-5.4", Realm: "cn", Credits: "x0.69", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "glm-5.3", Name: "GLM-5.3", Realm: "cn", Credits: "x0.69", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "glm-5.3-flash", Name: "GLM-5.3-Flash", Realm: "cn", Credits: "x0.00", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "glm-5.3-flash-paid", Name: "GLM-5.3-Flash", Realm: "cn", Credits: "x0.08", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "glm-5.2", Name: "GLM-5.2", Realm: "cn", Credits: "x0.79", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "space-bunny", Name: "Space-Bunny", Realm: "cn", Credits: "x0.08", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "minimax-m3.1-flash", Name: "MiniMax-M3.1-Flash", Realm: "cn", Credits: "x0.08", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "kimi-k3.1-pro", Name: "Kimi-K3.1-Pro", Realm: "cn", Credits: "x0.97", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "kimi-k3-1", Name: "Kimi-K3", Realm: "cn", Credits: "x1.62", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "kimi-k2.8-preview", Name: "Kimi-K2.8-Preview", Realm: "cn", Credits: "x0.77", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "deepseek-v4-pro", Name: "DeepSeek-V4-Pro", Realm: "cn", Credits: "x0.51", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "step-5", Name: "Step-5", Realm: "cn", Credits: "x0.33", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "mimo-v2.6-pro", Name: "Xiaomi MiMo-V2.6-Pro", Realm: "cn", Credits: "x0.13", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "minimax-m2.5", Name: "MiniMax-M2.5", Realm: "cn", Credits: "x0.18", ContextLength: 200000, Reasoning: true, Vision: true},
	{ID: "glm-5.0-turbo", Name: "GLM-5.0-Turbo", Realm: "cn", Credits: "x0.95", ContextLength: 200000, Reasoning: true, Vision: true},
	{ID: "glm-4.6v", Name: "GLM-4.6V", Realm: "cn", Credits: "x0.11", ContextLength: 128000, Reasoning: true, Vision: true},
	{ID: "kimi-k2.5", Name: "Kimi-K2.5", Realm: "cn", Credits: "x0.45", ContextLength: 256000, Reasoning: true, Vision: true},
	{ID: "kimi-k2-thinking", Name: "Kimi-K2-Thinking", Realm: "cn", Credits: "x0.54", ContextLength: 256000, Reasoning: true, Vision: true},
	{ID: "glm-4.6", Name: "GLM-4.6", Realm: "cn", Credits: "x0.23", ContextLength: 168000, Vision: true},
	{ID: "deepseek-v4-flash", Name: "Deepseek-V4-Flash", Realm: "cn", Credits: "x0.17", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "deepseek-v3-2-volc", Name: "DeepSeek-V3.2", Realm: "cn", Credits: "x0.29", ContextLength: 96000, Reasoning: true, Vision: true},
	{ID: "deepseek-v3-1-volc", Name: "DeepSeek-V3-1-Terminus", Realm: "cn", Credits: "x0.52", ContextLength: 96000, Vision: true},
	{ID: "deepseek-v3-1-lkeap", Name: "DeepSeek-V3-1", Realm: "cn", Credits: "x0.52", ContextLength: 96000, Vision: true},
	{ID: "deepseek-v3-1", Name: "DeepSeek-V3.1", Realm: "cn", Credits: "x0.52", ContextLength: 96000, Vision: true},
	{ID: "deepseek-v3-0324-lkeap", Name: "DeepSeek-V3-0324", Realm: "cn", Credits: "x0.52", ContextLength: 112000, Vision: true},
}

var intlModels = []ModelInfo{
	{ID: "auto", Name: "Fast", Realm: "intl", Credits: "x0.15", ContextLength: 176000, Vision: true},
	{ID: "max-model", Name: "Max", Realm: "intl", Credits: "x1.33 credits", ContextLength: 272000, Reasoning: true, Vision: true},
	{ID: "hy4std", Name: "Hy4", Realm: "intl", Credits: "x0.29", ContextLength: 960000, Reasoning: true, Vision: true},
	{ID: "hy4flash", Name: "Hy4 flash", Realm: "intl", Credits: "x0.03", ContextLength: 960000, Reasoning: true, Vision: true},
	{ID: "hy4flash-free", Name: "Hy4 flash", Realm: "intl", Credits: "x0.00", ContextLength: 960000, Reasoning: true, Vision: true},
	{ID: "hy4.1-flash", Name: "Hy4.1 flash", Realm: "intl", Credits: "x0.00", ContextLength: 960000, Reasoning: true, Vision: true},
	{ID: "hy4.1-flash-paid", Name: "Hy4.1 flash", Realm: "intl", Credits: "x0.03", ContextLength: 960000, Reasoning: true, Vision: true},
	{ID: "deepseek-v4.1-flash-sg", Name: "DeepSeek-V4.1-Flash", Realm: "intl", Credits: "x0.11", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "deepseek-v4.1-flash", Name: "DeepSeek-V4.1-Flash", Realm: "intl", Credits: "x0.00", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "kimi-k3.2-flash", Name: "Kimi-K3.2-Flash", Realm: "intl", Credits: "x0.10", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "kimi-k3.2-flash-paid", Name: "Kimi-K3.2-Flash", Realm: "intl", Credits: "x0.10", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "qwen4-max", Name: "Qwen4-Max", Realm: "intl", Credits: "x0.53", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-6.3-astra", Name: "GPT-6.3-Astra", Realm: "intl", Credits: "x4.34", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-6.2-astra", Name: "GPT-6.2-Astra", Realm: "intl", Credits: "x4.34", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-6-astra", Name: "GPT-6-Astra", Realm: "intl", Credits: "x6.67", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-6.2-sol", Name: "GPT-6.2-Sol", Realm: "intl", Credits: "x1.09", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-6.1-sol", Name: "GPT-6.1-Sol", Realm: "intl", Credits: "x1.33", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-6-sol", Name: "GPT-6-Sol", Realm: "intl", Credits: "x1.33", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-6.1-terra", Name: "GPT-6.1-Terra", Realm: "intl", Credits: "x0.54", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-6-luna", Name: "GPT-6-Luna", Realm: "intl", Credits: "x0.07", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-5.6-sol", Name: "GPT-5.6-Sol", Realm: "intl", Credits: "x3.47", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-5.6-terra", Name: "GPT-5.6-Terra", Realm: "intl", Credits: "x1.39", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gpt-5.6-luna", Name: "GPT-5.6-Luna", Realm: "intl", Credits: "x0.14", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "grok-4.7", Name: "Grok-4.7", Realm: "intl", Credits: "x1.90", ContextLength: 500000, Reasoning: true, Vision: true},
	{ID: "gemini-3.8-flash", Name: "Gemini-3.8-Flash", Realm: "intl", Credits: "x0.95", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gemini-4-hydrogen", Name: "Gemini-4-Hydrogen", Realm: "intl", Credits: "x1.38", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gemini-4-argon", Name: "Gemini-4-Argon", Realm: "intl", Credits: "x2.04", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gemini-4-carbon", Name: "Gemini 4 Carbon", Realm: "intl", Credits: "x1.99", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gemini-4-neon", Name: "Gemini 4 Neon", Realm: "intl", Credits: "x1.55", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "gemini-helium", Name: "Gemini Helium", Realm: "intl", Credits: "x0.69", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "glm-5.4", Name: "GLM-5.4", Realm: "intl", Credits: "x0.69", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "glm-5.3", Name: "GLM-5.3", Realm: "intl", Credits: "x0.69", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "glm-5.3-flash", Name: "GLM-5.3-Flash", Realm: "intl", Credits: "x0.08", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "kimi-k3.1-pro", Name: "Kimi-K3.1-Pro", Realm: "intl", Credits: "x0.97", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "kimi-k3.1-pro-highspeed", Name: "Kimi-K3.1-Pro-Highspeed", Realm: "intl", Credits: "x1.56", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "kimi-k3", Name: "Kimi-K3", Realm: "intl", Credits: "x1.62", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "minimax-m4", Name: "MiniMax-M4", Realm: "intl", Credits: "x0.35", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "minimax-m3.1-flash", Name: "MiniMax-M3.1-Flash", Realm: "intl", Credits: "x0.08", ContextLength: 1000000, Reasoning: true, Vision: true},
	{ID: "step-5", Name: "Step-5", Realm: "intl", Credits: "x0.33", ContextLength: 1000000, Reasoning: true, Vision: true},
}

func normalizeRealmKey(realm string) string {
	if strings.EqualFold(strings.TrimSpace(realm), "intl") {
		return "intl"
	}
	return "cn"
}

func cloneModels(src []ModelInfo) []ModelInfo {
	if len(src) == 0 {
		return nil
	}
	return append([]ModelInfo(nil), src...)
}

func modelsEqual(a, b []ModelInfo) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func formatCredits(v any) string {
	switch x := v.(type) {
	case float64:
		return fmt.Sprintf("x%.2f", x)
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return ""
		}
		if strings.HasPrefix(strings.ToLower(s), "x") {
			return s
		}
		return "x" + s
	default:
		return ""
	}
}

// ParseConfigModels extracts CLI models from a /v3/config response body.
func ParseConfigModels(realm string, raw []byte) ([]ModelInfo, error) {
	r := normalizeRealmKey(realm)
	var env struct {
		Code int `json:"code"`
		Data struct {
			Models []struct {
				ID             string `json:"id"`
				Name           string `json:"name"`
				Credits        any    `json:"credits"`
				MaxInputTokens int    `json:"maxInputTokens"`
				SupportsImages bool   `json:"supportsImages"`
				OnlyReasoning  bool   `json:"onlyReasoning"`
				Reasoning      *struct {
					SupportedLevels []string `json:"supportedLevels"`
					Efforts         []string `json:"efforts"`
				} `json:"reasoning"`
			} `json:"models"`
			Agents []struct {
				Name   string   `json:"name"`
				Models []string `json:"models"`
			} `json:"agents"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code != 0 {
		return nil, fmt.Errorf("config code %d", env.Code)
	}
	byID := make(map[string]ModelInfo, len(env.Data.Models))
	for _, d := range env.Data.Models {
		id := strings.TrimSpace(d.ID)
		if id == "" {
			continue
		}
		name := strings.TrimSpace(d.Name)
		if name == "" {
			name = id
		}
		reasoning := d.OnlyReasoning || (d.Reasoning != nil && (len(d.Reasoning.SupportedLevels) > 0 || len(d.Reasoning.Efforts) > 0))
		byID[id] = ModelInfo{
			ID:            id,
			Name:          name,
			Realm:         r,
			Credits:       formatCredits(d.Credits),
			ContextLength: d.MaxInputTokens,
			Reasoning:     reasoning,
			Vision:        d.SupportsImages,
		}
	}
	var out []ModelInfo
	seen := make(map[string]bool, len(byID))
	for _, ag := range env.Data.Agents {
		if ag.Name != "cli" {
			continue
		}
		for _, id := range ag.Models {
			id = strings.TrimSpace(id)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			if m, ok := byID[id]; ok {
				out = append(out, m)
			} else {
				out = append(out, ModelInfo{ID: id, Name: id, Realm: r})
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no cli models in config")
	}
	return out, nil
}

// LoadModelsCache configures the cache file path and restores previously cached /v3/config models.
func LoadModelsCache(path string) {
	modelsMu.Lock()
	defer modelsMu.Unlock()
	modelsCachePath = path
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var cf modelsCacheFile
	if err := json.Unmarshal(raw, &cf); err != nil {
		return
	}
	for realm, list := range cf.Models {
		if len(list) == 0 {
			continue
		}
		r := normalizeRealmKey(realm)
		dynamicModels[r] = cloneModels(list)
		if cf.UpdatedAt != nil {
			dynamicUpdatedAt[r] = cf.UpdatedAt[r]
		}
	}
}

// UpdateDynamicModels replaces the in-memory model list for realm and persists the cache
// only when the list changed or the persisted timestamp is older than 24h.
func UpdateDynamicModels(realm string, models []ModelInfo) {
	if len(models) == 0 {
		return
	}
	r := normalizeRealmKey(realm)
	now := time.Now().Unix()

	modelsMu.Lock()
	changed := !modelsEqual(dynamicModels[r], models)
	stale := now-dynamicUpdatedAt[r] >= 86400
	if !changed && !stale {
		modelsMu.Unlock()
		return
	}
	dynamicModels[r] = cloneModels(models)
	dynamicUpdatedAt[r] = now
	path := modelsCachePath
	var snap modelsCacheFile
	if path != "" {
		snap.UpdatedAt = make(map[string]int64, len(dynamicUpdatedAt))
		snap.Models = make(map[string][]ModelInfo, len(dynamicModels))
		for k, v := range dynamicUpdatedAt {
			snap.UpdatedAt[k] = v
		}
		for k, v := range dynamicModels {
			snap.Models[k] = cloneModels(v)
		}
	}
	modelsMu.Unlock()

	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0600); err == nil {
		_ = os.Rename(tmp, path)
	}
}

func realmModels(realm string) []ModelInfo {
	r := normalizeRealmKey(realm)
	modelsMu.RLock()
	dyn := dynamicModels[r]
	modelsMu.RUnlock()
	if len(dyn) > 0 {
		return cloneModels(dyn)
	}
	if r == "intl" {
		return cloneModels(intlModels)
	}
	return cloneModels(cnModels)
}

func ListModels(realm string) []ModelInfo {
	switch strings.ToLower(strings.TrimSpace(realm)) {
	case "cn":
		return realmModels("cn")
	case "intl":
		return realmModels("intl")
	default:
		cn := realmModels("cn")
		intl := realmModels("intl")
		out := make([]ModelInfo, 0, len(cn)+len(intl))
		seen := make(map[string]bool, len(cn)+len(intl))
		for _, m := range cn {
			k := strings.ToLower(m.ID)
			if !seen[k] {
				seen[k] = true
				out = append(out, m)
			}
		}
		for _, m := range intl {
			k := strings.ToLower(m.ID)
			if !seen[k] {
				seen[k] = true
				out = append(out, m)
			}
		}
		return out
	}
}

func StripRealmPrefix(model string) (cleanModel, forcedRealm string) {
	m := strings.TrimSpace(model)
	low := strings.ToLower(m)
	switch {
	case strings.HasPrefix(low, "cn:"):
		return strings.TrimSpace(m[3:]), "cn"
	case strings.HasPrefix(low, "intl:"), strings.HasPrefix(low, "global:"):
		_, rest, _ := strings.Cut(m, ":")
		return strings.TrimSpace(rest), "intl"
	default:
		return m, ""
	}
}

func RealmForModel(model, fallback string) string {
	clean, forced := StripRealmPrefix(model)
	if forced != "" {
		return forced
	}
	low := strings.ToLower(clean)
	inCN := false
	for _, m := range realmModels("cn") {
		if strings.ToLower(m.ID) == low {
			inCN = true
			break
		}
	}
	inIntl := false
	for _, m := range realmModels("intl") {
		if strings.ToLower(m.ID) == low {
			inIntl = true
			break
		}
	}
	if inIntl && !inCN {
		return "intl"
	}
	if inCN && !inIntl {
		return "cn"
	}
	if strings.HasSuffix(low, "-sg") ||
		strings.HasPrefix(low, "claude-") ||
		strings.HasPrefix(low, "gpt-") ||
		strings.HasPrefix(low, "gemini-") ||
		strings.HasPrefix(low, "grok-") {
		return "intl"
	}
	fb := strings.ToLower(strings.TrimSpace(fallback))
	if fb == "intl" {
		return "intl"
	}
	return "cn"
}

func NormalizeModelForRealm(model, realm string) string {
	clean, _ := StripRealmPrefix(model)
	if strings.EqualFold(realm, "intl") && strings.EqualFold(clean, "deepseek-v4.1-flash") {
		return "deepseek-v4.1-flash-sg"
	}
	return clean
}
