package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"vcv/internal/config"
	"vcv/internal/docs"
	vcverrors "vcv/internal/errors"
	"vcv/internal/logger"
	"vcv/internal/middleware"
	"vcv/internal/notify"
	"vcv/internal/vault"
)

type adminDocsResponse struct {
	HTML string `json:"html"`
}

type adminLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type adminSessionResponse struct {
	Authenticated bool `json:"authenticated"`
}

type adminVaultStatus struct {
	ID        string `json:"id"`
	Enabled   bool   `json:"enabled"`
	Connected bool   `json:"connected"`
}

type adminSettingsResponse struct {
	Settings        config.SettingsFile `json:"settings"`
	VaultStatuses   []adminVaultStatus  `json:"vault_statuses"`
	RestartRequired bool                `json:"restart_required"`
}

type adminVaultAddedResponse struct {
	Key   string               `json:"key"`
	Vault config.VaultInstance `json:"vault"`
}

const (
	contentTypeHeader = "Content-Type"
	contentTypeJSON   = "application/json"
	// errLoadSettings is the sanitized message returned when the settings
	// file cannot be read or parsed.
	errLoadSettings = "failed to load settings"
	// errTooManyAttempts is returned when the login rate limit is reached.
	errTooManyAttempts = "Too many attempts"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set(contentTypeHeader, contentTypeJSON)
	w.WriteHeader(status)
	if body == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *adminSessionStore) loginFromJSON(w http.ResponseWriter, r *http.Request, body adminLoginRequest) (bool, string) {
	if !s.allowLoginAttempt(r) {
		return false, errTooManyAttempts
	}
	username := strings.TrimSpace(body.Username)
	if !s.verify(username, body.Password) {
		return false, "Invalid credentials"
	}
	s.clearLoginFailures(r)
	token, err := s.createToken()
	if err != nil {
		return false, "Invalid credentials"
	}
	expiresAt := time.Now().Add(s.sessionTTL)
	s.mu.Lock()
	if oldCookie, cookieErr := r.Cookie(adminCookieName); cookieErr == nil && oldCookie.Value != "" {
		delete(s.sessions, oldCookie.Value)
	}
	s.pruneSessions(time.Now())
	s.sessions[token] = expiresAt
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   s.secureCookies,
		Expires:  expiresAt,
	})
	return true, ""
}

// registerAdminAPIRoutes mounts JSON admin API endpoints for the Svelte admin panel.
// Shares the session and settings stores with the rest of the admin routes.
func registerAdminAPIRoutes(
	router chi.Router,
	sessions *adminSessionStore,
	store *adminSettingsStore,
	vaultStatusClients map[string]vault.Client,
	refreshRegistry func(),
	auditor adminAuditor,
) {
	router.Get("/api/admin/session", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, adminSessionResponse{Authenticated: sessions.isAuthed(r)})
	})

	router.Post("/api/admin/login", func(w http.ResponseWriter, r *http.Request) {
		var body adminLoginRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			auditor.log(r, "admin.login", false, map[string]string{"reason": "invalid request body"})
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		ok, message := sessions.loginFromJSON(w, r, body)
		if !ok {
			auditor.log(r, "admin.login", false, map[string]string{"username": strings.TrimSpace(body.Username), "reason": message})
			status := http.StatusUnauthorized
			if message == errTooManyAttempts {
				status = http.StatusTooManyRequests
			}
			writeJSONError(w, status, message)
			return
		}
		auditor.log(r, "admin.login", true, map[string]string{"username": strings.TrimSpace(body.Username)})
		writeJSON(w, http.StatusOK, adminSessionResponse{Authenticated: true})
	})

	router.Post("/api/admin/logout", func(w http.ResponseWriter, r *http.Request) {
		session := "none"
		if sessions.isAuthed(r) {
			session = "active"
		}
		sessions.logout(w, r)
		auditor.log(r, "admin.logout", true, map[string]string{"session": session})
		w.WriteHeader(http.StatusNoContent)
	})

	router.Group(func(r chi.Router) {
		r.Use(sessions.requireAuth)

		r.Get("/api/admin/docs", func(w http.ResponseWriter, req *http.Request) {
			writeJSON(w, http.StatusOK, adminDocsResponse{HTML: docs.AdminHTML()})
		})

		r.Get("/api/admin/settings", func(w http.ResponseWriter, req *http.Request) {
			settings, err := store.load()
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, errLoadSettings)
				return
			}
			statuses := computeVaultStatuses(req.Context(), settings.Vaults, vaultStatusClients)
			writeJSON(w, http.StatusOK, adminSettingsResponse{Settings: maskSecrets(settings), VaultStatuses: statuses})
		})

		r.Put("/api/admin/settings", adminSettingsPut(store, vaultStatusClients, refreshRegistry, auditor))

		r.Post("/api/admin/webhook/test", adminWebhookTest(store, auditor))

		r.Post("/api/admin/vault", func(w http.ResponseWriter, req *http.Request) {
			key, err := newVaultKey()
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "failed to allocate vault key")
				return
			}
			enabled := true
			vault := config.VaultInstance{
				ID:          "",
				Address:     "",
				Token:       "",
				PKIMount:    "pki",
				PKIMounts:   []string{"pki"},
				DisplayName: "",
				Enabled:     &enabled,
			}
			writeJSON(w, http.StatusOK, adminVaultAddedResponse{Key: key, Vault: vault})
		})

		r.Delete("/api/admin/vault/{id}", adminVaultDelete(store, refreshRegistry, auditor))
	})
}

// adminSettingsPut returns the handler for PUT /api/admin/settings: it merges
// the incoming settings over the stored ones (preserving secrets) and saves.
func adminSettingsPut(store *adminSettingsStore, vaultStatusClients map[string]vault.Client, refreshRegistry func(), auditor adminAuditor) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		var incoming config.SettingsFile
		if err := json.NewDecoder(req.Body).Decode(&incoming); err != nil {
			auditor.log(req, "admin.settings_put", false, map[string]string{"reason": "invalid settings payload"})
			writeJSONError(w, http.StatusBadRequest, "invalid settings payload")
			return
		}
		var before config.SettingsFile
		updated, err := store.update(func(current *config.SettingsFile) error {
			before = *current
			merged, mergeErr := mergeAdminSettings(*current, incoming)
			if mergeErr != nil {
				return mergeErr
			}
			*current = merged
			return nil
		})
		if err != nil {
			reason := err.Error()
			auditor.log(req, "admin.settings_put", false, map[string]string{"reason": reason})
			status := validationErrorStatus(err)
			if status == http.StatusInternalServerError {
				logger.HTTPError(req.Method, req.URL.Path, status, err).
					Str("request_id", middleware.GetRequestID(req.Context())).
					Msg("failed to save settings")
				writeJSONError(w, status, "failed to save settings")
				return
			}
			writeJSONError(w, status, reason)
			return
		}
		refreshRegistry()
		auditor.log(req, "admin.settings_put", true, nil)
		statuses := computeVaultStatuses(req.Context(), updated.Vaults, vaultStatusClients)
		writeJSON(w, http.StatusOK, adminSettingsResponse{
			Settings:        maskSecrets(updated),
			VaultStatuses:   statuses,
			RestartRequired: restartRequired(before, updated),
		})
	}
}

// adminWebhookTestRequest names the webhook to test. A blank URL means a
// stored one: the routed target at OriginalIndex, or the main webhook.
type adminWebhookTestRequest struct {
	URL           string `json:"url"`
	Format        string `json:"format"`
	OriginalIndex *int   `json:"original_index"`
}

// adminWebhookTestResponse reports the outcome. Status is the answer of the
// service, 0 when it could not be reached.
type adminWebhookTestResponse struct {
	Delivered bool `json:"delivered"`
	Status    int  `json:"status,omitempty"`
}

// adminWebhookTest returns the handler for POST /api/admin/webhook/test. It
// sends one test message, so a URL can be checked before it is saved. The URL
// never appears in the response or the audit log.
func adminWebhookTest(store *adminSettingsStore, auditor adminAuditor) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		var body adminWebhookTestRequest
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		webhookURL := strings.TrimSpace(body.URL)
		if isBlankOrMaskedSecret(webhookURL) {
			settings, err := store.load()
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, errLoadSettings)
				return
			}
			webhookURL = storedWebhookURL(settings.Notifications, body.OriginalIndex)
		}
		target := config.WebhookTarget{URL: webhookURL, Format: config.NormalizeWebhookFormat(body.Format)}
		if err := validateWebhookTarget(target); err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		sendErr := notify.SendTest(req.Context(), target.URL, target.Format)
		if sendErr == nil {
			auditor.log(req, "admin.webhook_test", true, nil)
			writeJSON(w, http.StatusOK, adminWebhookTestResponse{Delivered: true})
			return
		}
		auditor.log(req, "admin.webhook_test", false, map[string]string{"reason": sendErr.Error()})
		response := adminWebhookTestResponse{}
		var statusErr *notify.StatusError
		if errors.As(sendErr, &statusErr) {
			response.Status = statusErr.Status
		}
		writeJSON(w, http.StatusOK, response)
	}
}

func storedWebhookURL(notifications config.NotificationSettings, index *int) string {
	if index == nil {
		return strings.TrimSpace(notifications.WebhookURL)
	}
	if *index < 0 || *index >= len(notifications.Webhooks) {
		return ""
	}
	return strings.TrimSpace(notifications.Webhooks[*index].URL)
}

// restartRequired reports whether a saved change only takes effect after a
// restart. Vault clients, their TLS/PKI setup, the expiration thresholds,
// metrics options, CORS and vault display names are captured at
// startup. Enabled toggles are applied live by the registry, so they never
// require a restart.
func restartRequired(before, after config.SettingsFile) bool {
	if before.Certificates.ExpirationThresholds != after.Certificates.ExpirationThresholds {
		return true
	}
	if !slices.Equal(before.Metrics.PinnedCertificates, after.Metrics.PinnedCertificates) ||
		boolOr(before.Metrics.PerCertificate, false) != boolOr(after.Metrics.PerCertificate, false) ||
		boolOr(before.Metrics.EnhancedMetrics, true) != boolOr(after.Metrics.EnhancedMetrics, true) {
		return true
	}
	if !slices.Equal(before.CORS.AllowedOrigins, after.CORS.AllowedOrigins) ||
		before.CORS.AllowCredentials != after.CORS.AllowCredentials {
		return true
	}
	beforeVaults := vaultsByID(before.Vaults)
	afterVaults := vaultsByID(after.Vaults)
	if len(beforeVaults) != len(afterVaults) {
		return true
	}
	for id, prior := range beforeVaults {
		current, ok := afterVaults[id]
		if !ok || vaultClientConfigChanged(prior, current) || prior.DisplayName != current.DisplayName {
			return true
		}
	}
	return false
}

// boolOr dereferences an optional setting, using the config.Load default when unset.
func boolOr(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

// vaultsByID indexes vaults by their trimmed ID, matching vault removal.
func vaultsByID(vaults []config.VaultInstance) map[string]config.VaultInstance {
	byID := make(map[string]config.VaultInstance, len(vaults))
	for _, v := range vaults {
		byID[strings.TrimSpace(v.ID)] = v
	}
	return byID
}

// vaultClientConfigChanged reports whether a vault's client-building fields
// differ. Tokens compare raw stored values, not the masked API form.
func vaultClientConfigChanged(a, b config.VaultInstance) bool {
	return a.Address != b.Address ||
		a.Token != b.Token ||
		!slices.Equal(config.VaultPKIMounts(a), config.VaultPKIMounts(b)) ||
		a.TLSInsecure != b.TLSInsecure ||
		a.TLSCACertBase64 != b.TLSCACertBase64 ||
		a.TLSCACert != b.TLSCACert ||
		a.TLSCAPath != b.TLSCAPath ||
		a.TLSServerName != b.TLSServerName
}

// validationErrorStatus maps settings validation errors to 400 and everything
// else to 500.
func validationErrorStatus(saveErr error) int {
	if errors.Is(saveErr, vcverrors.ErrInvalidAddress) ||
		errors.Is(saveErr, vcverrors.ErrInvalidToken) ||
		errors.Is(saveErr, vcverrors.ErrInvalidThreshold) ||
		errors.Is(saveErr, vcverrors.ErrInvalidWebhookURL) ||
		errors.Is(saveErr, vcverrors.ErrInvalidWebhookTarget) ||
		errors.Is(saveErr, vcverrors.ErrVaultIDEmpty) ||
		errors.Is(saveErr, vcverrors.ErrDuplicateVaultID) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

// adminVaultDelete returns the handler for DELETE /api/admin/vault/{id}.
func adminVaultDelete(store *adminSettingsStore, refreshRegistry func(), auditor adminAuditor) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		vaultID := strings.TrimSpace(chi.URLParam(req, "id"))
		if vaultID == "" {
			writeJSONError(w, http.StatusBadRequest, "vault id required")
			return
		}
		_, err := store.update(func(settings *config.SettingsFile) error {
			updatedVaults := make([]config.VaultInstance, 0, len(settings.Vaults))
			removed := false
			for _, vault := range settings.Vaults {
				if strings.TrimSpace(vault.ID) == vaultID {
					removed = true
					continue
				}
				updatedVaults = append(updatedVaults, vault)
			}
			if !removed {
				return errVaultNotFound
			}
			settings.Vaults = updatedVaults
			return nil
		})
		if errors.Is(err, errVaultNotFound) {
			writeJSONError(w, http.StatusNotFound, "vault not found")
			return
		}
		if err != nil {
			requestID := middleware.GetRequestID(req.Context())
			logger.HTTPError(req.Method, req.URL.Path, http.StatusInternalServerError, err).
				Str("request_id", requestID).
				Msg("failed to save settings after vault removal")
			auditor.log(req, "admin.vault_delete", false, map[string]string{"vault_id": vaultID, "reason": "failed to save settings"})
			writeJSONError(w, http.StatusInternalServerError, "failed to save settings")
			return
		}
		refreshRegistry()
		auditor.log(req, "admin.vault_delete", true, map[string]string{"vault_id": vaultID})
		w.WriteHeader(http.StatusNoContent)
	}
}

// errVaultNotFound is returned from a settings update when the vault to remove is absent.
var errVaultNotFound = errors.New("vault not found")

// mergeAdminSettings overlays incoming onto current. Absent-vs-empty rules:
// a nil slice, a nil *bool, or zero thresholds in incoming mean "absent" and
// keep current; an explicit empty slice clears the list. Every new settings
// field must decide these semantics here.
func mergeAdminSettings(current, incoming config.SettingsFile) (config.SettingsFile, error) {
	merged := current
	if incoming.Certificates.ExpirationThresholds.Critical != 0 || incoming.Certificates.ExpirationThresholds.Warning != 0 {
		merged.Certificates.ExpirationThresholds = incoming.Certificates.ExpirationThresholds
	}
	if incoming.Metrics.PerCertificate != nil {
		merged.Metrics.PerCertificate = incoming.Metrics.PerCertificate
	}
	if incoming.Metrics.EnhancedMetrics != nil {
		merged.Metrics.EnhancedMetrics = incoming.Metrics.EnhancedMetrics
	}
	if incoming.Metrics.PinnedCertificates != nil {
		merged.Metrics.PinnedCertificates = incoming.Metrics.PinnedCertificates
	}
	if incoming.CORS.AllowedOrigins != nil {
		merged.CORS.AllowedOrigins = incoming.CORS.AllowedOrigins
	}
	merged.Notifications.WebhookURL = mergeSecret(incoming.Notifications.WebhookURL, current.Notifications.WebhookURL)
	if set := incoming.Notifications.WebhookURLSet; set != nil && !*set && isBlankOrMaskedSecret(incoming.Notifications.WebhookURL) {
		merged.Notifications.WebhookURL = ""
	}
	merged.Notifications.WebhookURLSet = nil
	if incoming.Notifications.WebhookFormat != nil {
		merged.Notifications.WebhookFormat = incoming.Notifications.WebhookFormat
	}
	merged.Notifications.Webhooks = mergeWebhookTargets(current.Notifications.Webhooks, incoming.Notifications.Webhooks)
	if incoming.Vaults != nil {
		vaults, err := mergeVaultTokens(incoming.Vaults, current.Vaults)
		if err != nil {
			return merged, err
		}
		merged.Vaults = vaults
	}
	return merged, nil
}

// mergeSecret returns incoming unless it's blank or a UI mask sentinel, in
// which case the previously stored value is preserved. Used for any
// settings field whose GET response must never round-trip a masked value
// back into storage (webhook URL may carry an auth token in its path, same
// concern as vault tokens).
func mergeSecret(incoming, existing string) string {
	if isBlankOrMaskedSecret(incoming) {
		return existing
	}
	return incoming
}

// mergeWebhookTargets merges the routed webhook list: URLs are secret-like
// (they may embed auth tokens), so a blank or masked incoming URL restores
// the stored URL at the target's OriginalIndex (stamped by maskSecrets), so
// deleting or reordering rows keeps each URL with its own row. Levels and
// format are taken as-is. A blank URL without a valid OriginalIndex stays blank and is
// rejected by validation. A nil incoming list means the field was absent and
// preserves the stored list; an explicitly empty list clears it.
func mergeWebhookTargets(current, incoming []config.WebhookTarget) []config.WebhookTarget {
	if incoming == nil {
		return current
	}
	merged := make([]config.WebhookTarget, 0, len(incoming))
	for _, target := range incoming {
		url := strings.TrimSpace(target.URL)
		if isBlankOrMaskedSecret(url) {
			url = ""
			if idx := target.OriginalIndex; idx != nil && *idx >= 0 && *idx < len(current) {
				url = current[*idx].URL
			}
		}
		merged = append(merged, config.WebhookTarget{URL: url, Levels: target.Levels, Format: target.Format})
	}
	return merged
}

// maskSecrets returns a copy of settings with every vault's Token, the
// webhook URL, and the admin password hash blanked, so secrets never reach the
// browser. Stored values are preserved on save by mergeVaultTokens/mergeSecret
// when the incoming field is empty, so the round-trip still works with masked
// responses.
func maskSecrets(s config.SettingsFile) config.SettingsFile {
	out := s
	out.Admin.Password = ""
	out.Vaults = make([]config.VaultInstance, len(s.Vaults))
	for i, v := range s.Vaults {
		v.Token = ""
		out.Vaults[i] = v
	}
	out.Notifications.WebhookURL = ""
	out.Notifications.WebhookURLSet = nil
	if strings.TrimSpace(s.Notifications.WebhookURL) != "" {
		stored := true
		out.Notifications.WebhookURLSet = &stored
	}
	masked := make([]config.WebhookTarget, len(s.Notifications.Webhooks))
	for i, target := range s.Notifications.Webhooks {
		target.URL = ""
		target.OriginalIndex = &i
		masked[i] = target
	}
	out.Notifications.Webhooks = masked
	return out
}

// isBlankOrMaskedSecret reports whether value is empty or a common UI mask
// sentinel that must not overwrite a stored secret (vault token, webhook
// URL) on admin PUT.
func isBlankOrMaskedSecret(token string) bool {
	t := strings.TrimSpace(token)
	if t == "" {
		return true
	}
	switch t {
	case "***", "********", "••••••••", "__MASKED__", "[masked]":
		return true
	}
	if strings.Trim(t, "*") == "" && len(t) >= 3 {
		return true
	}
	return false
}

// restoreVaultToken preserves the stored token when the incoming one is
// blank or masked (vaults are keyed by OriginalID, falling back to ID). A
// stored token is only reused while the connection (address and TLS settings)
// is unchanged: otherwise the masked value would be sent to a new host or a
// man-in-the-middle.
func restoreVaultToken(v *config.VaultInstance, stored map[string]config.VaultInstance) error {
	if !isBlankOrMaskedSecret(v.Token) {
		return nil
	}
	lookupKey := v.OriginalID
	if lookupKey == "" {
		lookupKey = v.ID
	}
	prior, ok := stored[lookupKey]
	if !ok {
		// Nothing to restore: a mask would be persisted as the real token.
		return fmt.Errorf("vault %q: %w: a new vault needs a token", v.ID, vcverrors.ErrInvalidToken)
	}
	if prior.Token != "" && vaultConnectionChanged(*v, prior) {
		return fmt.Errorf("vault %q: %w: enter the token again when the address or TLS settings change", v.ID, vcverrors.ErrInvalidToken)
	}
	v.Token = prior.Token
	return nil
}

// vaultConnectionChanged reports whether the address or any TLS setting that
// decides where and how the token is sent differs between incoming and stored.
func vaultConnectionChanged(incoming, stored config.VaultInstance) bool {
	return normalizeAddr(incoming.Address) != normalizeAddr(stored.Address) ||
		incoming.TLSInsecure != stored.TLSInsecure ||
		strings.TrimSpace(incoming.TLSServerName) != strings.TrimSpace(stored.TLSServerName) ||
		strings.TrimSpace(incoming.TLSCACert) != strings.TrimSpace(stored.TLSCACert) ||
		strings.TrimSpace(incoming.TLSCACertBase64) != strings.TrimSpace(stored.TLSCACertBase64) ||
		strings.TrimSpace(incoming.TLSCAPath) != strings.TrimSpace(stored.TLSCAPath)
}

// normalizeAddr makes vault addresses comparable regardless of case,
// surrounding whitespace and a trailing slash.
func normalizeAddr(addr string) string {
	return strings.TrimRight(strings.ToLower(strings.TrimSpace(addr)), "/")
}

// normalizePKIMounts keeps the PKIMount and PKIMounts fields consistent.
func normalizePKIMounts(v *config.VaultInstance) {
	if len(v.PKIMounts) == 0 && strings.TrimSpace(v.PKIMount) != "" {
		v.PKIMounts = []string{strings.TrimSpace(v.PKIMount)}
	}
	if strings.TrimSpace(v.PKIMount) == "" && len(v.PKIMounts) > 0 {
		v.PKIMount = v.PKIMounts[0]
	}
}

func mergeVaultTokens(incoming, existing []config.VaultInstance) ([]config.VaultInstance, error) {
	stored := make(map[string]config.VaultInstance, len(existing))
	for _, v := range existing {
		stored[v.ID] = v
	}
	merged := make([]config.VaultInstance, 0, len(incoming))
	for _, v := range incoming {
		if err := restoreVaultToken(&v, stored); err != nil {
			return nil, err
		}
		v.OriginalID = ""
		normalizePKIMounts(&v)
		merged = append(merged, v)
	}
	return merged, nil
}

func computeVaultStatuses(ctx context.Context, vaults []config.VaultInstance, clients map[string]vault.Client) []adminVaultStatus {
	ordered := make([]string, 0, len(vaults))
	enabledByID := make(map[string]bool, len(vaults))
	for _, v := range vaults {
		ordered = append(ordered, v.ID)
		enabledByID[v.ID] = config.IsVaultEnabled(v)
	}
	checkClients := clients
	if checkClients == nil {
		checkClients = map[string]vault.Client{}
	}
	// Only check enabled vaults; pass nil for disabled so CheckInstances skips work.
	filtered := make(map[string]vault.Client, len(checkClients))
	for id, client := range checkClients {
		if enabledByID[id] {
			filtered[id] = client
		}
	}
	checked := vault.CheckInstances(ctx, ordered, filtered, 5*time.Second)
	statuses := make([]adminVaultStatus, len(vaults))
	for i, v := range vaults {
		connected := false
		if i < len(checked) {
			connected = checked[i].Connected
		}
		statuses[i] = adminVaultStatus{ID: v.ID, Enabled: enabledByID[v.ID], Connected: connected}
	}
	return statuses
}
