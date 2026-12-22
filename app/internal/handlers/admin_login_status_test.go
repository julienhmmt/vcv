package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdminLogin_RateLimitedReturns429(t *testing.T) {
	r, _, _, _ := setupAdminAPIRouter(t)
	login := func() int {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(`{"username":"admin","password":"wrong"}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}
	for range 5 {
		assert.Equal(t, http.StatusUnauthorized, login())
	}
	assert.Equal(t, http.StatusTooManyRequests, login())
}
