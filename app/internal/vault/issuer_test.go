package vault

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testCA is a certificate with its key, able to sign others.
type testCA struct {
	certificate *x509.Certificate
	key         *ecdsa.PrivateKey
	pem         string
}

// issueTest signs a certificate with parent, or self-signs it when parent is nil.
// It reuses key when given, as a renewed CA does.
func issueTest(t *testing.T, commonName string, isCA bool, parent *testCA, key *ecdsa.PrivateKey, notAfter time.Time) *testCA {
	t.Helper()
	if key == nil {
		var err error
		key, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		require.NoError(t, err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 100))
	require.NoError(t, err)
	template := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             time.Now().Add(-48 * time.Hour),
		NotAfter:              notAfter,
		IsCA:                  isCA,
		BasicConstraintsValid: true,
	}
	if isCA {
		template.KeyUsage = x509.KeyUsageCertSign
	}
	issuer, signer := template, key
	if parent != nil {
		issuer, signer = parent.certificate, parent.key
	}
	der, err := x509.CreateCertificate(rand.Reader, template, issuer, &key.PublicKey, signer)
	require.NoError(t, err)
	certificate, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	return &testCA{certificate: certificate, key: key, pem: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))}
}

// newPKIServer serves PEM bundles by path and issuer IDs by mount. Paths
// mapped to an empty string fail with a 500.
func newPKIServer(t *testing.T, bundles map[string]string, issuers map[string][]string) (*realClient, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		path := strings.TrimPrefix(r.URL.Path, "/v1/")
		if mount, isList := strings.CutSuffix(path, "/issuers"); isList && len(issuers[mount]) > 0 {
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"keys": issuers[mount]}})
			return
		}
		bundle, found := bundles[path]
		switch {
		case !found:
			writeVaultTestJSON(w, http.StatusNotFound, map[string]any{"errors": []string{}})
		case bundle == "":
			writeVaultTestJSON(w, http.StatusInternalServerError, map[string]any{"errors": []string{"boom"}})
		default:
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"certificate": bundle}})
		}
	}))
	t.Cleanup(server.Close)
	client := newRealClientForTest(t, server.URL, []string{"pki_int", "pki"})
	client.client.SetMaxRetries(0)
	return client, &requests
}

func TestGetIntermediateCA_ClimbsToTheRootAcrossMounts(t *testing.T) {
	later := time.Now().Add(time.Hour)
	root := issueTest(t, "Root", true, nil, nil, later)
	issuerA := issueTest(t, "Issuer A", true, root, nil, later)
	issuerB := issueTest(t, "Issuer B", true, root, nil, later)
	leaf := issueTest(t, "leaf", false, issuerB, nil, later)
	client, requests := newPKIServer(t, map[string]string{
		"pki_int/cert/aa":       leaf.pem,
		"pki_int/cert/ca":       issuerA.pem,
		"pki_int/issuer/a/json": issuerA.pem,
		"pki_int/issuer/b/json": issuerB.pem,
		"pki/cert/ca":           root.pem,
	}, map[string][]string{"pki_int": {"a", "b"}})
	ctx := context.Background()

	intermediate, err := client.GetIntermediateCA(ctx, "pki_int:aa")
	require.NoError(t, err)
	assert.Equal(t, "Issuer B", intermediate.CommonName, "not the mount's default issuer")
	assert.Equal(t, "intermediate", intermediate.CAType)
	assert.Equal(t, formatSerial(issuerB.certificate.SerialNumber.Bytes()), intermediate.SerialNumber)
	assert.True(t, strings.HasPrefix(intermediate.ID, "pki_int:ca-"), intermediate.ID)

	top, err := client.GetIntermediateCA(ctx, intermediate.ID)
	require.NoError(t, err)
	assert.Equal(t, "Root", top.CommonName)
	assert.Equal(t, "root", top.CAType)
	assert.True(t, strings.HasPrefix(top.ID, "pki:ca-"), top.ID)

	before := requests.Load()
	_, err = client.GetIntermediateCA(ctx, intermediate.ID)
	require.NoError(t, err)
	assert.Equal(t, before, requests.Load(), "CA certificates are cached")
}

func TestGetIntermediateCA_UsesTheChainOfTheDefaultIssuer(t *testing.T) {
	later := time.Now().Add(time.Hour)
	root := issueTest(t, "Root", true, nil, nil, later)
	issuer := issueTest(t, "Issuer", true, root, nil, later)
	client, _ := newPKIServer(t, map[string]string{"pki_int/cert/ca": issuer.pem, "pki_int/cert/ca_chain": issuer.pem + root.pem}, nil)

	top, err := client.GetIntermediateCA(context.Background(), "pki_int:"+caCandidate{certificate: issuer.certificate}.reference())
	require.NoError(t, err)
	assert.Equal(t, "Root", top.CommonName)
}

func TestGetIntermediateCA_SameNameOtherKey(t *testing.T) {
	later := time.Now().Add(time.Hour)
	oldKey := issueTest(t, "Rotated CA", true, nil, nil, later)
	newKey := issueTest(t, "Rotated CA", true, nil, nil, later)
	leaf := issueTest(t, "leaf", false, oldKey, nil, later)
	client, _ := newPKIServer(t, map[string]string{
		"pki_int/cert/aa":       leaf.pem,
		"pki_int/cert/ca":       newKey.pem,
		"pki_int/issuer/o/json": oldKey.pem,
	}, map[string][]string{"pki_int": {"o"}})

	issuer, err := client.GetIntermediateCA(context.Background(), "pki_int:aa")
	require.NoError(t, err)
	assert.Equal(t, formatSerial(oldKey.certificate.SerialNumber.Bytes()), issuer.SerialNumber)
}

func TestGetIntermediateCA_PrefersTheValidCertificateOfARenewedCA(t *testing.T) {
	expired := issueTest(t, "CA", true, nil, nil, time.Now().Add(-time.Hour))
	renewed := issueTest(t, "CA", true, nil, expired.key, time.Now().Add(time.Hour))
	leaf := issueTest(t, "leaf", false, expired, nil, time.Now().Add(time.Hour))
	bundles := map[string]string{"pki_int/cert/aa": leaf.pem, "pki_int/cert/ca": expired.pem}

	client, _ := newPKIServer(t, bundles, nil)
	issuer, err := client.GetIntermediateCA(context.Background(), "pki_int:aa")
	require.NoError(t, err)
	assert.Equal(t, formatSerial(expired.certificate.SerialNumber.Bytes()), issuer.SerialNumber, "an expired issuer is still the issuer")

	bundles["pki_int/cert/ca_chain"] = expired.pem + renewed.pem
	client, _ = newPKIServer(t, bundles, nil)
	issuer, err = client.GetIntermediateCA(context.Background(), "pki_int:aa")
	require.NoError(t, err)
	assert.Equal(t, formatSerial(renewed.certificate.SerialNumber.Bytes()), issuer.SerialNumber)
}

func TestGetIntermediateCA_Errors(t *testing.T) {
	later := time.Now().Add(time.Hour)
	external := issueTest(t, "External CA", true, nil, nil, later)
	leaf := issueTest(t, "leaf", false, external, nil, later)
	other := issueTest(t, "Other CA", true, nil, nil, later)
	tests := []struct {
		name         string
		bundles      map[string]string
		id           string
		wantNotFound bool
	}{
		{name: "issuer outside Vault", id: "pki_int:aa", bundles: map[string]string{"pki_int/cert/aa": leaf.pem, "pki_int/cert/ca": other.pem}, wantNotFound: true},
		{name: "failed read is not a missing issuer", id: "pki_int:aa", bundles: map[string]string{"pki_int/cert/aa": leaf.pem, "pki_int/cert/ca": ""}},
		{name: "unknown certificate", id: "pki_int:bb", bundles: map[string]string{}},
		{name: "mount not configured", id: "other:aa", bundles: map[string]string{}},
		{name: "unsafe serial", id: "pki_int:../sys", bundles: map[string]string{}},
		{name: "unknown CA", id: "pki_int:ca-" + strings.Repeat("0", 64), bundles: map[string]string{"pki_int/cert/ca": other.pem}, wantNotFound: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newPKIServer(t, tt.bundles, nil)
			_, err := client.GetIntermediateCA(context.Background(), tt.id)
			require.Error(t, err)
			if tt.wantNotFound {
				assert.ErrorIs(t, err, ErrIssuerNotFound)
			} else {
				assert.NotErrorIs(t, err, ErrIssuerNotFound)
			}
		})
	}
}
