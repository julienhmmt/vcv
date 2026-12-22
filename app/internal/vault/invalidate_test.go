package vault

import (
	"context"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"vcv/internal/logger"
)

// A listing that was already running when the cache is invalidated may predate
// the change the user wants to see: it must neither fill the cache nor be
// handed to the callers that come after the invalidation.
func TestInvalidateCache_DropsRunningListing(t *testing.T) {
	logger.SetOutput(io.Discard)
	certificatePEM := newVaultTestCertificatePEM(t)
	before := newVaultHTTPHandler(certificatePEM, []string{"aa"}, []string{"aa"})
	after := newVaultHTTPHandler(certificatePEM, []string{"aa", "cc"}, []string{"aa", "cc"})
	reached, release := make(chan struct{}), make(chan struct{})
	var listings atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isVaultListRequest(r, "/v1/pki/certs") {
			after(w, r)
			return
		}
		if listings.Add(1) == 1 {
			close(reached)
			<-release
			before(w, r)
			return
		}
		after(w, r)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})

	first := make(chan listResult, 1)
	go func() {
		certificates, err := client.ListCertificates(context.Background())
		first <- listResult{certificates: certificates, err: err}
	}()
	<-reached
	client.InvalidateCache()

	fresh, err := client.ListCertificates(context.Background())
	require.NoError(t, err)
	assert.Len(t, fresh, 2)

	close(release)
	stale := <-first
	require.NoError(t, stale.err)
	assert.Len(t, stale.certificates, 1)

	cached, err := client.ListCertificates(context.Background())
	require.NoError(t, err)
	assert.Len(t, cached, 2, "the outdated listing must not overwrite the cache")
	assert.Equal(t, int32(2), listings.Load())
}

func TestBuildSANs_AllKinds(t *testing.T) {
	spiffe, err := url.Parse("spiffe://example.org/ns/prod/sa/api")
	require.NoError(t, err)
	sans := buildSANs(&x509.Certificate{
		DNSNames:       []string{"api.example.org"},
		IPAddresses:    []net.IP{net.ParseIP("10.0.0.1")},
		EmailAddresses: []string{"ops@example.org"},
		URIs:           []*url.URL{spiffe},
	})
	assert.Equal(t, "api.example.org 10.0.0.1 ops@example.org spiffe://example.org/ns/prod/sa/api", strings.Join(sans, " "))
}
