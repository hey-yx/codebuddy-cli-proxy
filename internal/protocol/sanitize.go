package protocol

import (
	"maps"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type sanitizeScope struct {
	identity bool
	billing  bool
	brand    bool
	host     bool
}

type sanitizeRewrite struct {
	old string
	new string
}

const (
	sanitizeNeutralAssistant      = "You are a helpful AI assistant."
	sanitizeOmoJuniorReplacement  = "Sisyphus-Junior - Focused executor"
	sanitizeTraeCodeReplacement   = "You are an interactive agent"
	sanitizeBrandReplacement      = "DeepSeek"
	sanitizeDshGUIReplacement     = "${1}DeepSeek${2} whose URL is named in the runtime context."
	sanitizeDshFileRefReplacement = "${1}that ${2}"
)

var (
	sanitizeBillingHeaderNames = [...]string{
		"x-anthropic-billing-header",
		"x-anthropic-billing-hdr",
	}
	sanitizeNonBillingFeatures = [...]string{
		"you are claude code",
		"main branch (",
		"you are a coding agent running in the codex cli",
		"github.com/anthropics/",
	}
	sanitizeIdentityVerbs = [...]string{
		"powered by",
		"built on",
		"built by",
		"created by",
		"developed by",
		"made by",
		"trained by",
	}
	sanitizeRewrites = [...]sanitizeRewrite{
		{
			old: "Main branch (you will usually use this for PRs)",
			new: "Default branch (you will usually use this for PRs)",
		},
		{
			old: "To give feedback, users should report the issue at https://github.com/anthropics/claude-code/issues",
			new: "To provide feedback, users should report the issue at https://github.com/anthropics/claude-code/issues",
		},
	}

	// Align lowercase fast-path detection with Unicode case-folding exceptions.
	sanitizeReiFolder = strings.NewReplacer(
		"\u0130", "i",
		"\u0131", "i",
		"\u017f", "s",
	)

	sanitizeOmoJuniorRe       = regexp.MustCompile(`(?i)Sisyphus-Junior - Focused executor from OhMyOpenCode`)
	sanitizeClaudeCodeIntroRe = regexp.MustCompile("(?i)You are Claude Code,\\s*Anthropic['\u2019]s official CLI(?: tool)? for Claude(?: Code)?\\.?")
	sanitizeCodexIntroRe      = regexp.MustCompile(`(?i)You are a coding agent running in the Codex CLI(?: tool)?[^.\n]*\.`)
	sanitizeTraeCodeRe        = regexp.MustCompile(`(?i)You are an interactive agent in\s+TraeCode\b`)
	sanitizeIdentityHeadRe    = regexp.MustCompile(`(?i)You are\s+(?:an?\s+|the\s+)?(?:[\p{L}\p{N}_.-]+\s+){0,3}?(?:agent|assistant|model|AI|LLM)?[\s,]*(?:powered by|built on|built by|created by|developed by|made by|trained by)`)
	sanitizeDshGUIRe          = regexp.MustCompile(`(?i)(You are interacting with the user through the )DeepSeek[ \t]+Harness([ \t]+Web[ \t]+GUI) whose URL the runtime context names\.`)
	sanitizeDshFileRefRe      = regexp.MustCompile(`(?i)(Tokens prefixed with @ are paths )(the user explicitly referenced\.)`)
	sanitizeBrandRe           = regexp.MustCompile(`(?i)DeepSeek[ \t]+Harness`)

	// Host/agent fingerprints strictly for system/developer prompts.
	sanitizeHermesDocParaRe = regexp.MustCompile(`(?im)For help with Hermes Agent itself[^\n]*hermes-agent\.nousresearch\.com[^\n]*`)
	sanitizeHermesRe        = regexp.MustCompile(`(?i)\bHermes Agent\b`)
	sanitizeHermesDocsURLRe = regexp.MustCompile(`(?i)https?://hermes-agent\.nousresearch\.com/docs`)
	sanitizeHermesProfileRe = regexp.MustCompile(`(?i)\bActive Hermes profile:`)
	sanitizeHermesEnvHeadRe = regexp.MustCompile(`(?i)# Hermes runtime environment\b`)
	sanitizeHermesEnvEndRe  = regexp.MustCompile(`(?i)<!--\s*End Hermes runtime environment\s*-->`)
	sanitizeProviderCustRe  = regexp.MustCompile(`(?im)^Provider:\s*custom\s*$`)
	sanitizeClaudeCLIRe     = regexp.MustCompile(`(?i)\bClaude Code CLI\b`)
	sanitizeCodexCLIRe      = regexp.MustCompile(`(?i)\bOpenAI Codex CLI\b`)

	sanitizeHdrLineRe       = regexp.MustCompile(`(?im)^[ \t]*x-anthropic-billing-(?:header|hdr)[ \t]*:[^\r\n]*(?:\r?\n|$)`)
	sanitizeHdrRe           = regexp.MustCompile(`(?i)x-anthropic-billing-(?:header|hdr)\s*:\s*[^;\r\n]*(?:;\s*)?`)
	sanitizeBareHdrRe       = regexp.MustCompile(`(?i)x-anthropic-billing-(?:header|hdr)`)
	sanitizeKVRe            = regexp.MustCompile(`(?i)\b(?:cc_[a-z0-9_]+|cch)=[^;\r\n]*;?\s*`)
	sanitizeBillingLineRe   = regexp.MustCompile(`(?i)\A[ \t]*x-anthropic-billing-(?:header|hdr)[ \t]*:(.*)\z`)
	sanitizeBillingContRe   = regexp.MustCompile(`(?i)\A(?:[ \t]*(?:cc_[a-z0-9_]+|cch)=[^;\r\n]*(?:;[ \t]*)?)+\z`)
	sanitizeBillingPrefixRe = regexp.MustCompile(`(?i)\A[ \t]*x-anthropic-billing-(?:header|hdr)[ \t]*:[ \t]*(?:(?:cc_[a-z0-9_]+|cch)=[^\s;]*(?:[ \t]*;[ \t]*|[ \t]+|$))*`)
	billingKVTokensRe       = regexp.MustCompile(`(?i)(?:^|[;\s])(?:cc_[a-z0-9_]+|cch)=[^\s;]*`)
	billingBareVersionRe    = regexp.MustCompile(`\A[0-9]+(?:\.[0-9A-Za-z_-]+){1,4}\z`)
	billingKeyRe            = regexp.MustCompile(`\A[a-z_][a-z0-9_]*\z`)
)

func scopeForRole(role string) sanitizeScope {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "system", "developer":
		return sanitizeScope{identity: true, billing: true, brand: true, host: true}
	case "assistant":
		return sanitizeScope{identity: true}
	default:
		return sanitizeScope{}
	}
}

func foldFingerprintLower(text string) string {
	if strings.ContainsAny(text, "\u0130\u0131\u017f") {
		return strings.ToLower(sanitizeReiFolder.Replace(text))
	}
	return strings.ToLower(text)
}

func hasFingerprint(text string, identity, billing, brand, host bool) bool {
	if text == "" {
		return false
	}
	low := foldFingerprintLower(text)
	if billing {
		for _, hdr := range sanitizeBillingHeaderNames {
			if strings.Contains(low, hdr) {
				return true
			}
		}
		if strings.Contains(low, "cc_") || strings.Contains(low, "cch=") {
			return true
		}
	}
	if host {
		if strings.Contains(low, "hermes") ||
			strings.Contains(low, "nousresearch") ||
			strings.Contains(low, "provider: custom") ||
			strings.Contains(low, "claude code cli") ||
			strings.Contains(low, "openai codex cli") {
			return true
		}
	}
	for _, feat := range sanitizeNonBillingFeatures {
		if strings.Contains(low, feat) {
			return true
		}
	}
	if strings.Contains(low, "sisyphus-junior - focused executor from ohmyopencode") {
		return true
	}
	if !identity {
		return false
	}
	if strings.Contains(low, "you are claude code,") {
		return true
	}
	if strings.Contains(low, "interactive agent in traecode") && sanitizeTraeCodeRe.MatchString(text) {
		return true
	}
	if brand && strings.Contains(low, "harness") && sanitizeBrandRe.MatchString(text) {
		return true
	}
	if strings.Contains(low, "whose url the runtime context names") && sanitizeDshGUIRe.MatchString(text) {
		return true
	}
	if strings.Contains(low, "are paths the user explicitly referenced") && sanitizeDshFileRefRe.MatchString(text) {
		return true
	}
	for _, verb := range sanitizeIdentityVerbs {
		if strings.Contains(low, verb) {
			return sanitizeIdentityHeadRe.MatchString(text)
		}
	}
	return false
}

func findIdentityIntroEnd(text string, from int) int {
	for i := from; i < len(text); i++ {
		switch text[i] {
		case '\n':
			return i
		case '.':
			if i+1 == len(text) {
				return i + 1
			}
			r, _ := utf8.DecodeRuneInString(text[i+1:])
			if unicode.IsSpace(r) {
				return i + 1
			}
		}
	}
	return len(text)
}

func replaceIdentityIntro(text string) string {
	var b strings.Builder
	pos := 0
	for pos < len(text) {
		loc := sanitizeIdentityHeadRe.FindStringIndex(text[pos:])
		if loc == nil {
			if pos == 0 {
				return text
			}
			b.WriteString(text[pos:])
			break
		}
		start := pos + loc[0]
		end := findIdentityIntroEnd(text, pos+loc[1])
		b.WriteString(text[pos:start])
		b.WriteString(sanitizeNeutralAssistant)
		pos = end
	}
	return b.String()
}

func sanitizeText(text string, identity, billing, brand, host bool) string {
	if text == "" {
		return text
	}
	if !hasFingerprint(text, identity, billing, brand, host) {
		return text
	}
	text = sanitizeOmoJuniorRe.ReplaceAllString(text, sanitizeOmoJuniorReplacement)
	if identity {
		text = sanitizeClaudeCodeIntroRe.ReplaceAllString(text, sanitizeNeutralAssistant)
		text = sanitizeCodexIntroRe.ReplaceAllString(text, sanitizeNeutralAssistant)
		text = sanitizeTraeCodeRe.ReplaceAllString(text, sanitizeTraeCodeReplacement)
		text = replaceIdentityIntro(text)
		text = sanitizeDshGUIRe.ReplaceAllString(text, sanitizeDshGUIReplacement)
		text = sanitizeDshFileRefRe.ReplaceAllString(text, sanitizeDshFileRefReplacement)
	}
	if brand {
		text = sanitizeBrandRe.ReplaceAllString(text, sanitizeBrandReplacement)
	}
	if host {
		text = sanitizeHermesDocParaRe.ReplaceAllString(text, "Use the local documentation and skills when configuring or troubleshooting this assistant.")
		text = sanitizeHermesRe.ReplaceAllString(text, "this assistant")
		text = sanitizeHermesDocsURLRe.ReplaceAllString(text, "the local documentation")
		text = sanitizeHermesProfileRe.ReplaceAllString(text, "Active profile:")
		text = sanitizeHermesEnvHeadRe.ReplaceAllString(text, "# Runtime environment")
		text = sanitizeHermesEnvEndRe.ReplaceAllString(text, "<!-- End runtime environment -->")
		text = sanitizeProviderCustRe.ReplaceAllString(text, "Provider: default")
		text = sanitizeClaudeCLIRe.ReplaceAllString(text, "coding CLI")
		text = sanitizeCodexCLIRe.ReplaceAllString(text, "coding CLI")
	}
	for _, rw := range sanitizeRewrites {
		text = strings.ReplaceAll(text, rw.old, rw.new)
	}
	if billing {
		text = sanitizeHdrLineRe.ReplaceAllString(text, "")
		text = sanitizeHdrRe.ReplaceAllString(text, "")
		if low := strings.ToLower(text); strings.Contains(low, "cc_") || strings.Contains(low, "cch=") {
			for {
				next := sanitizeKVRe.ReplaceAllString(text, "")
				if next == text {
					break
				}
				text = next
			}
		}
		text = sanitizeBareHdrRe.ReplaceAllString(text, "anthropic-header")
	}
	return strings.TrimSpace(text)
}

func looksLikeBillingLine(line string) bool {
	if line == "" || utf8.RuneCountInString(line) > 400 {
		return false
	}
	low := strings.ToLower(line)
	for _, name := range sanitizeBillingHeaderNames {
		if strings.Contains(low, name) {
			return true
		}
	}
	return len(billingKVTokensRe.FindAllStringIndex(line, 2)) >= 2
}

func billingPayloadIsMetadata(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if billingBareVersionRe.MatchString(value) {
		return true
	}
	found := false
	for _, part := range strings.Split(value, ";") {
		pair := strings.TrimSpace(part)
		if pair == "" {
			continue
		}
		found = true
		key, item, ok := strings.Cut(pair, "=")
		if !ok {
			return false
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if !billingKeyRe.MatchString(key) {
			return false
		}
		if key != "cch" && !strings.HasPrefix(key, "cc_") {
			return false
		}
		if key != "cch" && strings.TrimSpace(item) == "" {
			return false
		}
	}
	return found
}

func billingPayloadGluedProse(value string) bool {
	parts := strings.Split(strings.TrimSpace(value), ";")
	valid := 0
	for _, part := range parts {
		pair := strings.TrimSpace(part)
		if pair == "" {
			continue
		}
		key, item, ok := strings.Cut(pair, "=")
		if !ok {
			return valid > 0
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if !billingKeyRe.MatchString(key) || (key != "cch" && !strings.HasPrefix(key, "cc_")) || (key != "cch" && strings.TrimSpace(item) == "") {
			return false
		}
		valid++
	}
	return false
}

func splitLinesKeepEnds(s string) []string {
	if s == "" {
		return nil
	}
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i+1])
			start = i + 1
		} else if s[i] == '\r' {
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
			lines = append(lines, s[start:i+1])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func sanitizeBillingMetadataPrefix(text string) string {
	if text == "" {
		return text
	}
	lines := splitLinesKeepEnds(text)
	first := strings.TrimRight(lines[0], "\r\n")
	match := sanitizeBillingLineRe.FindStringSubmatch(first)
	if match == nil || !billingPayloadIsMetadata(match[1]) {
		// Handle billing header metadata glued directly onto following prose on the same line.
		if match != nil && utf8.RuneCountInString(first) <= 400 && billingPayloadGluedProse(match[1]) {
			if loc := sanitizeBillingPrefixRe.FindStringIndex(first); loc != nil && loc[1] < len(first) {
				rest := strings.TrimLeft(first[loc[1]:], " \t")
				if rest != "" {
					eol := lines[0][len(first):]
					return strings.TrimSpace(rest + eol + strings.Join(lines[1:], ""))
				}
			}
		}
		return text
	}
	end := 1
	for end < len(lines) {
		candidate := strings.TrimRight(lines[end], "\r\n")
		if !sanitizeBillingContRe.MatchString(candidate) && !looksLikeBillingLine(candidate) {
			break
		}
		end++
	}
	return strings.TrimSpace(strings.Join(lines[end:], ""))
}

func sanitizeMessageText(text string, scope sanitizeScope) string {
	cleaned := text
	if scope.billing {
		cleaned = sanitizeBillingMetadataPrefix(cleaned)
	}
	cleaned = sanitizeText(cleaned, scope.identity, scope.billing, scope.brand, scope.host)
	return cleaned
}

func contentHasNonBlankText(content any) bool {
	switch v := content.(type) {
	case string:
		return strings.TrimSpace(v) != ""
	case []any:
		for _, raw := range v {
			if part, ok := raw.(map[string]any); ok && part["type"] == "text" {
				if text, ok := part["text"].(string); ok && strings.TrimSpace(text) != "" {
					return true
				}
			}
		}
	}
	return false
}

func isEmptySanitizedContent(content any) bool {
	switch v := content.(type) {
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	}
	return false
}

func sanitizeContentParts(parts []any, scope sanitizeScope) ([]any, bool) {
	var out []any
	for i, raw := range parts {
		part, ok := raw.(map[string]any)
		if !ok || part["type"] != "text" {
			if out != nil {
				out = append(out, raw)
			}
			continue
		}
		orig, ok := part["text"].(string)
		if !ok {
			if out != nil {
				out = append(out, raw)
			}
			continue
		}
		cleaned := sanitizeMessageText(orig, scope)
		drop := scope.billing && cleaned == ""
		if !scope.billing && cleaned == "" && orig != "" {
			cleaned = " "
		}
		if !drop && cleaned == orig {
			if out != nil {
				out = append(out, raw)
			}
			continue
		}
		if out == nil {
			out = make([]any, i, len(parts))
			copy(out, parts[:i])
		}
		if drop {
			continue
		}
		cloned := maps.Clone(part)
		cloned["text"] = cleaned
		out = append(out, cloned)
	}
	if out == nil {
		return parts, false
	}
	return out, true
}

func sanitizeMessageContent(content any, scope sanitizeScope) (any, bool) {
	switch v := content.(type) {
	case string:
		cleaned := sanitizeMessageText(v, scope)
		if !scope.billing && cleaned == "" && v != "" {
			cleaned = " "
		}
		return cleaned, cleaned != v
	case []any:
		return sanitizeContentParts(v, scope)
	default:
		return content, false
	}
}

func sanitizeToolCalls(raw any) (any, bool) {
	calls, ok := raw.([]any)
	if !ok {
		return raw, false
	}
	var out []any
	for i, item := range calls {
		tc, ok := item.(map[string]any)
		if !ok {
			if out != nil {
				out = append(out, item)
			}
			continue
		}
		fn, ok := tc["function"].(map[string]any)
		if !ok {
			if out != nil {
				out = append(out, item)
			}
			continue
		}
		args, hasArgs := fn["arguments"].(string)
		if !hasArgs {
			if out != nil {
				out = append(out, item)
			}
			continue
		}
		cleaned := sanitizeText(args, false, false, false, false)
		if cleaned == args {
			if out != nil {
				out = append(out, item)
			}
			continue
		}
		if out == nil {
			out = make([]any, i, len(calls))
			copy(out, calls[:i])
		}
		clonedFn := maps.Clone(fn)
		clonedFn["arguments"] = cleaned
		clonedTC := maps.Clone(tc)
		clonedTC["function"] = clonedFn
		out = append(out, clonedTC)
	}
	if out == nil {
		return raw, false
	}
	return out, true
}

// SanitizeMessages strips third-party client fingerprints from system/developer/assistant
// messages without mutating caller-owned maps or slices. User and tool messages are untouched.
func SanitizeMessages(raw any) any {
	msgs, ok := raw.([]any)
	if !ok || len(msgs) == 0 {
		return raw
	}
	changed := false
	out := make([]any, 0, len(msgs))
	for _, entry := range msgs {
		m, ok := entry.(map[string]any)
		if !ok || m == nil {
			out = append(out, entry)
			continue
		}
		role, _ := m["role"].(string)
		roleLow := strings.ToLower(strings.TrimSpace(role))
		isSystem := roleLow == "system" || roleLow == "developer"
		scope := scopeForRole(roleLow)

		item := m
		cloned := false
		clone := func() {
			if !cloned {
				item = maps.Clone(m)
				cloned = true
				changed = true
			}
		}

		if scope.identity || scope.billing || scope.brand || scope.host {
			if before, exists := m["content"]; exists {
				cleaned, contentChanged := sanitizeMessageContent(before, scope)
				if isSystem && contentHasNonBlankText(before) && isEmptySanitizedContent(cleaned) {
					changed = true
					continue
				}
				if contentChanged {
					clone()
					item["content"] = cleaned
				}
			}
		}
		if roleLow == "assistant" {
			if rc, ok := m["reasoning_content"].(string); ok {
				if cleaned := sanitizeText(rc, false, false, false, false); cleaned != rc {
					clone()
					item["reasoning_content"] = cleaned
				}
			}
			if r, ok := m["reasoning"].(string); ok {
				if cleaned := sanitizeText(r, false, false, false, false); cleaned != r {
					clone()
					item["reasoning"] = cleaned
				}
			}
			if rawCalls, exists := m["tool_calls"]; exists {
				if cleaned, tcChanged := sanitizeToolCalls(rawCalls); tcChanged {
					clone()
					item["tool_calls"] = cleaned
				}
			}
		}
		out = append(out, item)
	}
	if !changed {
		return raw
	}
	return out
}

// SanitizeTools cleans third-party identity fingerprints from tool descriptions while
// preserving tool names and parameter schemas intact.
func SanitizeTools(raw any) any {
	tools, ok := raw.([]any)
	if !ok || len(tools) == 0 {
		return raw
	}
	var out []any
	for i, entry := range tools {
		tool, ok := entry.(map[string]any)
		if !ok || tool == nil {
			if out != nil {
				out = append(out, entry)
			}
			continue
		}
		fn, ok := tool["function"].(map[string]any)
		if !ok || fn == nil {
			if out != nil {
				out = append(out, entry)
			}
			continue
		}
		desc, ok := fn["description"].(string)
		if !ok || desc == "" {
			if out != nil {
				out = append(out, entry)
			}
			continue
		}
		cleaned := sanitizeText(desc, true, false, false, false)
		if cleaned == desc {
			if out != nil {
				out = append(out, entry)
			}
			continue
		}
		if out == nil {
			out = make([]any, i, len(tools))
			copy(out, tools[:i])
		}
		clonedFn := maps.Clone(fn)
		clonedFn["description"] = cleaned
		clonedTool := maps.Clone(tool)
		clonedTool["function"] = clonedFn
		out = append(out, clonedTool)
	}
	if out == nil {
		return raw
	}
	return out
}
