package protocol

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

//go:embed profiles.json
var embeddedProfilesJSON []byte

type ChannelPaths struct {
	AuthState            string `json:"authState"`
	AuthToken            string `json:"authToken"`
	LoginAccount         string `json:"loginAccount"`
	Refresh              string `json:"refresh"`
	Chat                 string `json:"chat"`
	Config               string `json:"config"`
	SessionReport        string `json:"sessionReport"`
	SessionHeartbeat     string `json:"sessionHeartbeat"`
	ResourceSummary      string `json:"resourceSummary"`
	ResourceFreePackages string `json:"resourceFreePackages"`
	GrowthStreak         string `json:"growthStreak"`
}

type ChannelProfile struct {
	ProtocolRev           string       `json:"protocolRev"`
	AuthChannel           string       `json:"authChannel"`
	Platform              string       `json:"platform"`
	PlatformAliases       []string     `json:"platformAliases"`
	Origin                string       `json:"origin"`
	Domain                string       `json:"domain"`
	BillingOrigin         string       `json:"billingOrigin"`
	IntlOrigin            string       `json:"intlOrigin,omitempty"`
	IntlDomain            string       `json:"intlDomain,omitempty"`
	Version               string       `json:"version"`
	UserAgent             string       `json:"userAgent"`
	AuthUserAgent         string       `json:"authUserAgent"`
	ClientProduct         string       `json:"clientProduct"`
	IDEType               string       `json:"ideType"`
	IDEName               string       `json:"ideName"`
	AuthRefreshSource     string       `json:"authRefreshSource"`
	DefaultClientPlatform string       `json:"defaultClientPlatform"`
	DefaultOS             string       `json:"defaultOS"`
	DefaultArch           string       `json:"defaultArch"`
	SDKVersion            string       `json:"sdkVersion"`
	NodeVersion           string       `json:"nodeVersion"`
	RequiresDeviceToken   bool         `json:"requiresDeviceToken"`
	SupportsPresence      bool         `json:"supportsPresence"`
	CustomChannelID       string       `json:"customChannelId"`
	LoginPendingCode      int          `json:"loginPendingCode"`
	Paths                 ChannelPaths `json:"paths"`
}

type profileRegistryFile struct {
	SchemaVersion  int                       `json:"schemaVersion"`
	DefaultDesktop string                    `json:"defaultDesktop"`
	DefaultCLI     string                    `json:"defaultCLI"`
	Profiles       map[string]ChannelProfile `json:"profiles"`
}

var (
	profileRegistry   profileRegistryFile
	DefaultDesktopRev string
	DefaultCLIRev     string
)

func init() {
	if err := json.Unmarshal(embeddedProfilesJSON, &profileRegistry); err != nil {
		panic(fmt.Sprintf("protocol: failed to parse embedded profiles.json: %v", err))
	}
	DefaultDesktopRev = profileRegistry.DefaultDesktop
	if DefaultDesktopRev == "" {
		DefaultDesktopRev = "workbuddy-desktop-v1"
	}
	DefaultCLIRev = profileRegistry.DefaultCLI
	if DefaultCLIRev == "" {
		DefaultCLIRev = "cli-clean-v4"
	}
}

func IsDesktopProtocolRev(rev string) bool {
	p, ok := profileRegistry.Profiles[strings.TrimSpace(rev)]
	return ok && !p.RequiresDeviceToken
}

func ProfileByRev(rev string) (*ChannelProfile, bool) {
	p, ok := profileRegistry.Profiles[strings.TrimSpace(rev)]
	if !ok {
		return nil, false
	}
	cp := p
	return &cp, true
}

func DefaultDesktopProfile() ChannelProfile {
	return profileRegistry.Profiles[DefaultDesktopRev]
}

func DefaultCLIProfile() ChannelProfile {
	return profileRegistry.Profiles[DefaultCLIRev]
}

func ListProfiles() []ChannelProfile {
	out := make([]ChannelProfile, 0, len(profileRegistry.Profiles))
	for _, p := range profileRegistry.Profiles {
		out = append(out, p)
	}
	return out
}

func isCLITuringToken(raw string) bool {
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

// ResolveChannel picks a single canonical ChannelProfile for an account.
// Precedence: exact protocolRev -> desktop markers -> CLI markers -> default CLI.
// Desktop and CLI classification are strictly mutually exclusive.
func ResolveChannel(authChannel, protocolRev, turingChannel string) ChannelProfile {
	revRaw := strings.TrimSpace(protocolRev)
	if revRaw != "" {
		for k, p := range profileRegistry.Profiles {
			if strings.EqualFold(revRaw, k) {
				return p
			}
		}
	}

	ch := strings.ToLower(strings.TrimSpace(authChannel))
	rev := strings.ToLower(revRaw)
	if ch == "workbuddy" || ch == "desktop" || strings.Contains(ch, "desktop") ||
		strings.Contains(rev, "desktop") || strings.HasPrefix(rev, "workbuddy") {
		return DefaultDesktopProfile()
	}

	if strings.Contains(ch, "cli") || strings.Contains(rev, "cli") || isCLITuringToken(turingChannel) {
		return DefaultCLIProfile()
	}

	return DefaultCLIProfile()
}

// ChannelAdapter encapsulates outbound request construction for one protocol channel.
// Adding a new channel version requires adding its profile in profiles.json and
// registering a matching adapter here, instead of scattering if/else branches.
type ChannelAdapter interface {
	Profile() ChannelProfile
	ChatURL(override string) string
	RefreshURL(realm, domain, override string) string
	BillingURL(realm, override string) string
	PreviewHeaders(p PreviewHeaderParams) map[string]string
}

type PreviewHeaderParams struct {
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
	DeviceID       string
	MachineID      string
	DeviceToken    string
}

type cliAdapter struct {
	profile ChannelProfile
}

func (a cliAdapter) Profile() ChannelProfile { return a.profile }
func (a cliAdapter) ChatURL(override string) string {
	return UpstreamBase("cn", override) + a.profile.Paths.Chat
}
func (a cliAdapter) RefreshURL(realm, domain, override string) string {
	return RefreshBase(realm, domain, override) + a.profile.Paths.Refresh
}
func (a cliAdapter) BillingURL(realm, override string) string {
	return UpstreamBase(realm, override) + a.profile.Paths.ResourceSummary
}
func (a cliAdapter) PreviewHeaders(p PreviewHeaderParams) map[string]string {
	return PreviewHeaders(ChatHeaderParams{
		Realm:          p.Realm,
		Domain:         p.Domain,
		UID:            p.UID,
		AccessToken:    p.AccessToken,
		EnterpriseID:   p.EnterpriseID,
		ClientVersion:  p.ClientVersion,
		ClientPlatform: p.ClientPlatform,
		ClientProduct:  p.ClientProduct,
		OS:             p.OS,
		Arch:           p.Arch,
		NodeVersion:    p.NodeVersion,
		DeviceToken:    p.DeviceToken,
	})
}

type desktopAdapter struct {
	profile ChannelProfile
}

func (a desktopAdapter) Profile() ChannelProfile { return a.profile }
func (a desktopAdapter) ChatURL(override string) string {
	return DesktopChatURLWithOverride(override)
}
func (a desktopAdapter) RefreshURL(_, _, override string) string {
	return DesktopRefreshURLWithOverride(override)
}
func (a desktopAdapter) BillingURL(_, override string) string {
	return DesktopBillingURLWithOverride(override)
}
func (a desktopAdapter) PreviewHeaders(p PreviewHeaderParams) map[string]string {
	return PreviewDesktopHeaders(DesktopChatHeaderParams{
		Domain:       p.Domain,
		UID:          p.UID,
		AccessToken:  p.AccessToken,
		EnterpriseID: p.EnterpriseID,
		Arch:         p.Arch,
		DeviceID:     p.DeviceID,
		MachineID:    p.MachineID,
	})
}

var channelAdapters = map[string]ChannelAdapter{}

func init() {
	RegisterAdapter(cliAdapter{profile: DefaultCLIProfile()})
	RegisterAdapter(desktopAdapter{profile: DefaultDesktopProfile()})
}

func RegisterAdapter(a ChannelAdapter) {
	if a == nil {
		return
	}
	rev := strings.TrimSpace(a.Profile().ProtocolRev)
	if rev != "" {
		channelAdapters[rev] = a
	}
}

func AdapterFor(authChannel, protocolRev, turingChannel string) ChannelAdapter {
	prof := ResolveChannel(authChannel, protocolRev, turingChannel)
	if ad, ok := channelAdapters[prof.ProtocolRev]; ok {
		return ad
	}
	return cliAdapter{profile: DefaultCLIProfile()}
}

func redactSecret(s string) string {
	if len(s) > 12 {
		return s[:6] + "…" + s[len(s)-4:]
	}
	if s != "" {
		return "***"
	}
	return ""
}

func headersToPreviewMap(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k, vals := range h {
		if len(vals) > 0 {
			out[k] = vals[0]
		}
	}
	return out
}
