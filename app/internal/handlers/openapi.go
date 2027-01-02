package handlers

import (
	"encoding/json"
	"net/http"

	"vcv/internal/version"
)

// OpenAPISpec serves a curated OpenAPI 3.0 document describing the vcv JSON
// API. It is generated from code (not from reflection) so it stays readable
// and never leaks internal types: update it alongside route changes.
// Public inventory endpoints are unauthenticated by design (private-network
// threat model, see app/README.md); admin endpoints require the session
// cookie set by POST /api/admin/login.
func OpenAPISpec(w http.ResponseWriter, _ *http.Request) {
	spec := map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       "VaultCertsViewer API",
			"version":     version.Version,
			"description": "Read-only certificate inventory over Vault/OpenBao PKI mounts, plus an optional session-authenticated admin API. Serve the UI from / and /admin; talk JSON everywhere else.",
		},
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"cookieAuth": map[string]any{
					"type": "apiKey",
					"in":   "cookie",
					"name": "vcv_admin_session",
				},
			},
		},
		"paths": openAPIPaths(),
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(spec)
}

func openAPIPaths() map[string]any {
	adminSecurity := []any{map[string]any{"cookieAuth": []any{}}}
	idParam := func(description string) []any {
		return []any{
			map[string]any{
				"name":        "id",
				"in":          "path",
				"required":    true,
				"schema":      map[string]any{"type": "string"},
				"description": description,
			},
		}
	}
	get := func(summary, description string) map[string]any {
		return map[string]any{
			"get": map[string]any{
				"summary":     summary,
				"description": description,
				"responses": map[string]any{
					"200": map[string]any{"description": "OK"},
				},
			},
		}
	}
	return map[string]any{
		"/api/certs": map[string]any{
			"get": map[string]any{
				"summary":     "List certificates",
				"description": "Partial-success envelope: certificates plus per-vault errors. Supports search/filter/sort/pagination; without page params returns the first 1000 items (use page_size=all for the full list). Response adds total, page, page_size, total_pages, and status counts.",
				"parameters": []any{
					map[string]any{"name": "mounts", "in": "query", "schema": map[string]any{"type": "string"}, "description": "Comma-separated PKI mounts to include; supports __all__ and vault|mount keys."},
					map[string]any{"name": "search", "in": "query", "schema": map[string]any{"type": "string"}, "description": "Case-insensitive substring over common name, serial, and SANs."},
					map[string]any{"name": "status", "in": "query", "schema": map[string]any{"type": "string"}, "description": "Comma-separated tiers: valid,warning,critical,expired,revoked."},
					map[string]any{"name": "cert_type", "in": "query", "schema": map[string]any{"type": "string"}, "description": "One of all,machine,user,both,unknown."},
					map[string]any{"name": "issuer", "in": "query", "schema": map[string]any{"type": "string"}, "description": "Exact case-sensitive issuer common name."},
					map[string]any{"name": "key_algorithm", "in": "query", "schema": map[string]any{"type": "string"}, "description": "Exact case-sensitive public key algorithm."},
					map[string]any{"name": "key_size", "in": "query", "schema": map[string]any{"type": "integer", "minimum": 1}, "description": "Exact public key size in bits."},
					map[string]any{"name": "min_days", "in": "query", "schema": map[string]any{"type": "integer", "minimum": 0}, "description": "Inclusive lower bound on days until expiry."},
					map[string]any{"name": "max_days", "in": "query", "schema": map[string]any{"type": "integer", "minimum": 0}, "description": "Inclusive upper bound on days until expiry."},
					map[string]any{"name": "sort", "in": "query", "schema": map[string]any{"type": "string"}, "description": "One of commonName,expiresAt,vault,pki."},
					map[string]any{"name": "order", "in": "query", "schema": map[string]any{"type": "string"}, "description": "asc or desc (default asc)."},
					map[string]any{"name": "page", "in": "query", "schema": map[string]any{"type": "integer", "minimum": 1}, "description": "1-based page number."},
					map[string]any{"name": "page_size", "in": "query", "schema": map[string]any{"type": "string"}, "description": "Items per page (numeric, capped at 1000) or all."},
				},
				"responses": map[string]any{
					"200": map[string]any{"description": "OK"},
					"304": map[string]any{"description": "Not Modified (ETag match)"},
					"400": map[string]any{"description": "Invalid query parameter"},
					"500": map[string]any{"description": "Internal server error"},
				},
			},
		},
		"/api/certs/{id}/details": map[string]any{
			"get": map[string]any{
				"summary":     "Certificate details",
				"description": "Detailed view for one certificate. The id path segment must be URL-encoded.",
				"parameters":  idParam("URL-encoded composite certificate ID."),
				"responses": map[string]any{
					"200": map[string]any{"description": "OK"},
					"400": map[string]any{"description": "Invalid certificate ID"},
					"500": map[string]any{"description": "Internal server error"},
				},
			},
		},
		"/api/certs/{id}/ca": map[string]any{
			"get": map[string]any{
				"summary":     "Signing authority",
				"description": "CA that signed the certificate. The id of a returned CA can be passed back to climb the chain. 404 when the CA is not in Vault.",
				"parameters":  idParam("URL-encoded composite certificate ID."),
				"responses": map[string]any{
					"200": map[string]any{"description": "OK"},
					"400": map[string]any{"description": "Invalid certificate ID"},
					"404": map[string]any{"description": "Signing CA not found in Vault"},
					"500": map[string]any{"description": "Internal server error"},
				},
			},
		},
		"/api/certs/{id}/pem": map[string]any{
			"get": map[string]any{
				"summary":     "Certificate PEM",
				"description": "Public X.509 PEM as JSON. Private keys are never returned.",
				"parameters":  idParam("URL-encoded composite certificate ID."),
				"responses": map[string]any{
					"200": map[string]any{"description": "OK"},
					"400": map[string]any{"description": "Invalid certificate ID"},
					"500": map[string]any{"description": "Internal server error"},
				},
			},
		},
		"/api/status":       get("Vault status", "Per-vault connectivity with sanitized error strings, plus version and admin_api_enabled."),
		"/api/config":       get("Public configuration", "Expiration thresholds, mounts, and other public settings."),
		"/api/version":      get("Version info", "Build version. Served for LAN inventory clients; block at the reverse proxy if you prefer."),
		"/api/openapi.json": get("API specification", "This document."),
		"/api/health":       get("Liveness probe", "Always 200 with an empty body when the process is alive."),
		"/api/ready":        get("Readiness probe", "200 with an empty body when ready to serve. Stays green when only the admin API is disabled."),
		"/api/i18n": map[string]any{
			"get": map[string]any{
				"summary":     "UI translations",
				"description": "Message bundle for the requested language.",
				"parameters": []any{
					map[string]any{
						"name": "lang",
						"in":   "query",
						"schema": map[string]any{
							"type": "string",
							"enum": []any{"en", "fr", "de", "it", "es"},
						},
					},
				},
				"responses": map[string]any{"200": map[string]any{"description": "OK"}},
			},
		},
		"/metrics":           get("Prometheus metrics", "Prometheus text exposition format. Scrape on private networks only."),
		"/api/admin/session": get("Admin session status", "Whether the request carries an authenticated admin session."),
		"/api/admin/login": map[string]any{
			"post": map[string]any{
				"summary":     "Admin login",
				"description": "JSON credentials; sets the vcv_admin_session cookie. Rate-limited per client IP.",
				"responses": map[string]any{
					"200": map[string]any{"description": "Authenticated"},
					"400": map[string]any{"description": "Invalid request body"},
					"401": map[string]any{"description": "Invalid credentials"},
					"403": map[string]any{"description": "CSRF validation failed"},
					"429": map[string]any{"description": "Too many attempts"},
				},
			},
		},
		"/api/admin/logout": map[string]any{
			"post": map[string]any{
				"summary":     "Admin logout",
				"description": "Clears the session cookie.",
				"responses": map[string]any{
					"204": map[string]any{"description": "No Content"},
				},
			},
		},
		"/api/admin/docs": map[string]any{
			"get": map[string]any{
				"summary":     "Admin documentation",
				"description": "Embedded operational docs returned as JSON {\"html\": \"...\"}. Requires admin session.",
				"security":    adminSecurity,
				"responses": map[string]any{
					"200": map[string]any{"description": "OK"},
					"401": map[string]any{"description": "Unauthorized"},
				},
			},
		},
		"/api/admin/settings": map[string]any{
			"get": map[string]any{
				"summary":     "Get admin settings",
				"description": "Masked settings JSON (tokens and webhook secrets masked). Requires admin session.",
				"security":    adminSecurity,
				"responses": map[string]any{
					"200": map[string]any{"description": "OK"},
					"401": map[string]any{"description": "Unauthorized"},
				},
			},
			"put": map[string]any{
				"summary":     "Update admin settings",
				"description": "Updates settings JSON; blank or masked secret values preserve the stored value. Response includes restart_required when a restart is needed to apply changes. Requires admin session.",
				"security":    adminSecurity,
				"requestBody": map[string]any{
					"required":    true,
					"description": "Settings payload matching GET /api/admin/settings; blank or masked secrets preserve the existing stored values.",
					"content": map[string]any{
						"application/json": map[string]any{
							"schema": map[string]any{"type": "object"},
						},
					},
				},
				"responses": map[string]any{
					"200": map[string]any{"description": "Updated settings with restart_required flag"},
					"400": map[string]any{"description": "Invalid settings payload"},
					"401": map[string]any{"description": "Unauthorized"},
					"403": map[string]any{"description": "CSRF validation failed"},
					"500": map[string]any{"description": "Failed to persist settings"},
				},
			},
		},
		"/api/admin/webhook/test": map[string]any{
			"post": map[string]any{
				"summary":     "Send a test webhook message",
				"description": "Sends one message to the given url and format; a blank url uses the stored one (original_index for a routed webhook). Requires admin session.",
				"security":    adminSecurity,
				"responses": map[string]any{
					"200": map[string]any{"description": "Outcome: delivered, and the service's status when it responded (status is omitted when unreachable)"},
					"400": map[string]any{"description": "Invalid webhook"},
					"401": map[string]any{"description": "Unauthorized"},
					"403": map[string]any{"description": "CSRF validation failed"},
					"500": map[string]any{"description": "Internal server error"},
				},
			},
		},
		"/api/admin/vault/{id}": map[string]any{
			"delete": map[string]any{
				"summary":     "Remove Vault instance",
				"description": "Removes a configured Vault instance. Requires admin session.",
				"security":    adminSecurity,
				"parameters":  idParam("Vault instance identifier."),
				"responses": map[string]any{
					"204": map[string]any{"description": "No Content"},
					"400": map[string]any{"description": "Invalid Vault ID"},
					"401": map[string]any{"description": "Unauthorized"},
					"403": map[string]any{"description": "CSRF validation failed"},
					"404": map[string]any{"description": "Vault instance not found"},
					"500": map[string]any{"description": "Failed to persist settings"},
				},
			},
		},
		"/api/cache/invalidate": map[string]any{
			"post": map[string]any{
				"summary":     "Invalidate cache",
				"description": "Requires admin session.",
				"security":    adminSecurity,
				"responses": map[string]any{
					"204": map[string]any{"description": "Invalidated"},
					"401": map[string]any{"description": "Unauthorized"},
					"403": map[string]any{"description": "CSRF validation failed"},
					"503": map[string]any{"description": "No cache client"},
				},
			},
		},
	}
}
