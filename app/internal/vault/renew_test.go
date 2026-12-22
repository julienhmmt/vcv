package vault

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"vcv/internal/config"
)

// newRenewServer serves lookup-self with the given token data and counts
// renewals, answering them with renewStatus.
func newRenewServer(t *testing.T, tokenData map[string]any, renewStatus int) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var renewals atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/auth/token/lookup-self":
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": tokenData})
		case "/v1/auth/token/renew-self":
			renewals.Add(1)
			writeVaultTestJSON(w, renewStatus, map[string]any{"auth": map[string]any{"client_token": "token", "lease_duration": 7200, "renewable": true}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return server, &renewals
}

func newRenewClient(t *testing.T, addr string) *realClient {
	t.Helper()
	client, err := NewClientFromConfig(config.VaultConfig{Addr: addr, PKIMounts: []string{"pki"}, ReadToken: "token"})
	require.NoError(t, err)
	t.Cleanup(client.Shutdown)
	real, ok := client.(*realClient)
	require.True(t, ok)
	return real
}

func TestRenewToken(t *testing.T) {
	tests := []struct {
		name         string
		token        map[string]any
		renewStatus  int
		wantRenewals int32
		wantWait     time.Duration
		wantErr      bool
	}{
		{name: "fresh periodic token is left alone", token: map[string]any{"renewable": true, "ttl": 7000, "period": 7200, "creation_ttl": 7200}, renewStatus: http.StatusOK, wantWait: 1750 * time.Second},
		{name: "periodic token past half its period is renewed", token: map[string]any{"renewable": true, "ttl": 3000, "period": 7200, "creation_ttl": 7200}, renewStatus: http.StatusOK, wantRenewals: 1, wantWait: 1800 * time.Second},
		{name: "token without period uses its creation ttl", token: map[string]any{"renewable": true, "ttl": 3000, "creation_ttl": 7200}, renewStatus: http.StatusOK, wantRenewals: 1, wantWait: 1800 * time.Second},
		{name: "root token never expires", token: map[string]any{"renewable": false, "ttl": 0, "creation_ttl": 0}, renewStatus: http.StatusOK, wantWait: renewMaxWait},
		{name: "non-renewable token is not renewed", token: map[string]any{"renewable": false, "ttl": 10, "creation_ttl": 7200}, renewStatus: http.StatusOK, wantWait: renewMaxWait},
		{name: "refused renewal is reported", token: map[string]any{"renewable": true, "ttl": 10, "period": 7200}, renewStatus: http.StatusForbidden, wantRenewals: 1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, renewals := newRenewServer(t, tt.token, tt.renewStatus)
			wait, err := newRenewClient(t, server.URL).renewToken(context.Background())
			assert.Equal(t, tt.wantRenewals, renewals.Load())
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantWait, wait)
		})
	}
}

func TestNextRenewCheck(t *testing.T) {
	assert.Equal(t, renewMinWait, nextRenewCheck(time.Second))
	assert.Equal(t, 15*time.Minute, nextRenewCheck(time.Hour))
	assert.Equal(t, renewMaxWait, nextRenewCheck(768*time.Hour))
}

func TestStartTokenRenewal_SkipsDisabledVaults(t *testing.T) {
	token := map[string]any{"renewable": true, "ttl": 10, "period": 7200}
	enabledServer, enabledRenewals := newRenewServer(t, token, http.StatusOK)
	disabledServer, disabledRenewals := newRenewServer(t, token, http.StatusOK)
	off := false
	registry := NewRegistry([]config.VaultInstance{{ID: "on"}, {ID: "off", Enabled: &off}})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	StartTokenRenewal(ctx, map[string]Client{
		"on":   newRenewClient(t, enabledServer.URL),
		"off":  newRenewClient(t, disabledServer.URL),
		"none": NewDisabledClient(),
	}, registry)

	require.Eventually(t, func() bool { return enabledRenewals.Load() == 1 }, 5*time.Second, 10*time.Millisecond)
	assert.Zero(t, disabledRenewals.Load())
}
