package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"workbuddy2api-pure/internal/buildinfo"
	"workbuddy2api-pure/internal/config"
	"workbuddy2api-pure/internal/protocol"
	"workbuddy2api-pure/internal/store"
	"workbuddy2api-pure/internal/updater"
)

var Version = buildinfo.NormalizedVersion()

const (
	sessionCookieName       = "wbp_session"
	legacySessionCookieName = "ccp_session"
	sessionTTL          = 7 * 24 * time.Hour
	maxRequestLogs      = 10000
	listRequestLimit    = 200
	maxListRequestLimit = 1000
)

type RequestLog struct {
	ID                  string `json:"id"`
	Time                int64  `json:"time"`
	Model               string `json:"model"`
	Realm               string `json:"realm"`
	UID                 string `json:"uid"`
	AccountName         string `json:"accountName"`
	Status              int    `json:"status"`
	LatencyMs           int64  `json:"latencyMs"`
	QueueWaitMs         int64  `json:"queueWaitMs,omitempty"`
	TTFTMs              int64  `json:"ttftMs,omitempty"`
	PromptTokens        int    `json:"promptTokens"`
	CompletionTokens    int    `json:"completionTokens"`
	CachedTokens        int    `json:"cachedTokens,omitempty"`
	CacheCreationTokens int     `json:"cacheCreationTokens,omitempty"`
	ReasoningTokens     int     `json:"reasoningTokens,omitempty"`
	Credits             float64 `json:"credits,omitempty"`
	Stream              bool    `json:"stream"`
	Error               string `json:"error,omitempty"`
}

type loginAttempt struct {
	fails       int
	windowStart int64
}

type convState struct {
	convID          string
	contextWindowID string
	stepIndex       int
	lastMsgID       string
	updatedAt       int64
}

type Server struct {
	cfg      *config.Manager
	pool     *store.Pool
	updater  *updater.Manager
	mux      *http.ServeMux
	webFS    fs.FS
	started  int64
	sessMu   sync.RWMutex
	sessPath string
	sessions map[string]int64
	failMu   sync.Mutex
	fails    map[string]*loginAttempt
	convMu   sync.Mutex
	convs    map[string]*convState
	logMu    sync.RWMutex
	logPath  string
	logs     []RequestLog
}

func New(cfg *config.Manager, pool *store.Pool, webFS fs.FS) *Server {
	s := &Server{
		cfg:      cfg,
		pool:     pool,
		mux:      http.NewServeMux(),
		webFS:    webFS,
		started:  time.Now().Unix(),
		sessions: make(map[string]int64),
		fails:    make(map[string]*loginAttempt),
		convs:    make(map[string]*convState),
		logs:     make([]RequestLog, 0, maxRequestLogs),
	}
	s.registerRoutes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.withCORS(s.mux)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /health", s.handleHealth)
	s.mux.HandleFunc("GET /v1/models", s.handleModels)
	s.mux.HandleFunc("POST /v1/chat/completions", s.handleChatCompletions)

	s.mux.HandleFunc("POST /api/admin/login", s.handleAdminLogin)
	s.mux.HandleFunc("POST /api/admin/logout", s.handleAdminLogout)
	s.mux.HandleFunc("GET /api/admin/me", s.handleAdminMe)

	s.mux.HandleFunc("GET /api/admin/overview", s.requireAdmin(s.handleOverview))
	s.mux.HandleFunc("GET /api/admin/accounts", s.requireAdmin(s.handleListAccounts))
	s.mux.HandleFunc("POST /api/admin/accounts/import", s.requireAdmin(s.handleImportAccounts))
	s.mux.HandleFunc("POST /api/admin/accounts/cleanup", s.requireAdmin(s.handleCleanupAccounts))
	s.mux.HandleFunc("PATCH /api/admin/accounts/{uid}", s.requireAdmin(s.handleUpdateAccount))
	s.mux.HandleFunc("DELETE /api/admin/accounts/{uid}", s.requireAdmin(s.handleDeleteAccount))
	s.mux.HandleFunc("POST /api/admin/accounts/{uid}/refresh", s.requireAdmin(s.handleRefreshAccount))
	s.mux.HandleFunc("POST /api/admin/accounts/{uid}/credits", s.requireAdmin(s.handleCreditsAccount))
	s.mux.HandleFunc("POST /api/admin/accounts/{uid}/test", s.requireAdmin(s.handleTestAccount))
	s.mux.HandleFunc("POST /api/admin/accounts/{uid}/cooldowns/clear", s.requireAdmin(s.handleClearAccountCooldown))
	s.mux.HandleFunc("POST /api/admin/hold/clear", s.requireAdmin(s.handleClearHold))

	s.mux.HandleFunc("GET /api/admin/requests", s.requireAdmin(s.handleListRequests))
	s.mux.HandleFunc("GET /api/admin/stats", s.requireAdmin(s.handleUsageStats))
	s.mux.HandleFunc("DELETE /api/admin/requests", s.requireAdmin(s.handleClearRequests))
	s.mux.HandleFunc("GET /api/admin/models", s.requireAdmin(s.handleAdminModels))

	s.mux.HandleFunc("GET /api/admin/proxies", s.requireAdmin(s.handleListProxies))
	s.mux.HandleFunc("POST /api/admin/proxies", s.requireAdmin(s.handleUpsertProxy))
	s.mux.HandleFunc("POST /api/admin/proxies/{id}/test", s.requireAdmin(s.handleTestProxy))
	s.mux.HandleFunc("DELETE /api/admin/proxies/{id}", s.requireAdmin(s.handleDeleteProxy))

	s.mux.HandleFunc("GET /api/admin/keys", s.requireAdmin(s.handleListKeys))
	s.mux.HandleFunc("POST /api/admin/keys", s.requireAdmin(s.handleCreateKey))
	s.mux.HandleFunc("PATCH /api/admin/keys/{id}", s.requireAdmin(s.handleToggleKey))
	s.mux.HandleFunc("DELETE /api/admin/keys/{id}", s.requireAdmin(s.handleDeleteKey))

	s.mux.HandleFunc("PATCH /api/admin/settings", s.requireAdmin(s.handleUpdateSettings))
	s.mux.HandleFunc("POST /api/admin/settings/device-token/reload", s.requireAdmin(s.handleReloadDeviceToken))

	s.mux.HandleFunc("GET /api/admin/update/status", s.requireAdmin(s.handleUpdateStatus))
	s.mux.HandleFunc("POST /api/admin/update/check", s.requireAdmin(s.handleUpdateCheck))
	s.mux.HandleFunc("POST /api/admin/update/install", s.requireAdmin(s.handleUpdateInstall))

	s.mux.HandleFunc("GET /api/admin/device-token", s.requireAdminOrAPIKey(s.handleGetDeviceToken))
	s.mux.HandleFunc("PUT /api/admin/device-token", s.requireAdminOrAPIKey(s.handlePutDeviceToken))
	s.mux.HandleFunc("PUT /api/admin/device-token/accounts/{uid}", s.requireAdminOrAPIKey(s.handlePutAccountDeviceToken))
	s.mux.HandleFunc("DELETE /api/admin/device-token", s.requireAdminOrAPIKey(s.handleDeleteDeviceToken))
	s.mux.HandleFunc("DELETE /api/admin/device-token/accounts/{uid}", s.requireAdminOrAPIKey(s.handleDeleteAccountDeviceToken))

	s.mux.HandleFunc("GET /api/admin/device-token/feeders", s.requireAdmin(s.handleListFeeders))
	s.mux.HandleFunc("POST /api/admin/device-token/feeders", s.requireAdmin(s.handleUpsertFeeder))
	s.mux.HandleFunc("POST /api/admin/device-token/feeders/import", s.requireAdmin(s.handleImportFeeders))
	s.mux.HandleFunc("POST /api/admin/device-token/feeders/test", s.requireAdmin(s.handleTestFeeder))
	s.mux.HandleFunc("POST /api/admin/device-token/default-feeder", s.requireAdmin(s.handleSetDefaultFeeder))
	s.mux.HandleFunc("DELETE /api/admin/device-token/feeders/{name}", s.requireAdmin(s.handleDeleteFeeder))

	// Compatible aliases matching workbuddy2api-hub feeder conventions.
	s.mux.HandleFunc("GET /settings/device-token", s.requireAdminOrAPIKey(s.handleGetDeviceToken))
	s.mux.HandleFunc("PUT /settings/device-token", s.requireAdminOrAPIKey(s.handlePutDeviceToken))
	s.mux.HandleFunc("PUT /settings/device-token/accounts/{uid}", s.requireAdminOrAPIKey(s.handlePutAccountDeviceToken))
	s.mux.HandleFunc("DELETE /settings/device-token", s.requireAdminOrAPIKey(s.handleDeleteDeviceToken))
	s.mux.HandleFunc("DELETE /settings/device-token/accounts/{uid}", s.requireAdminOrAPIKey(s.handleDeleteAccountDeviceToken))

	if s.webFS != nil {
		fileServer := http.FileServer(http.FS(s.webFS))
		s.mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/v1/") || strings.HasPrefix(r.URL.Path, "/api/") {
				writeJSONError(w, http.StatusNotFound, "not_found", "endpoint not found")
				return
			}
			if r.URL.Path == "/" || r.URL.Path == "/index.html" {
				w.Header().Set("Cache-Control", "no-store")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			fileServer.ServeHTTP(w, r)
		})
	}
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-API-Key, X-Session-ID")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleAdminModels(w http.ResponseWriter, r *http.Request) {
	realm := strings.TrimSpace(r.URL.Query().Get("realm"))
	writeJSON(w, http.StatusOK, map[string]any{
		"models": protocol.ListModels(realm),
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	views := s.pool.Views()
	ready := 0
	for _, v := range views {
		if v.Status == "ready" {
			ready++
		}
	}
	updSt := s.getUpdater().Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"version":       updSt.CurrentVersion,
		"commit":        updSt.Commit,
		"buildDate":     updSt.BuildDate,
		"deployMode":    updSt.DeployMode,
		"cliVersion":    protocol.CLIVersion,
		"transportMode": s.pool.TransportMode(),
		"nodeVersion":   s.pool.NodeVersion(),
		"accountsTotal": len(views),
		"accountsReady": ready,
		"holdCN":        s.pool.HoldRemaining("cn"),
		"holdIntl":      s.pool.HoldRemaining("intl"),
		"uptimeSeconds": time.Now().Unix() - s.started,
	})
}

func (s *Server) authAPIKey(r *http.Request) (config.APIKey, bool) {
	raw := strings.TrimSpace(r.Header.Get("X-API-Key"))
	if raw == "" {
		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
			raw = strings.TrimSpace(auth[7:])
		}
	}
	return s.cfg.MatchAPIKey(raw)
}

func hashSessionToken(tok string) string {
	sum := sha256.Sum256([]byte("ccp-sess:" + tok))
	return hex.EncodeToString(sum[:])
}

func (s *Server) EnableSessionPersistence(path string) {
	p := strings.TrimSpace(path)
	if p == "" {
		return
	}
	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	s.sessPath = p
	raw, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var loaded map[string]int64
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return
	}
	now := time.Now().Unix()
	for k, exp := range loaded {
		if exp > now {
			s.sessions[k] = exp
		}
	}
}

func (s *Server) persistSessionsLocked() {
	if s.sessPath == "" {
		return
	}
	now := time.Now().Unix()
	for k, exp := range s.sessions {
		if exp <= now {
			delete(s.sessions, k)
		}
	}
	data, err := json.Marshal(s.sessions)
	if err != nil {
		return
	}
	_ = config.AtomicWriteFile(s.sessPath, data, 0600)
}

func (s *Server) createSession() string {
	buf := make([]byte, 24)
	_, _ = rand.Read(buf)
	tok := hex.EncodeToString(buf)
	key := hashSessionToken(tok)
	s.sessMu.Lock()
	s.sessions[key] = time.Now().Add(sessionTTL).Unix()
	s.persistSessionsLocked()
	s.sessMu.Unlock()
	return tok
}

func readSessionCookie(r *http.Request) string {
	if c, err := r.Cookie(sessionCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value)
	}
	if c, err := r.Cookie(legacySessionCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value)
	}
	return ""
}

func (s *Server) validSession(r *http.Request) bool {
	val := readSessionCookie(r)
	if val == "" {
		return false
	}
	key := hashSessionToken(val)
	now := time.Now().Unix()
	s.sessMu.RLock()
	exp, ok := s.sessions[key]
	s.sessMu.RUnlock()
	if !ok || exp <= now {
		return false
	}
	return true
}

func (s *Server) deleteSession(r *http.Request) {
	val := readSessionCookie(r)
	if val == "" {
		return
	}
	key := hashSessionToken(val)
	s.sessMu.Lock()
	delete(s.sessions, key)
	s.persistSessionsLocked()
	s.sessMu.Unlock()
}

func (s *Server) revokeOtherSessions(r *http.Request) {
	keepKey := ""
	if val := readSessionCookie(r); val != "" {
		keepKey = hashSessionToken(val)
	}
	s.sessMu.Lock()
	next := make(map[string]int64)
	if keepKey != "" {
		if exp, ok := s.sessions[keepKey]; ok {
			next[keepKey] = exp
		}
	}
	s.sessions = next
	s.persistSessionsLocked()
	s.sessMu.Unlock()
}

func clientIPKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil || host == "" {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) checkLoginAllowed(r *http.Request) bool {
	ip := clientIPKey(r)
	now := time.Now().Unix()
	s.failMu.Lock()
	defer s.failMu.Unlock()
	a := s.fails[ip]
	if a == nil {
		return true
	}
	if now-a.windowStart > 600 {
		delete(s.fails, ip)
		return true
	}
	return a.fails < 8
}

func (s *Server) recordLoginFailure(r *http.Request) {
	ip := clientIPKey(r)
	now := time.Now().Unix()
	s.failMu.Lock()
	defer s.failMu.Unlock()
	a := s.fails[ip]
	if a == nil || now-a.windowStart > 600 {
		s.fails[ip] = &loginAttempt{fails: 1, windowStart: now}
		return
	}
	a.fails++
}

func (s *Server) clearLoginFailures(r *http.Request) {
	ip := clientIPKey(r)
	s.failMu.Lock()
	delete(s.fails, ip)
	s.failMu.Unlock()
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validSession(r) {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "请先登录管理控制台")
			return
		}
		next(w, r)
	}
}

func (s *Server) requireAdminOrAPIKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.validSession(r) {
			next(w, r)
			return
		}
		if _, ok := s.authAPIKey(r); ok {
			next(w, r)
			return
		}
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "需要管理员登录或有效 API Key")
	}
}

func (s *Server) EnableRequestLogPersistence(path string) {
	p := strings.TrimSpace(path)
	if p == "" {
		return
	}
	s.logMu.Lock()
	defer s.logMu.Unlock()
	s.logPath = p
	raw, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var loaded []RequestLog
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return
	}
	if len(loaded) > maxRequestLogs {
		loaded = loaded[:maxRequestLogs]
	}
	s.logs = loaded
}

func (s *Server) persistRequestsLocked() {
	if s.logPath == "" {
		return
	}
	data, err := json.Marshal(s.logs)
	if err != nil {
		return
	}
	_ = config.AtomicWriteFile(s.logPath, data, 0600)
}

func (s *Server) recordRequest(entry RequestLog) {
	if entry.ID == "" {
		entry.ID = protocol.NewHexID(4)
	}
	if entry.Time == 0 {
		entry.Time = time.Now().Unix()
	}
	s.logMu.Lock()
	if len(s.logs) < maxRequestLogs {
		s.logs = append(s.logs, RequestLog{})
	}
	copy(s.logs[1:], s.logs[:len(s.logs)-1])
	s.logs[0] = entry
	s.persistRequestsLocked()
	s.logMu.Unlock()
}

func (s *Server) snapshotRequests() []RequestLog {
	s.logMu.RLock()
	defer s.logMu.RUnlock()
	out := make([]RequestLog, len(s.logs))
	copy(out, s.logs)
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{
			"message": msg,
			"type":    code,
			"code":    code,
		},
	})
}
