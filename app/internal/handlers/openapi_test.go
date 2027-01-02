package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"vcv/internal/version"
)

func TestOpenAPISpec_ServesDocument(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/openapi.json", nil)
	w := httptest.NewRecorder()

	OpenAPISpec(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))

	var doc map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &doc))

	assert.Equal(t, "3.0.3", doc["openapi"])
	info, ok := doc["info"].(map[string]any)
	require.True(t, ok, "info object present")
	assert.Equal(t, version.Version, info["version"])

	components, ok := doc["components"].(map[string]any)
	require.True(t, ok, "components object present")
	schemes, ok := components["securitySchemes"].(map[string]any)
	require.True(t, ok, "securitySchemes object present")
	cookieAuth, ok := schemes["cookieAuth"].(map[string]any)
	require.True(t, ok, "cookieAuth scheme present")
	assert.Equal(t, "apiKey", cookieAuth["type"])
	assert.Equal(t, "cookie", cookieAuth["in"])
	assert.Equal(t, "vcv_admin_session", cookieAuth["name"])

	paths, ok := doc["paths"].(map[string]any)
	require.True(t, ok, "paths object present")
	expectedPaths := []string{
		"/api/certs",
		"/api/certs/{id}/details",
		"/api/certs/{id}/ca",
		"/api/certs/{id}/pem",
		"/api/status",
		"/api/config",
		"/api/version",
		"/api/openapi.json",
		"/api/health",
		"/api/ready",
		"/api/i18n",
		"/metrics",
		"/api/admin/session",
		"/api/admin/login",
		"/api/admin/logout",
		"/api/admin/docs",
		"/api/admin/settings",
		"/api/admin/webhook/test",
		"/api/admin/vault/{id}",
		"/api/cache/invalidate",
	}
	assert.Len(t, paths, len(expectedPaths))
	for _, p := range expectedPaths {
		assert.Contains(t, paths, p, "spec documents %s", p)
	}

	// Verify PUT /api/admin/settings exists alongside GET and has expected responses.
	settingsPath := paths["/api/admin/settings"].(map[string]any)
	assert.Contains(t, settingsPath, "get")
	putSettings, ok := settingsPath["put"].(map[string]any)
	require.True(t, ok, "PUT /api/admin/settings documented")
	putResponses := putSettings["responses"].(map[string]any)
	for _, code := range []string{"200", "400", "401", "403", "500"} {
		assert.Contains(t, putResponses, code)
	}

	// Verify 204 No Content on logout and vault delete.
	logoutResponses := paths["/api/admin/logout"].(map[string]any)["post"].(map[string]any)["responses"].(map[string]any)
	assert.Contains(t, logoutResponses, "204")
	assert.NotContains(t, logoutResponses, "200")

	vaultDeleteResponses := paths["/api/admin/vault/{id}"].(map[string]any)["delete"].(map[string]any)["responses"].(map[string]any)
	assert.Contains(t, vaultDeleteResponses, "204")
	assert.NotContains(t, vaultDeleteResponses, "200")
	for _, code := range []string{"400", "401", "403", "404", "500"} {
		assert.Contains(t, vaultDeleteResponses, code)
	}

	// Verify required {id} path parameter on all {id} routes.
	for _, tc := range []struct {
		path   string
		method string
	}{
		{"/api/certs/{id}/details", "get"},
		{"/api/certs/{id}/ca", "get"},
		{"/api/certs/{id}/pem", "get"},
		{"/api/admin/vault/{id}", "delete"},
	} {
		op := paths[tc.path].(map[string]any)[tc.method].(map[string]any)
		params, ok := op["parameters"].([]any)
		require.True(t, ok, "%s %s should define parameters", tc.method, tc.path)
		var foundID bool
		for _, raw := range params {
			param := raw.(map[string]any)
			if param["name"] == "id" && param["in"] == "path" && param["required"] == true {
				foundID = true
			}
		}
		assert.True(t, foundID, "%s %s should define required path parameter id", tc.method, tc.path)
	}

	// Verify min_days and max_days query parameters on GET /api/certs.
	certsParams := paths["/api/certs"].(map[string]any)["get"].(map[string]any)["parameters"].([]any)
	paramNames := make(map[string]bool, len(certsParams))
	for _, raw := range certsParams {
		paramNames[raw.(map[string]any)["name"].(string)] = true
	}
	assert.True(t, paramNames["min_days"], "/api/certs should document min_days")
	assert.True(t, paramNames["max_days"], "/api/certs should document max_days")
}
