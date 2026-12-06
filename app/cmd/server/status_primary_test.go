package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"vcv/internal/config"
	"vcv/internal/vault"
)

func TestNewStatusHandler_PrimaryInVaultsCheckedOnce(t *testing.T) {
	cfg := config.Config{Vaults: []config.VaultInstance{{ID: "v1", DisplayName: "Vault 1"}}}
	primary := &vault.MockClient{}
	primary.On("CheckConnection", mock.Anything).Return(nil)
	statusClients := map[string]vault.Client{"v1": primary}
	h := newStatusHandler(cfg, primary, statusClients, false)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	var payload statusResponse
	assert.NoError(t, json.NewDecoder(rec.Body).Decode(&payload))
	assert.True(t, payload.VaultConnected)
	assert.Equal(t, "", payload.VaultError)
	assert.Len(t, payload.Vaults, 1)
	assert.True(t, payload.Vaults[0].Connected)
	primary.AssertNumberOfCalls(t, "CheckConnection", 1)
}

func TestNewStatusHandler_PrimaryInVaultsFailureCheckedOnce(t *testing.T) {
	cfg := config.Config{Vaults: []config.VaultInstance{{ID: "v1", DisplayName: "Vault 1"}}}
	primary := &vault.MockClient{}
	primary.On("CheckConnection", mock.Anything).Return(errors.New("primary down"))
	statusClients := map[string]vault.Client{"v1": primary}
	h := newStatusHandler(cfg, primary, statusClients, false)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	var payload statusResponse
	assert.NoError(t, json.NewDecoder(rec.Body).Decode(&payload))
	assert.False(t, payload.VaultConnected)
	assert.Equal(t, "vault unavailable", payload.VaultError)
	assert.Len(t, payload.Vaults, 1)
	assert.Equal(t, "vault unavailable", payload.Vaults[0].Error)
	primary.AssertNumberOfCalls(t, "CheckConnection", 1)
}
