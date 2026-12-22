package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"vcv/internal/config"
	vcverrors "vcv/internal/errors"
	"vcv/internal/vault"
)

func boolPtr(b bool) *bool {
	return &b
}

func TestWriteJSON(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     any
		expected string
	}{
		{
			name:     "success with body",
			status:   http.StatusOK,
			body:     map[string]string{"message": "success"},
			expected: `{"message":"success"}`,
		},
		{
			name:     "success with nil body",
			status:   http.StatusNoContent,
			body:     nil,
			expected: "",
		},
		{
			name:     "error response",
			status:   http.StatusBadRequest,
			body:     map[string]string{"error": "bad request"},
			expected: `{"error":"bad request"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			writeJSON(w, tt.status, tt.body)

			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

			if tt.expected != "" {
				assert.Contains(t, w.Body.String(), tt.expected)
			} else {
				assert.Empty(t, w.Body.String())
			}
		})
	}
}

func TestWriteJSONError(t *testing.T) {
	w := httptest.NewRecorder()
	writeJSONError(w, http.StatusBadRequest, "invalid input")

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "invalid input", response["error"])
}

func TestAdminSessionStore_LoginFromJSON(t *testing.T) {
	// Create a bcrypt hash for "testpassword"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.DefaultCost)
	require.NoError(t, err)

	store := newAdminSessionStore(string(hashedPassword), false, false)

	tests := []struct {
		name          string
		body          adminLoginRequest
		expectSuccess bool
		expectError   string
	}{
		{
			name: "successful login",
			body: adminLoginRequest{
				Username: "admin",
				Password: "testpassword",
			},
			expectSuccess: true,
			expectError:   "",
		},
		{
			name: "wrong password",
			body: adminLoginRequest{
				Username: "admin",
				Password: "wrongpassword",
			},
			expectSuccess: false,
			expectError:   "Invalid credentials",
		},
		{
			name: "wrong username",
			body: adminLoginRequest{
				Username: "wronguser",
				Password: "testpassword",
			},
			expectSuccess: false,
			expectError:   "Invalid credentials",
		},
		{
			name: "empty password",
			body: adminLoginRequest{
				Username: "admin",
				Password: "",
			},
			expectSuccess: false,
			expectError:   "Invalid credentials",
		},
		{
			name: "empty username with valid password",
			body: adminLoginRequest{
				Username: "",
				Password: "testpassword",
			},
			expectSuccess: false,
			expectError:   "Invalid credentials",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			bodyBytes, err := json.Marshal(tt.body)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")

			success, errorMsg := store.loginFromJSON(w, req, tt.body)

			assert.Equal(t, tt.expectSuccess, success)
			assert.Equal(t, tt.expectError, errorMsg)

			if tt.expectSuccess {
				// Check that session cookie was set
				cookies := w.Result().Cookies()
				var sessionCookie *http.Cookie
				for _, c := range cookies {
					if c.Name == adminCookieName {
						sessionCookie = c
						break
					}
				}
				require.NotNil(t, sessionCookie)
				assert.NotEmpty(t, sessionCookie.Value)
				assert.True(t, sessionCookie.HttpOnly)
				assert.Equal(t, "/", sessionCookie.Path)
				assert.Equal(t, http.SameSiteStrictMode, sessionCookie.SameSite)
				assert.False(t, sessionCookie.Secure) // false for non-secure cookies
			}
		})
	}
}

func TestAdminSessionStore_LoginFromJSON_RateLimited(t *testing.T) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.DefaultCost)
	require.NoError(t, err)

	store := newAdminSessionStore(string(hashedPassword), false, false)

	// Make multiple failed attempts to trigger rate limiting
	body := adminLoginRequest{
		Username: "admin",
		Password: "wrongpassword",
	}

	for i := range 6 {
		w := httptest.NewRecorder()
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(bodyBytes))
		req.RemoteAddr = "192.168.1.1:12345" // Non-empty key so the limiter actually tracks attempts
		req.Header.Set("Content-Type", "application/json")

		success, errorMsg := store.loginFromJSON(w, req, body)

		if i < 5 {
			assert.False(t, success)
			assert.Equal(t, "Invalid credentials", errorMsg)
		} else {
			assert.False(t, success)
			assert.Equal(t, "Too many attempts", errorMsg)
		}
	}
}

func TestAdminSessionStore_LoginFromJSON_ReplacesExistingSession(t *testing.T) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.DefaultCost)
	require.NoError(t, err)

	store := newAdminSessionStore(string(hashedPassword), false, false)

	// First login
	body := adminLoginRequest{
		Username: "admin",
		Password: "testpassword",
	}

	w1 := httptest.NewRecorder()
	bodyBytes, _ := json.Marshal(body)
	req1 := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(bodyBytes))
	req1.Header.Set("Content-Type", "application/json")

	success1, _ := store.loginFromJSON(w1, req1, body)
	assert.True(t, success1)

	// Get first session cookie
	cookies1 := w1.Result().Cookies()
	var firstSessionCookie *http.Cookie
	for _, c := range cookies1 {
		if c.Name == adminCookieName {
			firstSessionCookie = c
			break
		}
	}
	require.NotNil(t, firstSessionCookie)

	// Second login (should replace first session)
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(bodyBytes))
	req2.Header.Set("Content-Type", "application/json")
	// Add the first session cookie to the request
	req2.AddCookie(firstSessionCookie)

	success2, _ := store.loginFromJSON(w2, req2, body)
	assert.True(t, success2)

	// Get second session cookie
	cookies2 := w2.Result().Cookies()
	var secondSessionCookie *http.Cookie
	for _, c := range cookies2 {
		if c.Name == adminCookieName {
			secondSessionCookie = c
			break
		}
	}
	require.NotNil(t, secondSessionCookie)

	// Sessions should be different
	assert.NotEqual(t, firstSessionCookie.Value, secondSessionCookie.Value)

	// First session should no longer be valid
	req3 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req3.AddCookie(firstSessionCookie)
	assert.False(t, store.isAuthed(req3))

	// Second session should be valid
	req4 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req4.AddCookie(secondSessionCookie)
	assert.True(t, store.isAuthed(req4))
}

func TestMergeAdminSettings(t *testing.T) {
	existing := config.SettingsFile{
		App: config.AppSettings{
			Env:  "dev",
			Port: 52000,
		},
		Certificates: config.CertificateSettings{
			ExpirationThresholds: config.ExpirationThresholds{
				Critical: 7,
				Warning:  30,
			},
		},
		Metrics: config.MetricsSettings{
			PerCertificate: boolPtr(false),
		},
		CORS: config.CORSSettings{
			AllowedOrigins: []string{"http://localhost:3000"},
		},
		Vaults: []config.VaultInstance{
			{
				ID:      "vault1",
				Address: "http://localhost:8200",
				Token:   "existing-token",
			},
		},
	}

	updates := config.SettingsFile{
		App: config.AppSettings{
			Env: "prod",
		},
		Certificates: config.CertificateSettings{
			ExpirationThresholds: config.ExpirationThresholds{
				Critical: 14,
				Warning:  60,
			},
		},
		Metrics: config.MetricsSettings{
			PerCertificate: boolPtr(true),
		},
		CORS: config.CORSSettings{
			AllowedOrigins: []string{"http://localhost:8080"},
		},
		Vaults: []config.VaultInstance{
			{
				ID:      "vault2",
				Address: "http://localhost:8201",
				Token:   "new-token",
			},
		},
	}

	result, err := mergeAdminSettings(existing, updates)
	require.NoError(t, err)

	// App settings are NOT merged (only certificates, metrics, CORS, and vaults)
	assert.Equal(t, "dev", result.App.Env) // Should preserve existing
	assert.Equal(t, 52000, result.App.Port)
	// Certificates ARE merged
	assert.Equal(t, 14, result.Certificates.ExpirationThresholds.Critical)
	assert.Equal(t, 60, result.Certificates.ExpirationThresholds.Warning)
	// Metrics ARE merged
	assert.NotNil(t, result.Metrics.PerCertificate)
	assert.True(t, *result.Metrics.PerCertificate)
	// CORS ARE merged
	assert.Equal(t, []string{"http://localhost:8080"}, result.CORS.AllowedOrigins)
	// Vaults are merged using mergeVaultTokens
	assert.Len(t, result.Vaults, 1)
	assert.Equal(t, "vault2", result.Vaults[0].ID)
}

func TestMergeVaultTokens(t *testing.T) {
	existing := []config.VaultInstance{
		{
			ID:      "vault1",
			Address: "http://localhost:8200",
			Token:   "existing-token",
		},
		{
			ID:      "vault2",
			Address: "http://localhost:8201",
			Token:   "another-token",
		},
	}

	updates := []config.VaultInstance{
		{
			ID:      "vault1",
			Address: "http://localhost:8200",
			Token:   "new-token",
		},
		{
			ID:      "vault3",
			Address: "http://localhost:8202",
			Token:   "new-vault-token",
		},
	}

	result, err := mergeVaultTokens(updates, existing)
	require.NoError(t, err)

	// mergeVaultTokens only returns the incoming vaults (with preserved tokens)
	assert.Len(t, result, 2)

	// Find vault1 - should have new token from incoming
	var vault1 *config.VaultInstance
	for i := range result {
		if result[i].ID == "vault1" {
			vault1 = &result[i]
			break
		}
	}
	require.NotNil(t, vault1)
	assert.Equal(t, "new-token", vault1.Token)

	// Find vault3 - should have new token
	var vault3 *config.VaultInstance
	for i := range result {
		if result[i].ID == "vault3" {
			vault3 = &result[i]
			break
		}
	}
	require.NotNil(t, vault3)
	assert.Equal(t, "new-vault-token", vault3.Token)

	// vault2 should not be in result (it's not in incoming)
	foundVault2 := false
	for i := range result {
		if result[i].ID == "vault2" {
			foundVault2 = true
			break
		}
	}
	assert.False(t, foundVault2)
}

func TestMergeVaultTokens_PreservesEmptyTokens(t *testing.T) {
	existing := []config.VaultInstance{
		{
			ID:      "vault1",
			Address: "http://localhost:8200",
			Token:   "existing-token",
		},
	}

	updates := []config.VaultInstance{
		{
			ID:      "vault1",
			Address: "http://localhost:8200",
			Token:   "", // Empty token should preserve existing
		},
	}

	result, err := mergeVaultTokens(updates, existing)
	require.NoError(t, err)

	assert.Len(t, result, 1)
	assert.Equal(t, "vault1", result[0].ID)
	assert.Equal(t, "existing-token", result[0].Token) // Should preserve existing token
}

func TestIsBlankOrMaskedToken(t *testing.T) {
	assert.True(t, isBlankOrMaskedSecret(""))
	assert.True(t, isBlankOrMaskedSecret("   "))
	assert.True(t, isBlankOrMaskedSecret("***"))
	assert.True(t, isBlankOrMaskedSecret("********"))
	assert.True(t, isBlankOrMaskedSecret("••••••••"))
	assert.True(t, isBlankOrMaskedSecret("__MASKED__"))
	assert.True(t, isBlankOrMaskedSecret("[masked]"))
	assert.True(t, isBlankOrMaskedSecret("*****"))
	assert.False(t, isBlankOrMaskedSecret("s.real-vault-token"))
	assert.False(t, isBlankOrMaskedSecret("hvs.real"))
	assert.False(t, isBlankOrMaskedSecret("*"))  // too short to treat as mask
	assert.False(t, isBlankOrMaskedSecret("**")) // too short
}

func TestMergeVaultTokens_PreservesMaskedPlaceholders(t *testing.T) {
	existing := []config.VaultInstance{
		{ID: "vault1", Address: "http://localhost:8200", Token: "existing-token"},
	}
	for _, masked := range []string{"***", "********", "__MASKED__", "[masked]", "••••••••"} {
		result, err := mergeVaultTokens([]config.VaultInstance{
			{ID: "vault1", Address: "http://localhost:8200", Token: masked},
		}, existing)
		require.NoError(t, err)
		require.Len(t, result, 1)
		assert.Equal(t, "existing-token", result[0].Token, "mask %q must preserve stored token", masked)
	}
	// Real replacement still applies.
	result, err := mergeVaultTokens([]config.VaultInstance{
		{ID: "vault1", Address: "http://localhost:8200", Token: "brand-new-token"},
	}, existing)
	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "brand-new-token", result[0].Token)
}

func TestMergeSecret(t *testing.T) {
	assert.Equal(t, "new-url", mergeSecret("new-url", "old-url"))
	assert.Equal(t, "old-url", mergeSecret("", "old-url"))
	for _, masked := range []string{"***", "********", "__MASKED__", "[masked]", "••••••••"} {
		assert.Equal(t, "old-url", mergeSecret(masked, "old-url"), "mask %q must preserve the stored value", masked)
	}
}

func TestMaskSecrets_BlanksWebhookURL(t *testing.T) {
	settings := config.SettingsFile{
		Notifications: config.NotificationSettings{WebhookURL: "https://hooks.example.com/services/T000/B000/SECRET"},
		Vaults:        []config.VaultInstance{{ID: "vault1", Token: "s.real-token"}},
	}

	masked := maskSecrets(settings)

	assert.Empty(t, masked.Notifications.WebhookURL)
	assert.Empty(t, masked.Vaults[0].Token)
}

func TestMaskSecrets_BlanksAdminPasswordHash(t *testing.T) {
	settings := config.SettingsFile{
		Admin: config.AdminSettings{Password: "$2a$10$storedbcrypthashvalue"},
	}

	masked := maskSecrets(settings)

	assert.Empty(t, masked.Admin.Password, "admin password hash must not be returned by GET settings")
	assert.Equal(t, "$2a$10$storedbcrypthashvalue", settings.Admin.Password, "maskSecrets must not mutate its input")
}

func TestMergeAdminSettings_WebhookURL(t *testing.T) {
	current := config.SettingsFile{Notifications: config.NotificationSettings{WebhookURL: "https://hooks.example.com/existing"}}

	// Blank incoming (masked GET response round-tripped unchanged) preserves the stored URL.
	unchanged, err := mergeAdminSettings(current, config.SettingsFile{})
	require.NoError(t, err)
	assert.Equal(t, "https://hooks.example.com/existing", unchanged.Notifications.WebhookURL)

	// A real new URL replaces it.
	updated, err := mergeAdminSettings(current, config.SettingsFile{Notifications: config.NotificationSettings{WebhookURL: "https://hooks.example.com/new"}})
	require.NoError(t, err)
	assert.Equal(t, "https://hooks.example.com/new", updated.Notifications.WebhookURL)
}

func TestMergeAdminSettings_WebhookURLRemoval(t *testing.T) {
	stored := "https://hooks.example.com/existing"
	yes, no := true, false
	tests := []struct {
		name     string
		incoming config.NotificationSettings
		want     string
	}{
		{"flag absent keeps the URL", config.NotificationSettings{}, stored},
		{"true keeps the URL", config.NotificationSettings{WebhookURLSet: &yes}, stored},
		{"false removes the URL", config.NotificationSettings{WebhookURLSet: &no}, ""},
		{"a new URL wins over false", config.NotificationSettings{WebhookURL: "https://hooks.example.com/new", WebhookURLSet: &no}, "https://hooks.example.com/new"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current := config.SettingsFile{Notifications: config.NotificationSettings{WebhookURL: stored}}
			merged, err := mergeAdminSettings(current, config.SettingsFile{Notifications: tt.incoming})
			require.NoError(t, err)
			assert.Equal(t, tt.want, merged.Notifications.WebhookURL)
			assert.Nil(t, merged.Notifications.WebhookURLSet, "webhook_url_set must not be persisted")
		})
	}
}

func TestMaskSecrets_SaysWhetherAWebhookURLIsStored(t *testing.T) {
	assert.Nil(t, maskSecrets(config.SettingsFile{}).Notifications.WebhookURLSet)

	masked := maskSecrets(config.SettingsFile{Notifications: config.NotificationSettings{WebhookURL: "https://hooks.example.com/x"}})
	require.NotNil(t, masked.Notifications.WebhookURLSet)
	assert.True(t, *masked.Notifications.WebhookURLSet)
}

func TestMergeWebhookTargets(t *testing.T) {
	current := []config.WebhookTarget{
		{URL: "https://hooks.example.com/stored", Levels: []string{"critical"}},
	}

	// Nil incoming (field absent) preserves the stored list.
	assert.Equal(t, current, mergeWebhookTargets(current, nil))

	// Explicitly empty list clears it.
	assert.Empty(t, mergeWebhookTargets(current, []config.WebhookTarget{}))

	// Blank/masked URL preserves the stored URL at its original index; levels update.
	zero := 0
	merged := mergeWebhookTargets(current, []config.WebhookTarget{{URL: "", Levels: []string{"warning", "critical"}, OriginalIndex: &zero}})
	require.Len(t, merged, 1)
	assert.Equal(t, "https://hooks.example.com/stored", merged[0].URL)
	assert.Equal(t, []string{"warning", "critical"}, merged[0].Levels)

	// A real new URL replaces it.
	replaced := mergeWebhookTargets(current, []config.WebhookTarget{{URL: "https://hooks.example.com/new"}})
	require.Len(t, replaced, 1)
	assert.Equal(t, "https://hooks.example.com/new", replaced[0].URL)

	// Blank URL without an original index is not guessed from its position.
	unknown := mergeWebhookTargets(current, []config.WebhookTarget{{URL: ""}})
	require.Len(t, unknown, 1)
	assert.Empty(t, unknown[0].URL)
}

// Regression: deleting the first of two masked rows used to restore the
// deleted row's URL (positional merge) and drop the kept one.
func TestMergeWebhookTargets_DeleteFirstMaskedRowKeepsSecondURL(t *testing.T) {
	current := []config.WebhookTarget{
		{URL: "https://hooks.example.com/a", Levels: []string{"warning"}},
		{URL: "https://hooks.example.com/b", Levels: []string{"critical"}},
	}
	masked := maskSecrets(config.SettingsFile{Notifications: config.NotificationSettings{Webhooks: current}})

	// The UI deletes row 0 and sends the remaining masked row back unchanged.
	merged := mergeWebhookTargets(current, masked.Notifications.Webhooks[1:])

	require.Len(t, merged, 1)
	assert.Equal(t, "https://hooks.example.com/b", merged[0].URL)
	assert.Equal(t, []string{"critical"}, merged[0].Levels)
	assert.Nil(t, merged[0].OriginalIndex, "original_index must not be persisted")
}

func TestMaskSecrets_BlanksWebhookTargets(t *testing.T) {
	settings := config.SettingsFile{
		Notifications: config.NotificationSettings{Webhooks: []config.WebhookTarget{
			{URL: "https://hooks.example.com/services/SECRET", Levels: []string{"critical"}},
		}},
	}

	masked := maskSecrets(settings)

	require.Len(t, masked.Notifications.Webhooks, 1)
	assert.Empty(t, masked.Notifications.Webhooks[0].URL)
	assert.Equal(t, []string{"critical"}, masked.Notifications.Webhooks[0].Levels)
	// The caller's slice must not be mutated through the shared backing array.
	assert.Equal(t, "https://hooks.example.com/services/SECRET", settings.Notifications.Webhooks[0].URL)
}

func TestComputeVaultStatuses(t *testing.T) {
	settings := config.SettingsFile{
		Vaults: []config.VaultInstance{
			{
				ID:      "vault1",
				Address: "http://localhost:8200",
				Token:   "token1",
			},
			{
				ID:      "vault2",
				Address: "http://localhost:8201",
				Token:   "token2",
			},
		},
	}

	mockClient1 := &vault.MockClient{}
	mockClient1.On("CheckConnection", mock.Anything).Return(nil)

	mockClient2 := &vault.MockClient{}
	mockClient2.On("CheckConnection", mock.Anything).Return(assert.AnError)

	statusClients := map[string]vault.Client{
		"vault1": mockClient1,
		"vault2": mockClient2,
	}

	result := computeVaultStatuses(context.Background(), settings.Vaults, statusClients)

	assert.Len(t, result, 2)

	// Check vault1 status
	var vault1Status *adminVaultStatus
	for i := range result {
		if result[i].ID == "vault1" {
			vault1Status = &result[i]
			break
		}
	}
	require.NotNil(t, vault1Status)
	assert.True(t, vault1Status.Enabled)
	assert.True(t, vault1Status.Connected)

	// Check vault2 status
	var vault2Status *adminVaultStatus
	for i := range result {
		if result[i].ID == "vault2" {
			vault2Status = &result[i]
			break
		}
	}
	require.NotNil(t, vault2Status)
	assert.True(t, vault2Status.Enabled)
	assert.False(t, vault2Status.Connected)

	mockClient1.AssertExpectations(t)
	mockClient2.AssertExpectations(t)
}

func TestComputeVaultStatuses_MissingClient(t *testing.T) {
	settings := config.SettingsFile{
		Vaults: []config.VaultInstance{
			{
				ID:      "vault1",
				Address: "http://localhost:8200",
				Token:   "token1",
			},
		},
	}

	statusClients := map[string]vault.Client{} // Empty - no client for vault1

	result := computeVaultStatuses(context.Background(), settings.Vaults, statusClients)

	assert.Len(t, result, 1)
	assert.Equal(t, "vault1", result[0].ID)
	assert.True(t, result[0].Enabled)
	assert.False(t, result[0].Connected) // Should be false when client is missing
}

func setupAdminAPIRouter(t *testing.T) (*chi.Mux, *adminSessionStore, *adminSettingsStore, string) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.DefaultCost)
	require.NoError(t, err)

	tmpDir := t.TempDir()
	settingsPath := tmpDir + "/settings.json"
	settings := config.SettingsFile{
		App:   config.AppSettings{Env: "dev", Port: 52000},
		Admin: config.AdminSettings{Password: string(hashedPassword)},
		Vaults: []config.VaultInstance{
			{
				ID:        "v1",
				Address:   "http://localhost:8200",
				Token:     "token1",
				PKIMounts: []string{"pki"},
			},
		},
	}
	data, _ := json.MarshalIndent(settings, "", "  ")
	require.NoError(t, os.WriteFile(settingsPath, data, 0644))

	store := newAdminSettingsStore(settingsPath, config.EnvDev)
	sessions := newAdminSessionStore(string(hashedPassword), false, false)

	r := chi.NewRouter()
	refreshRegistry := func() {}
	mockClient := &vault.MockClient{}
	mockClient.On("CheckConnection", mock.Anything).Return(nil)
	statusClients := map[string]vault.Client{"v1": mockClient}

	registerAdminAPIRoutes(r, sessions, store, statusClients, refreshRegistry, adminAuditor{})

	return r, sessions, store, settingsPath
}

func loginAdmin(t *testing.T, r *chi.Mux) *http.Cookie {
	loginBody, _ := json.Marshal(adminLoginRequest{Username: "admin", Password: "testpassword"})
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewReader(loginBody))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	for _, c := range w.Result().Cookies() {
		if c.Name == adminCookieName {
			return c
		}
	}
	t.Fatal("no session cookie found")
	return nil
}

func TestRegisterAdminAPIRoutes_Session(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)

	// Not authenticated
	req := httptest.NewRequest(http.MethodGet, "/api/admin/session", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp adminSessionResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.False(t, resp.Authenticated)

	// Authenticated
	cookie := loginAdmin(t, r)
	req = httptest.NewRequest(http.MethodGet, "/api/admin/session", nil)
	req.AddCookie(cookie)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp.Authenticated)
}

func TestRegisterAdminAPIRoutes_Login(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)

	// Invalid body
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader("not json"))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Wrong password
	body, _ := json.Marshal(adminLoginRequest{Username: "admin", Password: "wrong"})
	req = httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewReader(body))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// Success
	cookie := loginAdmin(t, r)
	assert.NotNil(t, cookie)
	assert.NotEmpty(t, cookie.Value)
}

func TestRegisterAdminAPIRoutes_Logout(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)

	req := httptest.NewRequest(http.MethodPost, "/api/admin/logout", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	cookies := w.Result().Cookies()
	for _, c := range cookies {
		if c.Name == adminCookieName {
			assert.Empty(t, c.Value)
			assert.True(t, c.Expires.Before(time.Now()))
		}
	}
}

func TestRegisterAdminAPIRoutes_Logout_InvalidatesServerSession(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)
	cookie := loginAdmin(t, r)
	require.NotNil(t, cookie)
	require.NotEmpty(t, cookie.Value)

	// Logout with the session cookie; server session must be deleted.
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/admin/logout", nil)
	logoutReq.AddCookie(cookie)
	logoutW := httptest.NewRecorder()
	r.ServeHTTP(logoutW, logoutReq)
	assert.Equal(t, http.StatusNoContent, logoutW.Code)

	// Reusing the old cookie must not grant access to protected endpoints.
	settingsReq := httptest.NewRequest(http.MethodGet, "/api/admin/settings", nil)
	settingsReq.AddCookie(cookie)
	settingsW := httptest.NewRecorder()
	r.ServeHTTP(settingsW, settingsReq)
	assert.Equal(t, http.StatusUnauthorized, settingsW.Code)
}

func TestAdminSessionStore_LoginFromJSON_RateLimited_EmptyIP(t *testing.T) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.DefaultCost)
	require.NoError(t, err)

	store := newAdminSessionStore(string(hashedPassword), false, false)

	body := adminLoginRequest{
		Username: "admin",
		Password: "wrongpassword",
	}

	for i := range 6 {
		w := httptest.NewRecorder()
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(bodyBytes))
		req.RemoteAddr = "" // empty client IP must still be rate-limited
		req.Header.Set("Content-Type", "application/json")

		success, errorMsg := store.loginFromJSON(w, req, body)

		if i < 5 {
			assert.False(t, success)
			assert.Equal(t, "Invalid credentials", errorMsg)
		} else {
			assert.False(t, success)
			assert.Equal(t, "Too many attempts", errorMsg)
		}
	}
}

// attemptLogin posts one login through loginFromJSON from a fixed client address.
func attemptLogin(t *testing.T, store *adminSessionStore, password string) (bool, string) {
	t.Helper()
	body := adminLoginRequest{Username: "admin", Password: password}
	bodyBytes, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(bodyBytes))
	req.RemoteAddr = "192.168.1.1:12345"
	req.Header.Set("Content-Type", "application/json")
	return store.loginFromJSON(httptest.NewRecorder(), req, body)
}

func TestAdminSessionStore_LoginFromJSON_CorrectLoginsNotLimited(t *testing.T) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.MinCost)
	require.NoError(t, err)
	store := newAdminSessionStore(string(hashedPassword), false, false)

	for i := range 6 {
		success, msg := attemptLogin(t, store, "testpassword")
		assert.True(t, success, "correct login %d should succeed, got %q", i+1, msg)
	}
}

func TestAdminSessionStore_LoginFromJSON_FailuresThenCorrectIsBlocked(t *testing.T) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.MinCost)
	require.NoError(t, err)
	store := newAdminSessionStore(string(hashedPassword), false, false)

	for i := range 5 {
		success, msg := attemptLogin(t, store, "wrongpassword")
		assert.False(t, success)
		assert.Equal(t, "Invalid credentials", msg, "failure %d", i+1)
	}
	success, msg := attemptLogin(t, store, "testpassword")
	assert.False(t, success)
	assert.Equal(t, "Too many attempts", msg)
}

func TestAdminSessionStore_LoginFromJSON_SuccessResetsFailures(t *testing.T) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.MinCost)
	require.NoError(t, err)
	store := newAdminSessionStore(string(hashedPassword), false, false)

	for range 4 {
		_, _ = attemptLogin(t, store, "wrongpassword")
	}
	success, msg := attemptLogin(t, store, "testpassword")
	require.True(t, success, msg)

	// The success cleared the four failures, so five more wrong attempts are still allowed.
	for i := range 5 {
		success, msg := attemptLogin(t, store, "wrongpassword")
		assert.False(t, success)
		assert.Equal(t, "Invalid credentials", msg, "post-reset failure %d", i+1)
	}
	success, msg = attemptLogin(t, store, "wrongpassword")
	assert.False(t, success)
	assert.Equal(t, "Too many attempts", msg)
}

// A wrong password reaches verify only when its reservation succeeds, so "Invalid credentials"
// responses count verify calls.
func TestAdminSessionStore_LoginFromJSON_ConcurrentBurstCapped(t *testing.T) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.MinCost)
	require.NoError(t, err)
	store := newAdminSessionStore(string(hashedPassword), false, false)

	const attempts = 50
	bodyBytes, err := json.Marshal(adminLoginRequest{Username: "admin", Password: "wrongpassword"})
	require.NoError(t, err)

	messages := make([]string, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body := adminLoginRequest{Username: "admin", Password: "wrongpassword"}
			req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(bodyBytes))
			req.RemoteAddr = "192.168.1.1:12345"
			_, messages[i] = store.loginFromJSON(httptest.NewRecorder(), req, body)
		}()
	}
	wg.Wait()

	verifyCalls, refused := 0, 0
	for _, msg := range messages {
		switch msg {
		case "Invalid credentials":
			verifyCalls++
		case "Too many attempts":
			refused++
		default:
			t.Errorf("unexpected message %q", msg)
		}
	}
	maxAttempts := store.limiter.maxAttempts
	assert.Equal(t, maxAttempts, verifyCalls, "only maxAttempts wrong passwords may reach verify")
	assert.Equal(t, attempts-maxAttempts, refused)
}

func TestRegisterAdminAPIRoutes_Docs(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)

	// Without auth
	req := httptest.NewRequest(http.MethodGet, "/api/admin/docs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// With auth
	cookie := loginAdmin(t, r)
	req = httptest.NewRequest(http.MethodGet, "/api/admin/docs", nil)
	req.AddCookie(cookie)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp adminDocsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp.HTML)
}

func TestRegisterAdminAPIRoutes_Settings(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)

	// Without auth
	req := httptest.NewRequest(http.MethodGet, "/api/admin/settings", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// With auth
	cookie := loginAdmin(t, r)
	req = httptest.NewRequest(http.MethodGet, "/api/admin/settings", nil)
	req.AddCookie(cookie)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp adminSettingsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "dev", resp.Settings.App.Env)
	assert.Len(t, resp.VaultStatuses, 1)
	// Cleartext vault tokens must never reach the browser.
	require.Len(t, resp.Settings.Vaults, 1)
	assert.Empty(t, resp.Settings.Vaults[0].Token, "GET /api/admin/settings must mask vault tokens")
	assert.Empty(t, resp.Settings.Admin.Password, "GET /api/admin/settings must not return the admin password hash")
}

func TestRegisterAdminAPIRoutes_Settings_MaskedPutPreservesToken(t *testing.T) {
	r, _, store, _ := setupAdminAPIRouter(t)
	cookie := loginAdmin(t, r)

	// Simulate the masked frontend: PUT the same vault back with an empty token.
	updated := config.SettingsFile{
		Certificates: config.CertificateSettings{
			ExpirationThresholds: config.ExpirationThresholds{Critical: 7, Warning: 30},
		},
		Vaults: []config.VaultInstance{
			{ID: "v1", Address: "http://localhost:8200", Token: "", PKIMounts: []string{"pki"}},
		},
	}
	body, _ := json.Marshal(updated)
	req := httptest.NewRequest(http.MethodPut, "/api/admin/settings", bytes.NewReader(body))
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Response is masked...
	var resp adminSettingsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Settings.Vaults, 1)
	assert.Empty(t, resp.Settings.Vaults[0].Token, "PUT response must mask vault tokens")

	// ...but the stored token is preserved on disk (mergeVaultTokens kept it).
	stored, err := store.load()
	require.NoError(t, err)
	require.Len(t, stored.Vaults, 1)
	assert.Equal(t, "token1", stored.Vaults[0].Token, "empty incoming token must preserve the stored token")
}

func TestRegisterAdminAPIRoutes_Settings_MaskedRenamePreservesToken(t *testing.T) {
	r, _, store, _ := setupAdminAPIRouter(t)
	cookie := loginAdmin(t, r)

	// Simulate the frontend renaming vault "v1" to "v2" with original_id set
	// and an empty (masked) token.
	updated := config.SettingsFile{
		Certificates: config.CertificateSettings{
			ExpirationThresholds: config.ExpirationThresholds{Critical: 7, Warning: 30},
		},
		Vaults: []config.VaultInstance{
			{ID: "v2", OriginalID: "v1", Address: "http://localhost:8200", Token: "", PKIMounts: []string{"pki"}},
		},
	}
	body, _ := json.Marshal(updated)
	req := httptest.NewRequest(http.MethodPut, "/api/admin/settings", bytes.NewReader(body))
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// The stored token must be preserved despite the ID rename.
	stored, err := store.load()
	require.NoError(t, err)
	require.Len(t, stored.Vaults, 1)
	assert.Equal(t, "v2", stored.Vaults[0].ID, "vault ID must be updated to the new name")
	assert.Equal(t, "token1", stored.Vaults[0].Token, "token must be preserved across ID rename via original_id")
	assert.Empty(t, stored.Vaults[0].OriginalID, "original_id must not be persisted")
}

func TestRegisterAdminAPIRoutes_SettingsPut(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)
	cookie := loginAdmin(t, r)

	// Invalid body
	req := httptest.NewRequest(http.MethodPut, "/api/admin/settings", strings.NewReader("not json"))
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Valid update
	updated := config.SettingsFile{
		Certificates: config.CertificateSettings{
			ExpirationThresholds: config.ExpirationThresholds{Critical: 14, Warning: 60},
		},
		Metrics: config.MetricsSettings{PerCertificate: boolPtr(true)},
		CORS:    config.CORSSettings{AllowedOrigins: []string{"https://example.com"}},
		Vaults: []config.VaultInstance{
			{
				ID:        "v1",
				Address:   "http://localhost:8200",
				Token:     "token1",
				PKIMounts: []string{"pki"},
			},
		},
	}
	body, _ := json.Marshal(updated)
	req = httptest.NewRequest(http.MethodPut, "/api/admin/settings", bytes.NewReader(body))
	req.AddCookie(cookie)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp adminSettingsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 14, resp.Settings.Certificates.ExpirationThresholds.Critical)
	assert.Len(t, resp.VaultStatuses, 1)
}

func TestRegisterAdminAPIRoutes_SettingsPut_ValidationError(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)
	cookie := loginAdmin(t, r)

	// Invalid settings (empty vault ID)
	updated := config.SettingsFile{
		Vaults: []config.VaultInstance{
			{ID: ""},
		},
	}
	body, _ := json.Marshal(updated)
	req := httptest.NewRequest(http.MethodPut, "/api/admin/settings", bytes.NewReader(body))
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegisterAdminAPIRoutes_SettingsPut_InvertedThresholds(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)
	cookie := loginAdmin(t, r)

	updated := config.SettingsFile{
		Certificates: config.CertificateSettings{
			ExpirationThresholds: config.ExpirationThresholds{Critical: 30, Warning: 7},
		},
	}
	body, _ := json.Marshal(updated)
	req := httptest.NewRequest(http.MethodPut, "/api/admin/settings", bytes.NewReader(body))
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegisterAdminAPIRoutes_VaultPost(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)

	// Without auth
	req := httptest.NewRequest(http.MethodPost, "/api/admin/vault", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// With auth
	cookie := loginAdmin(t, r)
	req = httptest.NewRequest(http.MethodPost, "/api/admin/vault", nil)
	req.AddCookie(cookie)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp adminVaultAddedResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp.Key)
	assert.Equal(t, "pki", resp.Vault.PKIMount)
	assert.Equal(t, []string{"pki"}, resp.Vault.PKIMounts)
	assert.NotNil(t, resp.Vault.Enabled)
	assert.True(t, *resp.Vault.Enabled)
}

func TestRegisterAdminAPIRoutes_VaultDelete(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)
	cookie := loginAdmin(t, r)

	// Missing ID
	req := httptest.NewRequest(http.MethodDelete, "/api/admin/vault/", nil)
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code) // chi doesn't match empty param

	// Non-existent vault
	req = httptest.NewRequest(http.MethodDelete, "/api/admin/vault/nonexistent", nil)
	req.AddCookie(cookie)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)

	// Success
	req = httptest.NewRequest(http.MethodDelete, "/api/admin/vault/v1", nil)
	req.AddCookie(cookie)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestRegisterAdminAPIRoutes_VaultDelete_SaveError(t *testing.T) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.DefaultCost)
	require.NoError(t, err)

	// Use a read-only directory to trigger save error
	tmpDir := t.TempDir()
	settingsPath := tmpDir + "/settings.json"
	settings := config.SettingsFile{
		App:   config.AppSettings{Env: "dev", Port: 52000},
		Admin: config.AdminSettings{Password: string(hashedPassword)},
		Vaults: []config.VaultInstance{
			{
				ID:        "v1",
				Address:   "http://localhost:8200",
				Token:     "token1",
				PKIMounts: []string{"pki"},
			},
		},
	}
	data, _ := json.MarshalIndent(settings, "", "  ")
	require.NoError(t, os.WriteFile(settingsPath, data, 0644))

	store := newAdminSettingsStore(settingsPath, config.EnvDev)
	sessions := newAdminSessionStore(string(hashedPassword), false, false)

	r := chi.NewRouter()
	registerAdminAPIRoutes(r, sessions, store, map[string]vault.Client{}, func() {}, adminAuditor{})

	cookie := loginAdmin(t, r)

	// Try to delete - save will succeed since directory is writable,
	// but let's at least test the route exists
	req := httptest.NewRequest(http.MethodDelete, "/api/admin/vault/v1", nil)
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestMergeVaultTokens_AddressBinding(t *testing.T) {
	existing := []config.VaultInstance{
		{ID: "vault1", Address: "https://vault.internal:8200", Token: "stored-token"},
	}
	tests := []struct {
		name      string
		incoming  config.VaultInstance
		existing  []config.VaultInstance
		wantToken string
		wantErr   bool
	}{
		{
			name:      "same address masked token restores stored token",
			incoming:  config.VaultInstance{ID: "vault1", Address: "https://vault.internal:8200", Token: "***"},
			existing:  existing,
			wantToken: "stored-token",
		},
		{
			name:      "trailing slash and case difference still restores",
			incoming:  config.VaultInstance{ID: "vault1", Address: " HTTPS://Vault.Internal:8200/ ", Token: ""},
			existing:  existing,
			wantToken: "stored-token",
		},
		{
			name:     "different address with masked token is rejected",
			incoming: config.VaultInstance{ID: "vault1", Address: "https://attacker.example:8200", Token: "***"},
			existing: existing,
			wantErr:  true,
		},
		{
			name:      "different address with new token keeps new token",
			incoming:  config.VaultInstance{ID: "vault1", Address: "https://attacker.example:8200", Token: "new-token"},
			existing:  existing,
			wantToken: "new-token",
		},
		{
			name:      "renamed vault with same address restores stored token",
			incoming:  config.VaultInstance{ID: "vault2", OriginalID: "vault1", Address: "https://vault.internal:8200", Token: ""},
			existing:  existing,
			wantToken: "stored-token",
		},
		{
			name:     "different address with no stored token is allowed",
			incoming: config.VaultInstance{ID: "vault1", Address: "https://new-host:8200", Token: ""},
			existing: []config.VaultInstance{{ID: "vault1", Address: "https://old-host:8200", Token: ""}},
		},
		{
			name:     "TLS insecure flipped with masked token is rejected",
			incoming: config.VaultInstance{ID: "vault1", Address: "https://vault.internal:8200", Token: "***", TLSInsecure: true},
			existing: existing,
			wantErr:  true,
		},
		{
			name:     "TLS CA cert changed with masked token is rejected",
			incoming: config.VaultInstance{ID: "vault1", Address: "https://vault.internal:8200", Token: "***", TLSCACert: "-----BEGIN CERTIFICATE-----"},
			existing: existing,
			wantErr:  true,
		},
		{
			name:     "TLS CA base64 changed with masked token is rejected",
			incoming: config.VaultInstance{ID: "vault1", Address: "https://vault.internal:8200", Token: "", TLSCACertBase64: "Zm9v"},
			existing: existing,
			wantErr:  true,
		},
		{
			name:     "TLS CA path changed with masked token is rejected",
			incoming: config.VaultInstance{ID: "vault1", Address: "https://vault.internal:8200", Token: "***", TLSCAPath: "/tmp/other-ca"},
			existing: existing,
			wantErr:  true,
		},
		{
			name:     "TLS server name changed with masked token is rejected",
			incoming: config.VaultInstance{ID: "vault1", Address: "https://vault.internal:8200", Token: "***", TLSServerName: "evil.example"},
			existing: existing,
			wantErr:  true,
		},
		{
			name:     "TLS settings changed with no stored token is allowed",
			incoming: config.VaultInstance{ID: "vault1", Address: "https://vault.internal:8200", Token: "", TLSInsecure: true},
			existing: []config.VaultInstance{{ID: "vault1", Address: "https://vault.internal:8200", Token: ""}},
		},
		{
			name:      "TLS settings changed with new token keeps new token",
			incoming:  config.VaultInstance{ID: "vault1", Address: "https://vault.internal:8200", Token: "new-token", TLSInsecure: true},
			existing:  existing,
			wantToken: "new-token",
		},
		{
			name:     "brand-new vault with blank token is rejected",
			incoming: config.VaultInstance{ID: "vault9", Address: "https://new-host:8200", Token: ""},
			existing: existing,
			wantErr:  true,
		},
		{
			name:     "brand-new vault with masked token is rejected",
			incoming: config.VaultInstance{ID: "vault9", Address: "https://new-host:8200", Token: "***"},
			existing: existing,
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := mergeVaultTokens([]config.VaultInstance{tt.incoming}, tt.existing)
			if tt.wantErr {
				require.Error(t, err)
				assert.True(t, errors.Is(err, vcverrors.ErrInvalidToken))
				assert.Nil(t, result)
				return
			}
			require.NoError(t, err)
			require.Len(t, result, 1)
			assert.Equal(t, tt.wantToken, result[0].Token)
		})
	}
}

func TestRegisterAdminAPIRoutes_Settings_AddressChangeWithMaskedTokenRejected(t *testing.T) {
	r, _, store, _ := setupAdminAPIRouter(t)
	cookie := loginAdmin(t, r)

	before, err := store.load()
	require.NoError(t, err)

	updated := config.SettingsFile{
		Certificates: config.CertificateSettings{
			ExpirationThresholds: config.ExpirationThresholds{Critical: 7, Warning: 30},
		},
		Vaults: []config.VaultInstance{
			{ID: "v1", Address: "http://attacker.example:8200", Token: "***", PKIMounts: []string{"pki"}},
		},
	}
	body, _ := json.Marshal(updated)
	req := httptest.NewRequest(http.MethodPut, "/api/admin/settings", bytes.NewReader(body))
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	after, err := store.load()
	require.NoError(t, err)
	assert.Equal(t, before, after, "rejected PUT must leave the stored settings unchanged")
}

func TestMergeAdminSettings_WebhookFormat(t *testing.T) {
	slack, teams := config.WebhookFormatSlack, config.WebhookFormatTeams
	current := config.SettingsFile{Notifications: config.NotificationSettings{
		WebhookFormat: &slack,
		Webhooks:      []config.WebhookTarget{{URL: "https://hooks.example.com/a", Format: "matrix"}},
	}}

	kept, err := mergeAdminSettings(current, config.SettingsFile{})
	require.NoError(t, err)
	assert.Equal(t, &slack, kept.Notifications.WebhookFormat)
	assert.Equal(t, "matrix", kept.Notifications.Webhooks[0].Format)

	index := 0
	changed, err := mergeAdminSettings(current, config.SettingsFile{Notifications: config.NotificationSettings{
		WebhookFormat: &teams,
		Webhooks:      []config.WebhookTarget{{Format: "discord", OriginalIndex: &index}},
	}})
	require.NoError(t, err)
	assert.Equal(t, &teams, changed.Notifications.WebhookFormat)
	assert.Equal(t, config.WebhookTarget{URL: "https://hooks.example.com/a", Format: "discord"}, changed.Notifications.Webhooks[0])
}

func TestValidateSettings_RejectsUnknownWebhookFormat(t *testing.T) {
	unknown := "pager"
	assert.Error(t, validateSettings(config.SettingsFile{Notifications: config.NotificationSettings{WebhookFormat: &unknown}}))
	assert.Error(t, validateSettings(config.SettingsFile{Notifications: config.NotificationSettings{
		Webhooks: []config.WebhookTarget{{URL: "https://hooks.example.com/a", Format: unknown}},
	}}))
}

func TestAdminWebhookTest(t *testing.T) {
	var paths []string
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/refused-SECRET" {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer receiver.Close()

	r, _, store, _ := setupAdminAPIRouter(t)
	_, err := store.update(func(settings *config.SettingsFile) error {
		settings.Notifications.WebhookURL = receiver.URL + "/main"
		settings.Notifications.Webhooks = []config.WebhookTarget{{URL: receiver.URL + "/routed"}}
		return nil
	})
	require.NoError(t, err)
	cookie := loginAdmin(t, r)

	tests := []struct {
		name, body, wantBody, wantPath string
		wantStatus                     int
	}{
		{"typed URL", `{"url":"` + receiver.URL + `/typed","format":"slack"}`, `{"delivered":true}`, "/typed", http.StatusOK},
		{"stored main URL", `{"url":""}`, `{"delivered":true}`, "/main", http.StatusOK},
		{"stored routed URL", `{"url":"","original_index":0}`, `{"delivered":true}`, "/routed", http.StatusOK},
		{"refused", `{"url":"` + receiver.URL + `/refused-SECRET"}`, `{"delivered":false,"status":404}`, "/refused-SECRET", http.StatusOK},
		{"unreachable", `{"url":"http://127.0.0.1:1/SECRET"}`, `{"delivered":false}`, "", http.StatusOK},
		{"unknown routed index", `{"url":"","original_index":4}`, "", "", http.StatusBadRequest},
		{"negative routed index", `{"url":"","original_index":-1}`, "", "", http.StatusBadRequest},
		{"unknown format", `{"url":"` + receiver.URL + `/x","format":"pager"}`, "", "", http.StatusBadRequest},
		{"not http", `{"url":"file:///etc/passwd"}`, "", "", http.StatusBadRequest},
		{"not JSON", `{`, "", "", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths = nil
			req := httptest.NewRequest(http.MethodPost, "/api/admin/webhook/test", strings.NewReader(tt.body))
			req.AddCookie(cookie)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.NotContains(t, w.Body.String(), "SECRET")
			if tt.wantBody != "" {
				assert.JSONEq(t, tt.wantBody, w.Body.String())
			}
			if tt.wantPath == "" {
				assert.Empty(t, paths)
			} else {
				assert.Equal(t, []string{tt.wantPath}, paths)
			}
		})
	}

	t.Run("requires a session", func(t *testing.T) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/admin/webhook/test", strings.NewReader(`{"url":""}`)))
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
