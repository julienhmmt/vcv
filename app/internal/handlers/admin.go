package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"

	"vcv/internal/config"
	vcverrors "vcv/internal/errors"
	"vcv/internal/httputil"
	"vcv/internal/logger"
	"vcv/internal/middleware"
	"vcv/internal/vault"
)

const adminCookieName string = "vcv_admin_session"
const adminUsername string = "admin"
const adminMaxSessions int = 1024

type adminSessionStore struct {
	mu            sync.Mutex
	password      string
	sessions      map[string]time.Time
	sessionTTL    time.Duration
	secureCookies bool
	trustProxy    bool
	limiter       *adminLoginLimiter
}

func newAdminSessionStore(password string, secureCookies bool, trustProxy bool) *adminSessionStore {
	ttl := 12 * time.Hour
	if secureCookies {
		ttl = 4 * time.Hour
	}
	return &adminSessionStore{
		password:      password,
		sessions:      make(map[string]time.Time),
		sessionTTL:    ttl,
		secureCookies: secureCookies,
		trustProxy:    trustProxy,
		limiter:       newAdminLoginLimiter(5, 3*time.Minute),
	}
}

type adminLoginLimiter struct {
	mu          sync.Mutex
	maxAttempts int
	window      time.Duration
	entries     map[string]adminLoginLimiterEntry
}

type adminLoginLimiterEntry struct {
	count   int
	resetAt time.Time
}

func newAdminLoginLimiter(maxAttempts int, window time.Duration) *adminLoginLimiter {
	return &adminLoginLimiter{maxAttempts: maxAttempts, window: window, entries: make(map[string]adminLoginLimiterEntry)}
}

// adminLoginLimiterMaxEntries caps the limiter map so spoofed or rotating keys cannot grow it forever.
const adminLoginLimiterMaxEntries = 10000

func (l *adminLoginLimiter) allow(now time.Time, key string) bool {
	if key == "" {
		key = "unknown"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, known := l.entries[key]; !known {
		l.makeRoom(now)
	}
	entry := l.entries[key]
	if entry.resetAt.IsZero() || now.After(entry.resetAt) {
		entry = adminLoginLimiterEntry{count: 0, resetAt: now.Add(l.window)}
	}
	entry.count++
	l.entries[key] = entry
	return entry.count <= l.maxAttempts
}

// blocked reports whether key has already used up its failed attempts in the current window.
// It does not count the attempt; only recordFailure does.
func (l *adminLoginLimiter) blocked(now time.Time, key string) bool {
	key = limiterKey(key)
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, known := l.entries[key]
	if !known || now.After(entry.resetAt) {
		return false
	}
	return entry.count >= l.maxAttempts
}

// recordFailure counts one failed login for key.
func (l *adminLoginLimiter) recordFailure(now time.Time, key string) {
	key = limiterKey(key)
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, known := l.entries[key]; !known {
		l.makeRoom(now)
	}
	entry := l.entries[key]
	if entry.resetAt.IsZero() || now.After(entry.resetAt) {
		entry = adminLoginLimiterEntry{count: 0, resetAt: now.Add(l.window)}
	}
	entry.count++
	l.entries[key] = entry
}

// reset clears key's failures after a successful login.
func (l *adminLoginLimiter) reset(key string) {
	key = limiterKey(key)
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func limiterKey(key string) string {
	if key == "" {
		return "unknown"
	}
	return key
}

// makeRoom drops expired entries and, if still at the cap, evicts the least-recent one.
// Caller must hold l.mu.
// shortcut: linear scan for the oldest entry on each insert while full, fine at the 10k cap; upgrade to an LRU list if the cap grows.
func (l *adminLoginLimiter) makeRoom(now time.Time) {
	for key, entry := range l.entries {
		if now.After(entry.resetAt) {
			delete(l.entries, key)
		}
	}
	if len(l.entries) < adminLoginLimiterMaxEntries {
		return
	}
	var oldestKey string
	var oldest time.Time
	for key, entry := range l.entries {
		if oldestKey == "" || entry.resetAt.Before(oldest) {
			oldestKey, oldest = key, entry.resetAt
		}
	}
	delete(l.entries, oldestKey)
}

func (s *adminSessionStore) allowLoginAttempt(r *http.Request) bool {
	if s.limiter == nil {
		return true
	}
	return s.limiter.allow(time.Now(), httputil.ClientIP(r, s.trustProxy))
}

func (s *adminSessionStore) loginBlocked(r *http.Request) bool {
	if s.limiter == nil {
		return false
	}
	return s.limiter.blocked(time.Now(), httputil.ClientIP(r, s.trustProxy))
}

func (s *adminSessionStore) recordLoginFailure(r *http.Request) {
	if s.limiter != nil {
		s.limiter.recordFailure(time.Now(), httputil.ClientIP(r, s.trustProxy))
	}
}

func (s *adminSessionStore) clearLoginFailures(r *http.Request) {
	if s.limiter != nil {
		s.limiter.reset(httputil.ClientIP(r, s.trustProxy))
	}
}

func (s *adminSessionStore) pruneSessions(now time.Time) {
	for token, expiresAt := range s.sessions {
		if now.After(expiresAt) {
			delete(s.sessions, token)
		}
	}
	if len(s.sessions) <= adminMaxSessions {
		return
	}
	for len(s.sessions) > adminMaxSessions {
		var oldestToken string
		oldestExpiry := now.Add(365 * 24 * time.Hour)
		for token, expiresAt := range s.sessions {
			if expiresAt.Before(oldestExpiry) {
				oldestToken = token
				oldestExpiry = expiresAt
			}
		}
		if oldestToken == "" {
			break
		}
		delete(s.sessions, oldestToken)
	}
}

func (s *adminSessionStore) createToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (s *adminSessionStore) verify(username string, password string) bool {
	if username != adminUsername {
		return false
	}
	stored := strings.TrimSpace(s.password)
	if stored == "" {
		return false
	}
	if strings.HasPrefix(stored, "$2a$") || strings.HasPrefix(stored, "$2b$") || strings.HasPrefix(stored, "$2y$") {
		return bcrypt.CompareHashAndPassword([]byte(stored), []byte(password)) == nil
	}
	return false
}

func (s *adminSessionStore) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   s.secureCookies,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})
}

func (s *adminSessionStore) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(adminCookieName); err == nil {
		token := strings.TrimSpace(cookie.Value)
		if token != "" {
			s.mu.Lock()
			delete(s.sessions, token)
			s.mu.Unlock()
		}
	}
	s.clearCookie(w)
}

func (s *adminSessionStore) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(adminCookieName)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}
		token := strings.TrimSpace(cookie.Value)
		if token == "" {
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}
		s.mu.Lock()
		s.pruneSessions(time.Now())
		expiresAt, ok := s.sessions[token]
		if !ok || time.Now().After(expiresAt) {
			delete(s.sessions, token)
			s.mu.Unlock()
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}
		s.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

func (s *adminSessionStore) isAuthed(r *http.Request) bool {
	cookie, err := r.Cookie(adminCookieName)
	if err != nil {
		return false
	}
	token := strings.TrimSpace(cookie.Value)
	if token == "" {
		return false
	}
	s.mu.Lock()
	expiresAt, ok := s.sessions[token]
	if !ok || time.Now().After(expiresAt) {
		delete(s.sessions, token)
		s.mu.Unlock()
		return false
	}
	s.mu.Unlock()
	return true
}

type adminSettingsStore struct {
	mu          sync.Mutex
	path        string
	defaultEnv  config.Environment
	defaultPort int
}

func newAdminSettingsStore(path string, env config.Environment) *adminSettingsStore {
	return &adminSettingsStore{path: path, defaultEnv: env, defaultPort: 52000}
}

func (s *adminSettingsStore) load() (config.SettingsFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

// update runs fn against the stored settings under a single lock, so
// concurrent read-modify-write callers cannot drop each other's changes.
// On success it returns the settings as saved; if fn or validation fails,
// nothing is written.
func (s *adminSettingsStore) update(fn func(*config.SettingsFile) error) (config.SettingsFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	settings, err := s.loadLocked()
	if err != nil {
		return config.SettingsFile{}, err
	}
	if fnErr := fn(&settings); fnErr != nil {
		return config.SettingsFile{}, fnErr
	}
	if validateErr := validateSettings(settings); validateErr != nil {
		return config.SettingsFile{}, validateErr
	}
	if saveErr := s.saveLocked(settings); saveErr != nil {
		return config.SettingsFile{}, saveErr
	}
	return settings, nil
}

func (s *adminSettingsStore) loadLocked() (config.SettingsFile, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return config.SettingsFile{App: config.AppSettings{Env: string(s.defaultEnv), Port: s.defaultPort}}, nil
		}
		return config.SettingsFile{}, err
	}
	var settings config.SettingsFile
	if jsonErr := json.Unmarshal(data, &settings); jsonErr != nil {
		return config.SettingsFile{}, jsonErr
	}
	if strings.TrimSpace(settings.App.Env) == "" {
		settings.App.Env = string(s.defaultEnv)
	}
	if settings.App.Port == 0 {
		settings.App.Port = s.defaultPort
	}
	return settings, nil
}

func (s *adminSettingsStore) save(settings config.SettingsFile) error {
	if err := validateSettings(settings); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked(settings)
}

func (s *adminSettingsStore) saveLocked(settings config.SettingsFile) error {
	payload, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
		return mkErr
	}
	tmp, err := os.CreateTemp(dir, "settings-*.json")
	if err != nil {
		return fallbackWriteSettings(s.path, payload, err)
	}
	tmpPath := tmp.Name()
	// fsync before rename: without it a crash can leave an empty settings file.
	if writeErr := writeSyncClose(tmp, payload); writeErr != nil {
		_ = os.Remove(tmpPath)
		return fallbackWriteSettings(s.path, payload, writeErr)
	}
	if renameErr := os.Rename(tmpPath, s.path); renameErr != nil {
		_ = os.Remove(tmpPath)
		return fallbackWriteSettings(s.path, payload, renameErr)
	}
	return nil
}

// writeSyncClose writes payload to f, flushes it to disk and closes f.
func writeSyncClose(f *os.File, payload []byte) error {
	if _, err := f.Write(payload); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func fallbackWriteSettings(path string, payload []byte, originalErr error) error {
	if !shouldFallbackToDirectWrite(originalErr) {
		return originalErr
	}
	if writeErr := os.WriteFile(path, payload, 0o600); writeErr != nil {
		return originalErr
	}
	// WriteFile keeps the mode of an existing file, so enforce 0600 explicitly:
	// the settings file holds vault tokens.
	if chmodErr := os.Chmod(path, 0o600); chmodErr != nil {
		return chmodErr
	}
	logger.Get().Warn().Msg("settings written in place (non-atomic)")
	return nil
}

func shouldFallbackToDirectWrite(err error) bool {
	if err == nil {
		return false
	}
	if os.IsPermission(err) {
		return true
	}
	if errors.Is(err, syscall.EROFS) || errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
		return true
	}
	return false
}

// validateVaultInstance validates one vault entry and normalizes its PKI
// mount fields. seen tracks duplicate IDs across the whole settings file.
func validateVaultInstance(vault config.VaultInstance, seen map[string]struct{}) (config.VaultInstance, error) {
	id := strings.TrimSpace(vault.ID)
	address := strings.TrimSpace(vault.Address)
	token := strings.TrimSpace(vault.Token)
	if id == "" {
		return vault, vcverrors.ErrVaultIDEmpty
	}
	if _, ok := seen[id]; ok {
		return vault, vcverrors.ErrDuplicateVaultID
	}
	seen[id] = struct{}{}
	if address == "" {
		return vault, errors.New("vault address is empty")
	}
	if _, err := url.ParseRequestURI(address); err != nil {
		return vault, vcverrors.ErrInvalidAddress
	}
	if token == "" {
		return vault, vcverrors.ErrInvalidToken
	}
	if len(vault.PKIMounts) == 0 {
		if strings.TrimSpace(vault.PKIMount) == "" {
			vault.PKIMount = "pki"
		}
		vault.PKIMounts = []string{vault.PKIMount}
	}
	return vault, nil
}

// validateWebhookTarget rejects malformed routed targets: bad URLs and
// unknown severity levels. Empty URLs are dropped at load and never reach
// validation; masked placeholders are rejected so they cannot be stored.
func validateWebhookTarget(target config.WebhookTarget) error {
	raw := strings.TrimSpace(target.URL)
	if raw == "" || isBlankOrMaskedSecret(raw) {
		return vcverrors.ErrInvalidWebhookTarget
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return vcverrors.ErrInvalidWebhookTarget
	}
	for _, level := range target.Levels {
		normalized := strings.ToLower(strings.TrimSpace(level))
		if normalized != "warning" && normalized != "critical" {
			return vcverrors.ErrInvalidWebhookTarget
		}
	}
	return nil
}

// validateThresholds accepts 0 (unset, falls back to defaults as config.Load does)
// and rejects negatives or a critical threshold that is not below the warning one.
func validateThresholds(t config.ExpirationThresholds) error {
	if t.Critical < 0 || t.Warning < 0 {
		return vcverrors.ErrInvalidThreshold
	}
	critical, warning := t.Critical, t.Warning
	if critical == 0 {
		critical = 7
	}
	if warning == 0 {
		warning = 30
	}
	if critical >= warning {
		return vcverrors.ErrInvalidThreshold
	}
	return nil
}

func validateSettings(settings config.SettingsFile) error {
	if err := validateThresholds(settings.Certificates.ExpirationThresholds); err != nil {
		return err
	}
	if webhookURL := strings.TrimSpace(settings.Notifications.WebhookURL); webhookURL != "" {
		parsed, err := url.Parse(webhookURL)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return vcverrors.ErrInvalidWebhookURL
		}
	}
	for _, target := range settings.Notifications.Webhooks {
		if err := validateWebhookTarget(target); err != nil {
			return err
		}
	}

	normalizedVaults := make([]config.VaultInstance, len(settings.Vaults))
	copy(normalizedVaults, settings.Vaults)
	seen := make(map[string]struct{})
	for i, vault := range normalizedVaults {
		normalized, err := validateVaultInstance(vault, seen)
		if err != nil {
			return err
		}
		normalizedVaults[i] = normalized
	}
	return nil
}

func newVaultKey() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// isBcryptHash reports whether s looks like a bcrypt hash ($2a$/$2b$/$2y$).
func isBcryptHash(s string) bool {
	return strings.HasPrefix(s, "$2a$") || strings.HasPrefix(s, "$2b$") || strings.HasPrefix(s, "$2y$")
}

// RegisterAdminRoutes wires the JSON admin API. HTMX routes have been removed
// in favor of the Svelte admin panel that talks to /api/admin/*.
// Admin remains optional: missing/invalid password skips registration with a clear log.
// proxy carries app.trust_proxy / app.trusted_auth_header (same trust as
// global RateLimit / CSRF).
// Returns true when admin routes were registered (bcrypt password present and valid).
func RegisterAdminRoutes(router chi.Router, settingsPath string, env config.Environment, vaultRegistry *vault.Registry, vaultStatusClients map[string]vault.Client, cacheClient vault.Client, proxy ProxyConfig) bool {
	settingsStore := newAdminSettingsStore(settingsPath, env)
	settings, err := settingsStore.load()
	if err != nil {
		logger.Get().Warn().Err(err).Msg("admin API disabled: settings load failed")
		return false
	}

	password := strings.TrimSpace(settings.Admin.Password)
	if password == "" {
		logger.Get().Info().Msg("admin API disabled: admin.password empty")
		return false
	}
	if !isBcryptHash(password) {
		logger.Get().Warn().Msg("admin API disabled: admin.password is not a bcrypt hash")
		return false
	}

	secureCookies := env == config.EnvProd
	sessions := newAdminSessionStore(password, secureCookies, proxy.TrustProxy)
	store := settingsStore
	refreshRegistry := func() {
		if vaultRegistry == nil {
			return
		}
		if s, loadErr := store.load(); loadErr == nil {
			vaultRegistry.Update(s.Vaults)
		}
	}

	registerAdminAPIRoutes(router, sessions, store, vaultStatusClients, refreshRegistry, adminAuditor{proxy: proxy})

	router.Group(func(r chi.Router) {
		r.Use(sessions.requireAuth)
		auditor := adminAuditor{proxy: proxy}
		r.Post("/api/cache/invalidate", func(w http.ResponseWriter, r *http.Request) {
			if cacheClient == nil {
				auditor.log(r, "admin.cache_invalidate", false, map[string]string{"reason": "no cache client"})
				http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
				return
			}
			cacheClient.InvalidateCache()
			w.WriteHeader(http.StatusNoContent)
			requestID := middleware.GetRequestID(r.Context())
			logger.HTTPEvent(r.Method, r.URL.Path, http.StatusNoContent, 0).
				Str("request_id", requestID).
				Msg("invalidated cache")
			auditor.log(r, "admin.cache_invalidate", true, nil)
		})
	})
	logger.Get().Info().Msg("admin API enabled")
	if proxy.TrustedAuthHeader != "" && !proxy.TrustProxy {
		logger.Get().Warn().Msg("admin trusted_auth_header is set but trust_proxy is false: proxy identity ignored (header would be spoofable)")
	}
	if multiReplicaLikely() {
		logger.Get().Warn().Msg("admin sessions are held in process memory; with more than one replica, use sticky sessions (or a single admin replica) or logins will flap")
	}
	return true
}

// multiReplicaLikely reports whether the process probably runs alongside
// other replicas that do not share memory. Admin sessions live in the
// process, so a second replica without sticky sessions drops logins.
func multiReplicaLikely() bool {
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		return true
	}
	if os.Getenv("NOMAD_ALLOC_ID") != "" {
		return true
	}
	if os.Getenv("FLY_APP_NAME") != "" {
		return true
	}
	if os.Getenv("K_SERVICE") != "" {
		return true
	}
	for _, key := range []string{"VCV_REPLICAS", "REPLICA_COUNT", "REPLICAS"} {
		if n := strings.TrimSpace(os.Getenv(key)); n != "" && n != "0" && n != "1" {
			return true
		}
	}
	return false
}
