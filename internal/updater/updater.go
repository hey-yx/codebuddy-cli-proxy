package updater

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"workbuddy2api-pure/internal/buildinfo"
	"workbuddy2api-pure/internal/config"
	"workbuddy2api-pure/internal/proxy"
)

const (
	StateIdle        = "idle"
	StateChecking    = "checking"
	StateDownloading = "downloading"
	StateVerifying   = "verifying"
	StateInstalling  = "installing"
	StateRestarting  = "restarting"
	StateFailed      = "failed"

	DefaultAPIBaseURL  = "https://api.github.com"
	DefaultWebBaseURL  = "https://github.com"
	CheckInterval      = 24 * time.Hour
	StartupCheckDelay  = 20 * time.Second
	BackgroundPollTick = 5 * time.Minute

	maxReleasesBodyBytes = 2 << 20   // 2 MB
	maxChecksumsBytes    = 256 << 10 // 256 KB
	maxAssetBytes        = 128 << 20 // 128 MB
	maxBinaryBytes       = 128 << 20 // 128 MB
	maxReleaseNotesRunes = 4000
	checksumsAssetName   = "SHA256SUMS.txt"
	userAgent            = "workbuddy2api-pure-updater"
	smokeTestTimeout     = 5 * time.Second
	restartDelay         = 600 * time.Millisecond
)

var (
	repoRe        = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)
	releaseTagRe  = regexp.MustCompile(`/releases/tag/([^/?#]+)`)
	sha256HexRe   = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	ErrBusy               = errors.New("当前正在执行检查或更新任务，请稍候")
	ErrCannotSelf         = errors.New("当前运行环境不支持原地自动更新")
	ErrNoUpdate           = errors.New("当前已是最新版本，没有可安装的更新")
	errInvalidGitHubToken = errors.New("GitHub Token 无效或已过期 (HTTP 401)")
)

type Options struct {
	Config      *config.Manager
	DataDir     string
	Version     string
	Commit      string
	BuildDate   string
	Repo        string
	APIBaseURL  string
	WebBaseURL  string
	ExePath     string
	GOOS        string
	GOARCH      string
	ForceEnv    *RuntimeEnv
	RestartFunc func(exePath string) error
	RestartWait time.Duration
	SkipSmoke   bool
	Logger      func(format string, args ...any)
}

type Status struct {
	CurrentVersion    string `json:"currentVersion"`
	Commit            string `json:"commit"`
	BuildDate         string `json:"buildDate,omitempty"`
	OS                string `json:"os"`
	Arch              string `json:"arch"`
	Repo              string `json:"repo"`
	DeployMode        string `json:"deployMode"`
	CanSelfUpdate     bool   `json:"canSelfUpdate"`
	SelfUpdateReason  string `json:"selfUpdateReason,omitempty"`
	DockerUpgradeHint string `json:"dockerUpgradeHint,omitempty"`

	AutoCheck         bool   `json:"autoCheck"`
	ProxySlot         string `json:"proxySlot"`
	HasGitHubToken    bool   `json:"hasGithubToken"`
	GitHubTokenSource string `json:"githubTokenSource,omitempty"`

	LatestVersion   string `json:"latestVersion,omitempty"`
	LatestTag       string `json:"latestTag,omitempty"`
	UpdateAvailable bool   `json:"updateAvailable"`
	ReleaseURL      string `json:"releaseUrl,omitempty"`
	ReleaseNotes    string `json:"releaseNotes,omitempty"`
	PublishedAt     string `json:"publishedAt,omitempty"`
	AssetName       string `json:"assetName,omitempty"`

	State           string `json:"state"`
	Checking        bool   `json:"checking"`
	DownloadedBytes int64  `json:"downloadedBytes,omitempty"`
	TotalBytes      int64  `json:"totalBytes,omitempty"`
	ProgressPct     int    `json:"progressPct,omitempty"`
	LastAttempt     int64  `json:"lastAttempt,omitempty"`
	LastSuccess     int64  `json:"lastSuccess,omitempty"`
	LastError       string `json:"lastError,omitempty"`
	TargetVersion   string `json:"targetVersion,omitempty"`
}

type persistedState struct {
	LatestVersion string `json:"latestVersion,omitempty"`
	LatestTag     string `json:"latestTag,omitempty"`
	ReleaseURL    string `json:"releaseUrl,omitempty"`
	ReleaseNotes  string `json:"releaseNotes,omitempty"`
	PublishedAt   string `json:"publishedAt,omitempty"`
	LastAttempt   int64  `json:"lastAttempt,omitempty"`
	LastSuccess   int64  `json:"lastSuccess,omitempty"`
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type releaseItem struct {
	TagName     string         `json:"tag_name"`
	HTMLURL     string         `json:"html_url"`
	Body        string         `json:"body"`
	PublishedAt string         `json:"published_at"`
	Draft       bool           `json:"draft"`
	Prerelease  bool           `json:"prerelease"`
	Assets      []releaseAsset `json:"assets"`
}

type resolvedRelease struct {
	Version      string
	Tag          string
	ReleaseURL   string
	ReleaseNotes string
	PublishedAt  string
	AssetName    string
	AssetURL     string
	AssetSize    int64
	ChecksumURL  string
}

type Manager struct {
	cfg           *config.Manager
	statePath     string
	currentVer    string
	commit        string
	buildDate     string
	repo          string
	apiBaseURL    string
	webBaseURL    string
	customBases   bool
	goos          string
	goarch        string
	exeOverride   string
	forcedEnv     *RuntimeEnv
	restartFunc   func(exePath string) error
	restartWait   time.Duration
	skipSmoke     bool
	logf          func(format string, args ...any)
	wakeCh        chan struct{}
	mu            sync.RWMutex
	state         string
	checking      bool
	installing    bool
	latest        *resolvedRelease
	downloaded    int64
	totalBytes    int64
	lastAttempt   int64
	lastSuccess   int64
	lastError     string
	targetVersion string
}

func configuredRepo(optRepo string) string {
	candidates := []string{
		config.Env("WBP_UPDATE_REPO", "CCP_UPDATE_REPO"),
		strings.TrimSpace(optRepo),
		strings.TrimSpace(buildinfo.Repo),
	}
	for _, c := range candidates {
		if c != "" && repoRe.MatchString(c) {
			return c
		}
	}
	return "hey-yx/workbuddy2api-pure"
}

func NewManager(opts Options) *Manager {
	info := buildinfo.Current()
	curVer := strings.TrimSpace(opts.Version)
	if curVer == "" {
		curVer = info.Version
	} else {
		curVer = strings.TrimPrefix(strings.TrimPrefix(curVer, "v"), "V")
	}
	commit := strings.TrimSpace(opts.Commit)
	if commit == "" {
		commit = info.Commit
	}
	buildDate := strings.TrimSpace(opts.BuildDate)
	if buildDate == "" {
		buildDate = info.BuildDate
	}
	goos := strings.TrimSpace(opts.GOOS)
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := strings.TrimSpace(opts.GOARCH)
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	apiBase := strings.TrimRight(strings.TrimSpace(opts.APIBaseURL), "/")
	webBase := strings.TrimRight(strings.TrimSpace(opts.WebBaseURL), "/")
	customBases := apiBase != "" || webBase != ""
	if apiBase == "" {
		apiBase = DefaultAPIBaseURL
	}
	if webBase == "" {
		webBase = DefaultWebBaseURL
	}
	rw := opts.RestartWait
	if rw <= 0 {
		rw = restartDelay
	}
	logf := opts.Logger
	if logf == nil {
		logf = log.Printf
	}
	var statePath string
	if strings.TrimSpace(opts.DataDir) != "" {
		statePath = filepath.Join(opts.DataDir, "update-state.json")
	}
	m := &Manager{
		cfg:         opts.Config,
		statePath:   statePath,
		currentVer:  curVer,
		commit:      commit,
		buildDate:   buildDate,
		repo:        configuredRepo(opts.Repo),
		apiBaseURL:  apiBase,
		webBaseURL:  webBase,
		customBases: customBases,
		goos:        goos,
		goarch:      goarch,
		exeOverride: strings.TrimSpace(opts.ExePath),
		forcedEnv:   opts.ForceEnv,
		restartFunc: opts.RestartFunc,
		restartWait: rw,
		skipSmoke:   opts.SkipSmoke,
		logf:        logf,
		wakeCh:      make(chan struct{}, 1),
		state:       StateIdle,
	}
	m.loadState()
	return m
}

func (m *Manager) runtimeEnv() RuntimeEnv {
	if m.forcedEnv != nil {
		return *m.forcedEnv
	}
	return DetectRuntime(m.exeOverride)
}

func (m *Manager) loadState() {
	if m.statePath == "" {
		return
	}
	raw, err := os.ReadFile(m.statePath)
	if err != nil {
		return
	}
	var ps persistedState
	if err := json.Unmarshal(raw, &ps); err != nil {
		return
	}
	m.lastAttempt = ps.LastAttempt
	m.lastSuccess = ps.LastSuccess
	if ps.LatestVersion != "" {
		if _, ok := ParseVersion(ps.LatestVersion); ok {
			m.latest = &resolvedRelease{
				Version:      ps.LatestVersion,
				Tag:          ps.LatestTag,
				ReleaseURL:   m.sanitizeURL(ps.ReleaseURL),
				ReleaseNotes: truncateRunes(ps.ReleaseNotes, maxReleaseNotesRunes),
				PublishedAt:  ps.PublishedAt,
			}
		}
	}
}

func (m *Manager) saveStateLocked() {
	if m.statePath == "" {
		return
	}
	ps := persistedState{
		LastAttempt: m.lastAttempt,
		LastSuccess: m.lastSuccess,
	}
	if m.latest != nil {
		ps.LatestVersion = m.latest.Version
		ps.LatestTag = m.latest.Tag
		ps.ReleaseURL = m.latest.ReleaseURL
		ps.ReleaseNotes = m.latest.ReleaseNotes
		ps.PublishedAt = m.latest.PublishedAt
	}
	data, err := json.MarshalIndent(ps, "", "  ")
	if err != nil {
		return
	}
	_ = config.AtomicWriteFile(m.statePath, append(data, '\n'), 0600)
}

func (m *Manager) resolveGitHubToken() (string, string) {
	if m.cfg != nil {
		if tok := strings.TrimSpace(m.cfg.Snapshot().UpdateGitHubToken); tok != "" {
			return tok, "config"
		}
	}
	if tok := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); tok != "" {
		return tok, "env"
	}
	return "", ""
}

func (m *Manager) Status() Status {
	env := m.runtimeEnv()
	var autoCheck bool
	var proxySlot string
	if m.cfg != nil {
		snap := m.cfg.Snapshot()
		autoCheck = snap.UpdateAutoCheck
		proxySlot = snap.UpdateProxySlot
	}
	tok, tokSrc := m.resolveGitHubToken()

	m.mu.RLock()
	defer m.mu.RUnlock()

	st := Status{
		CurrentVersion:    m.currentVer,
		Commit:            m.commit,
		BuildDate:         m.buildDate,
		OS:                m.goos,
		Arch:              m.goarch,
		Repo:              m.repo,
		DeployMode:        env.DeployMode,
		CanSelfUpdate:     env.CanSelfUpdate,
		SelfUpdateReason:  env.SelfUpdateReason,
		DockerUpgradeHint: env.DockerUpgradeHint,
		AutoCheck:         autoCheck,
		ProxySlot:         proxySlot,
		HasGitHubToken:    tok != "",
		GitHubTokenSource: tokSrc,
		State:             m.state,
		Checking:          m.checking,
		DownloadedBytes:   m.downloaded,
		TotalBytes:        m.totalBytes,
		LastAttempt:       m.lastAttempt,
		LastSuccess:       m.lastSuccess,
		LastError:         m.lastError,
		TargetVersion:     m.targetVersion,
	}
	if m.totalBytes > 0 && m.downloaded > 0 {
		pct := int((m.downloaded * 100) / m.totalBytes)
		if pct > 100 {
			pct = 100
		}
		st.ProgressPct = pct
	}
	if m.latest != nil {
		st.LatestVersion = m.latest.Version
		st.LatestTag = m.latest.Tag
		st.UpdateAvailable = IsNewer(m.latest.Version, m.currentVer)
		st.ReleaseURL = m.latest.ReleaseURL
		st.ReleaseNotes = m.latest.ReleaseNotes
		st.PublishedAt = m.latest.PublishedAt
		st.AssetName = m.latest.AssetName
	}
	return st
}

func (m *Manager) Wake() {
	select {
	case m.wakeCh <- struct{}{}:
	default:
	}
}

func (m *Manager) StartBackground(ctx context.Context) {
	go func() {
		timer := time.NewTimer(StartupCheckDelay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			m.maybeAutoCheck(ctx)
		case <-m.wakeCh:
			m.maybeAutoCheck(ctx)
		}

		ticker := time.NewTicker(BackgroundPollTick)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.maybeAutoCheck(ctx)
			case <-m.wakeCh:
				m.maybeAutoCheck(ctx)
			}
		}
	}()
}

func (m *Manager) maybeAutoCheck(ctx context.Context) {
	if m.cfg == nil {
		return
	}
	if !m.cfg.Snapshot().UpdateAutoCheck {
		return
	}
	m.mu.RLock()
	last := m.lastAttempt
	busy := m.checking || m.installing
	m.mu.RUnlock()
	if busy {
		return
	}
	if last > 0 && time.Since(time.Unix(last, 0)) < CheckInterval {
		return
	}
	cCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	_ = m.Check(cCtx, false)
}

func (m *Manager) buildHTTPClient(timeout time.Duration, followRedirects bool) (*http.Client, error) {
	var proxyURL string
	useEnvProxy := false
	if m.cfg != nil {
		snap := m.cfg.Snapshot()
		slotID := strings.TrimSpace(snap.UpdateProxySlot)
		if slotID == "system" {
			useEnvProxy = true
		} else if slotID != "" {
			if slot, ok := m.cfg.ResolveProxySlot(slotID); ok {
				proxyURL = proxy.ExpandProxyTemplate(slot.URL, "updater")
			}
		}
	}

	var tr *http.Transport
	var err error
	if useEnvProxy {
		tr, err = proxy.NewProxyTransport("")
		if err != nil {
			return nil, err
		}
		tr.Proxy = http.ProxyFromEnvironment
	} else {
		tr, err = proxy.NewProxyTransport(proxyURL)
		if err != nil {
			return nil, err
		}
	}

	client := &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}
	if !followRedirects {
		client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
	return client, nil
}

func (m *Manager) sanitizeURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	if m.customBases {
		if u.Scheme != "http" && u.Scheme != "https" {
			return ""
		}
		return s
	}
	if u.Scheme != "https" {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "github.com" || host == "objects.githubusercontent.com" || host == "release-assets.githubusercontent.com" {
		return s
	}
	return ""
}

func expectedAssetNames(ver, goos, goarch string) []string {
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}
	clean := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(ver), "v"), "V")
	return []string{
		fmt.Sprintf("workbuddy2api-pure_%s_%s_%s%s", clean, goos, goarch, ext),
		fmt.Sprintf("workbuddy2api-pure_v%s_%s_%s%s", clean, goos, goarch, ext),
		fmt.Sprintf("codebuddy-cli-proxy_%s_%s_%s%s", clean, goos, goarch, ext),
		fmt.Sprintf("codebuddy-cli-proxy_v%s_%s_%s%s", clean, goos, goarch, ext),
	}
}

func (m *Manager) resolveFromReleaseItem(item releaseItem, ver SemVer) resolvedRelease {
	res := resolvedRelease{
		Version:      ver.String(),
		Tag:          strings.TrimSpace(item.TagName),
		ReleaseURL:   m.sanitizeURL(item.HTMLURL),
		ReleaseNotes: truncateRunes(strings.TrimSpace(item.Body), maxReleaseNotesRunes),
		PublishedAt:  strings.TrimSpace(item.PublishedAt),
	}
	candidates := expectedAssetNames(res.Version, m.goos, m.goarch)
	for _, a := range item.Assets {
		name := strings.TrimSpace(a.Name)
		dl := m.sanitizeURL(a.BrowserDownloadURL)
		if dl == "" {
			continue
		}
		if strings.EqualFold(name, checksumsAssetName) {
			res.ChecksumURL = dl
			continue
		}
		for _, want := range candidates {
			if name == want {
				res.AssetName = name
				res.AssetURL = dl
				res.AssetSize = a.Size
				break
			}
		}
	}
	return res
}

func (m *Manager) Check(ctx context.Context, manual bool) Status {
	m.mu.Lock()
	if m.checking || m.installing {
		m.mu.Unlock()
		return m.Status()
	}
	if !manual && m.cfg != nil && !m.cfg.Snapshot().UpdateAutoCheck {
		m.mu.Unlock()
		return m.Status()
	}
	m.checking = true
	prevState := m.state
	if m.state == StateIdle || m.state == StateFailed {
		m.state = StateChecking
	}
	m.lastAttempt = time.Now().Unix()
	m.lastError = ""
	m.mu.Unlock()

	rel, err := m.fetchLatestRelease(ctx)

	m.mu.Lock()
	m.checking = false
	if err != nil {
		m.lastError = err.Error()
		if m.state == StateChecking {
			m.state = prevState
		}
		m.saveStateLocked()
		m.mu.Unlock()
		m.logf("updater: check failed: %s", err.Error())
		return m.Status()
	}

	m.lastSuccess = time.Now().Unix()
	m.lastError = ""
	if rel != nil {
		m.latest = rel
		if IsNewer(rel.Version, m.currentVer) {
			m.logf("updater: new version available: v%s (current v%s)", rel.Version, m.currentVer)
		}
	} else {
		m.latest = nil
	}
	if m.state == StateChecking {
		m.state = StateIdle
	}
	m.saveStateLocked()
	m.mu.Unlock()
	return m.Status()
}

func (m *Manager) fetchLatestRelease(ctx context.Context) (*resolvedRelease, error) {
	rel, apiErr := m.fetchViaAPI(ctx)
	if apiErr == nil {
		return rel, nil
	}
	// Do not swallow invalid token errors; surface them so the user can fix/clear it.
	if errors.Is(apiErr, errInvalidGitHubToken) {
		return nil, apiErr
	}
	// Fallback to web redirect (/releases/latest -> /releases/tag/<tag>) to avoid
	// anonymous GitHub API rate limits (60 req/hr/IP).
	fallback, webErr := m.fetchViaWebRedirect(ctx)
	if webErr == nil {
		return fallback, nil
	}
	return nil, apiErr
}

func (m *Manager) fetchViaAPI(ctx context.Context) (*resolvedRelease, error) {
	client, err := m.buildHTTPClient(12*time.Second, true)
	if err != nil {
		return nil, fmt.Errorf("构造更新请求客户端失败: %w", err)
	}
	endpoint := fmt.Sprintf("%s/repos/%s/releases?per_page=10", m.apiBaseURL, m.repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.New("构造 GitHub API 请求失败")
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", userAgent)
	tok, _ := m.resolveGitHubToken()
	if tok != "" {
		if u, uErr := url.Parse(endpoint); uErr == nil && (m.customBases || strings.EqualFold(u.Hostname(), "api.github.com")) {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 GitHub API 失败: %s", shortNetErr(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized && tok != "" {
			return nil, errInvalidGitHubToken
		}
		if (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests) && tok == "" {
			return nil, fmt.Errorf("GitHub API 请求过于频繁 (HTTP %d)，请在下方配置 GitHub Token 使用个人额度", resp.StatusCode)
		}
		return nil, fmt.Errorf("GitHub API 返回 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReleasesBodyBytes))
	if err != nil {
		return nil, errors.New("读取 GitHub Releases 响应失败")
	}
	var items []releaseItem
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, errors.New("解析 GitHub Releases JSON 失败")
	}

	var bestVer SemVer
	var bestItem *releaseItem
	for i := range items {
		it := items[i]
		if it.Draft || it.Prerelease {
			continue
		}
		sv, ok := ParseVersion(it.TagName)
		if !ok {
			continue
		}
		if bestItem == nil || sv.Compare(bestVer) > 0 {
			bestVer = sv
			cp := it
			bestItem = &cp
		}
	}
	if bestItem == nil {
		return nil, nil
	}
	resolved := m.resolveFromReleaseItem(*bestItem, bestVer)
	return &resolved, nil
}

func (m *Manager) fetchViaWebRedirect(ctx context.Context) (*resolvedRelease, error) {
	client, err := m.buildHTTPClient(12*time.Second, false)
	if err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("%s/%s/releases/latest", m.webBaseURL, m.repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	loc := strings.TrimSpace(resp.Header.Get("Location"))
	if loc == "" {
		return nil, fmt.Errorf("no redirect location (HTTP %d)", resp.StatusCode)
	}
	if strings.HasPrefix(loc, "/") {
		loc = m.webBaseURL + loc
	}
	matches := releaseTagRe.FindStringSubmatch(loc)
	if matches == nil {
		return nil, errors.New("redirect target missing release tag")
	}
	tag := strings.TrimSpace(matches[1])
	sv, ok := ParseVersion(tag)
	if !ok {
		return nil, fmt.Errorf("non-semver tag %q", tag)
	}
	verStr := sv.String()
	assetName := expectedAssetNames(verStr, m.goos, m.goarch)[0]
	baseDL := fmt.Sprintf("%s/%s/releases/download/%s", m.webBaseURL, m.repo, url.PathEscape(tag))
	return &resolvedRelease{
		Version:     verStr,
		Tag:         tag,
		ReleaseURL:  m.sanitizeURL(loc),
		AssetName:   assetName,
		AssetURL:    m.sanitizeURL(baseDL + "/" + assetName),
		ChecksumURL: m.sanitizeURL(baseDL + "/" + checksumsAssetName),
	}, nil
}

func (m *Manager) StartInstall(ctx context.Context) (Status, error) {
	env := m.runtimeEnv()
	if !env.CanSelfUpdate {
		return m.Status(), ErrCannotSelf
	}

	m.mu.Lock()
	if m.installing || m.checking {
		m.mu.Unlock()
		return m.Status(), ErrBusy
	}
	rel := m.latest
	m.mu.Unlock()

	if rel == nil || !IsNewer(rel.Version, m.currentVer) || rel.AssetURL == "" || rel.ChecksumURL == "" {
		m.Check(ctx, true)
		m.mu.RLock()
		rel = m.latest
		m.mu.RUnlock()
	}

	if rel == nil || !IsNewer(rel.Version, m.currentVer) {
		return m.Status(), ErrNoUpdate
	}
	if rel.AssetURL == "" || rel.AssetName == "" {
		return m.Status(), fmt.Errorf("该版本未提供适配 %s/%s 的二进制压缩包", m.goos, m.goarch)
	}
	if rel.ChecksumURL == "" {
		return m.Status(), fmt.Errorf("该版本缺少 %s 校验文件，已拒绝自动更新", checksumsAssetName)
	}

	m.mu.Lock()
	if m.installing {
		m.mu.Unlock()
		return m.Status(), ErrBusy
	}
	relCopy := *rel
	m.installing = true
	m.state = StateDownloading
	m.downloaded = 0
	m.totalBytes = relCopy.AssetSize
	m.lastError = ""
	m.targetVersion = relCopy.Version
	m.mu.Unlock()

	go m.runInstall(relCopy, env.ExePath)
	return m.Status(), nil
}

func (m *Manager) failInstall(msg string) {
	m.mu.Lock()
	m.installing = false
	m.state = StateFailed
	m.lastError = msg
	m.mu.Unlock()
	m.logf("updater: install failed: %s", msg)
}

func (m *Manager) runInstall(rel resolvedRelease, exePath string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	client, err := m.buildHTTPClient(4*time.Minute, true)
	if err != nil {
		m.failInstall("初始化下载客户端失败: " + err.Error())
		return
	}

	// 1. Download SHA256SUMS.txt
	expectedHash, err := m.fetchExpectedChecksum(ctx, client, rel.ChecksumURL, rel.AssetName)
	if err != nil {
		m.failInstall(err.Error())
		return
	}

	// 2. Stream archive to temp file in the same directory as exePath
	dir := filepath.Dir(exePath)
	archiveTmp, err := os.CreateTemp(dir, ".ccp-update-*.tmp")
	if err != nil {
		m.failInstall("创建临时下载文件失败: " + err.Error())
		return
	}
	archivePath := archiveTmp.Name()
	defer os.Remove(archivePath)

	gotHash, err := m.downloadWithHash(ctx, client, rel.AssetURL, archiveTmp)
	_ = archiveTmp.Close()
	if err != nil {
		m.failInstall(err.Error())
		return
	}

	// 3. Verify SHA-256
	m.mu.Lock()
	m.state = StateVerifying
	m.mu.Unlock()
	if subtle.ConstantTimeCompare([]byte(strings.ToLower(gotHash)), []byte(strings.ToLower(expectedHash))) != 1 {
		m.failInstall(fmt.Sprintf("SHA-256 校验不匹配（期望 %s，实际 %s）", expectedHash[:12], gotHash[:12]))
		return
	}

	// 4. Extract binary safely
	m.mu.Lock()
	m.state = StateInstalling
	m.mu.Unlock()
	newBinPath := filepath.Join(dir, fmt.Sprintf(".ccp-new-%d", os.Getpid()))
	if err := extractBinary(archivePath, rel.AssetName, newBinPath, m.goos); err != nil {
		_ = os.Remove(newBinPath)
		m.failInstall("解包新版本失败: " + err.Error())
		return
	}
	cleanupNew := true
	defer func() {
		if cleanupNew {
			_ = os.Remove(newBinPath)
		}
	}()

	// 5. Smoke test new binary (--version)
	if !m.skipSmoke {
		if err := smokeTestBinary(ctx, newBinPath); err != nil {
			m.failInstall("新版本预检失败: " + err.Error())
			return
		}
	}

	// 6. Atomic backup + replace
	bakPath := exePath + ".bak"
	_ = os.Remove(bakPath)
	if err := os.Rename(exePath, bakPath); err != nil {
		m.failInstall("备份当前可执行文件失败: " + err.Error())
		return
	}
	if err := os.Rename(newBinPath, exePath); err != nil {
		_ = os.Rename(bakPath, exePath)
		m.failInstall("替换可执行文件失败（已回滚）: " + err.Error())
		return
	}
	cleanupNew = false

	// 7. Signal restarting so UI polls for the new version
	m.mu.Lock()
	m.state = StateRestarting
	m.lastError = ""
	m.mu.Unlock()
	m.logf("updater: v%s installed successfully, restarting...", rel.Version)

	time.Sleep(m.restartWait)

	if m.restartFunc != nil {
		if err := m.restartFunc(exePath); err != nil {
			// Try restoring backup if restart signal itself failed.
			if rErr := os.Rename(bakPath, exePath); rErr != nil {
				m.failInstall("重启失败且回滚失败: " + err.Error())
				return
			}
			m.failInstall("触发重启失败（已回滚）: " + err.Error())
			return
		}
	}
	m.mu.Lock()
	m.installing = false
	m.mu.Unlock()
}

func (m *Manager) fetchExpectedChecksum(ctx context.Context, client *http.Client, checksumURL, assetName string) (string, error) {
	safeURL := m.sanitizeURL(checksumURL)
	if safeURL == "" {
		return "", errors.New("校验文件下载地址不合法")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, safeURL, nil)
	if err != nil {
		return "", errors.New("构造校验文件请求失败")
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载 %s 失败: %s", checksumsAssetName, shortNetErr(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载 %s 返回 HTTP %d", checksumsAssetName, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxChecksumsBytes))
	if err != nil {
		return "", errors.New("读取校验文件失败")
	}
	hash, ok := parseChecksumForAsset(data, assetName)
	if !ok {
		return "", fmt.Errorf("%s 中未找到 %s 的 SHA-256 校验值", checksumsAssetName, assetName)
	}
	return hash, nil
}

func parseChecksumForAsset(data []byte, assetName string) (string, bool) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hash := strings.TrimSpace(fields[0])
		name := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(fields[1]), "*"), "./")
		if name == assetName && sha256HexRe.MatchString(hash) {
			return strings.ToLower(hash), true
		}
	}
	return "", false
}

func (m *Manager) downloadWithHash(ctx context.Context, client *http.Client, assetURL string, dst io.Writer) (string, error) {
	safeURL := m.sanitizeURL(assetURL)
	if safeURL == "" {
		return "", errors.New("更新包下载地址不合法")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, safeURL, nil)
	if err != nil {
		return "", errors.New("构造更新包下载请求失败")
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载更新包失败: %s", shortNetErr(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载更新包返回 HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxAssetBytes {
		return "", errors.New("更新包体积超出安全上限")
	}
	if resp.ContentLength > 0 {
		m.mu.Lock()
		m.totalBytes = resp.ContentLength
		m.mu.Unlock()
	}

	hasher := sha256.New()
	limited := io.LimitReader(resp.Body, maxAssetBytes+1)
	buf := make([]byte, 32*1024)
	var written int64
	for {
		n, rErr := limited.Read(buf)
		if n > 0 {
			written += int64(n)
			if written > maxAssetBytes {
				return "", errors.New("更新包体积超出安全上限")
			}
			if _, wErr := dst.Write(buf[:n]); wErr != nil {
				return "", fmt.Errorf("写入临时文件失败: %w", wErr)
			}
			_, _ = hasher.Write(buf[:n])
			m.mu.Lock()
			m.downloaded = written
			m.mu.Unlock()
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			return "", fmt.Errorf("读取更新包流失败: %s", shortNetErr(rErr))
		}
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func extractBinary(archivePath, assetName, dstPath, goos string) error {
	wantName := "workbuddy2api-pure"
	legacyName := "codebuddy-cli-proxy"
	if goos == "windows" {
		wantName = "workbuddy2api-pure.exe"
		legacyName = "codebuddy-cli-proxy.exe"
	}
	var err error
	if strings.HasSuffix(strings.ToLower(assetName), ".zip") {
		err = extractFromZip(archivePath, wantName, dstPath)
		if err != nil {
			err = extractFromZip(archivePath, legacyName, dstPath)
		}
		return err
	}
	err = extractFromTarGz(archivePath, wantName, dstPath)
	if err != nil {
		err = extractFromTarGz(archivePath, legacyName, dstPath)
	}
	return err
}

func extractFromTarGz(archivePath, wantName, dstPath string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	gzr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gzr.Close()
	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		clean := filepath.Clean(hdr.Name)
		if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
			continue
		}
		if filepath.Base(clean) != wantName {
			continue
		}
		return writeLimitedBinary(tr, dstPath)
	}
	return fmt.Errorf("压缩包中未找到 %s", wantName)
}

func extractFromZip(archivePath, wantName, dstPath string) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		clean := filepath.Clean(zf.Name)
		if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
			continue
		}
		if filepath.Base(clean) != wantName {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		wErr := writeLimitedBinary(rc, dstPath)
		_ = rc.Close()
		return wErr
	}
	return fmt.Errorf("压缩包中未找到 %s", wantName)
}

func writeLimitedBinary(src io.Reader, dstPath string) error {
	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(src, maxBinaryBytes+1))
	if err != nil {
		_ = out.Close()
		return err
	}
	if n > maxBinaryBytes {
		_ = out.Close()
		return errors.New("解压后二进制超出安全上限")
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	_ = os.Chmod(dstPath, 0755)
	return nil
}

func smokeTestBinary(ctx context.Context, binPath string) error {
	tCtx, cancel := context.WithTimeout(ctx, smokeTestTimeout)
	defer cancel()
	cmd := exec.CommandContext(tCtx, binPath, "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v (%s)", err, strings.TrimSpace(string(out)))
	}
	outStr := string(out)
	if !strings.Contains(outStr, "workbuddy2api-pure") && !strings.Contains(outStr, "codebuddy-cli-proxy") {
		return fmt.Errorf("输出不符合预期: %q", strings.TrimSpace(outStr))
	}
	return nil
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

func shortNetErr(err error) string {
	if err == nil {
		return ""
	}
	s := strings.TrimSpace(err.Error())
	if len(s) > 160 {
		return s[:160] + "…"
	}
	return s
}
