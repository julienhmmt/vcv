package vault

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"vcv/internal/cache"
	"vcv/internal/certs"
	"vcv/internal/config"
	"vcv/internal/logger"

	"github.com/hashicorp/vault/api"
)

type vaultTestServerState struct {
	certificatePEM string
}

// writeVaultTestJSON writes a JSON response with the given status.
func writeVaultTestJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// isVaultListRequest reports whether the request is a Vault LIST of path.
func isVaultListRequest(r *http.Request, path string) bool {
	if r.URL.Path != path {
		return false
	}
	return r.Method == "LIST" || (r.Method == http.MethodGet && r.URL.Query().Get("list") == "true")
}

// newVaultHTTPHandler returns a minimal Vault PKI handler serving the given
// certificate PEM for the listed serials and a cert list with the given keys.
func newVaultHTTPHandler(certificatePEM string, listKeys []string, serials []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/sys/health":
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"initialized": true, "sealed": false})
		case r.URL.Path == "/v1/auth/token/lookup-self":
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": "token"}})
		case isVaultListRequest(r, "/v1/pki/certs"):
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"keys": listKeys}})
		case isVaultListRequest(r, "/v1/pki/certs/revoked"):
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"keys": []string{"bb"}}})
		case r.Method == http.MethodGet && slices.Contains(serials, strings.TrimPrefix(r.URL.Path, "/v1/pki/cert/")):
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"certificate": certificatePEM}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

func newVaultTestCertificatePEM(t *testing.T) string {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}
	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		t.Fatalf("failed to generate serial: %v", err)
	}
	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName: "test.example.com",
		},
		NotBefore: time.Now().Add(-1 * time.Hour),
		NotAfter:  time.Now().Add(24 * time.Hour),
		DNSNames:  []string{"test.example.com"},
		ExtKeyUsage: []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
		},
	}
	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		t.Fatalf("failed to create certificate: %v", err)
	}
	block := pem.Block{Type: "CERTIFICATE", Bytes: derBytes}
	return string(pem.EncodeToMemory(&block))
}

func newVaultTestServer(state vaultTestServerState) *httptest.Server {
	return httptest.NewServer(newVaultHTTPHandler(state.certificatePEM, []string{"aa", "bb"}, []string{"aa", "bb", "ca"}))
}

func newRealClientForTest(t *testing.T, serverURL string, mounts []string) *realClient {
	clientConfig := api.DefaultConfig()
	clientConfig.Address = serverURL
	apiClient, err := api.NewClient(clientConfig)
	if err != nil {
		t.Fatalf("failed to create api client: %v", err)
	}
	apiClient.SetToken("token")
	return &realClient{client: apiClient, mounts: mounts, addr: serverURL, cache: cache.New(5 * time.Minute), stopChan: make(chan struct{})}
}

// assertClientCreation runs NewClientFromConfig and asserts the expected outcome.
func assertClientCreation(t *testing.T, cfg config.VaultConfig, expectError bool) {
	t.Helper()
	client, err := NewClientFromConfig(cfg)
	if expectError {
		if err == nil {
			t.Fatalf("expected error")
		}
		if client != nil {
			t.Fatalf("expected nil client")
		}
		return
	}
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if client == nil {
		t.Fatalf("expected client")
	}
}

func TestNewClientFromConfig_Validation(t *testing.T) {
	tests := []struct {
		name        string
		cfg         config.VaultConfig
		expectError bool
	}{
		{name: "no vault configured", cfg: config.VaultConfig{Addr: "", ReadToken: ""}, expectError: false},
		{name: "empty address", cfg: config.VaultConfig{Addr: "", ReadToken: "token"}, expectError: true},
		{name: "empty token", cfg: config.VaultConfig{Addr: "http://localhost:8200", ReadToken: ""}, expectError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertClientCreation(t, tt.cfg, tt.expectError)
		})
	}
}

func TestNewClientFromConfig_TLSInsecure_AllowsTLSWithoutCA(t *testing.T) {
	certificatePEM := newVaultTestCertificatePEM(t)
	server := httptest.NewTLSServer(newVaultHTTPHandler(certificatePEM, []string{"aa", "bb"}, []string{"aa", "bb"}))
	defer server.Close()
	c, err := NewClientFromConfig(config.VaultConfig{Addr: server.URL, ReadToken: "token", PKIMounts: []string{"pki"}, TLSInsecure: true})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := c.CheckConnection(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestNewClientFromConfig_TLSCACert_AllowsTLSWithCA(t *testing.T) {
	certificatePEM := newVaultTestCertificatePEM(t)
	server := httptest.NewTLSServer(newVaultHTTPHandler(certificatePEM, []string{"aa"}, []string{"aa"}))
	defer server.Close()
	serverURL, parseErr := url.Parse(server.URL)
	if parseErr != nil {
		t.Fatalf("failed to parse server url: %v", parseErr)
	}
	hostname := serverURL.Hostname()
	dir := t.TempDir()
	caPath := filepath.Join(dir, "ca.pem")
	if writeErr := os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.TLS.Certificates[0].Certificate[0]}), 0o600); writeErr != nil {
		t.Fatalf("failed to write ca cert: %v", writeErr)
	}
	c, err := NewClientFromConfig(config.VaultConfig{Addr: server.URL, ReadToken: "token", PKIMounts: []string{"pki"}, TLSCACert: caPath, TLSServerName: hostname})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := c.CheckConnection(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestNewClientFromConfig_TLSCACert_BadPathReturnsError(t *testing.T) {
	_, err := NewClientFromConfig(config.VaultConfig{Addr: "https://vault.example", ReadToken: "token", PKIMounts: []string{"pki"}, TLSCACert: "/path/does/not/exist.pem"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestNewClientFromConfig_TLSCACertBase64_AllowsTLSWithCA(t *testing.T) {
	certificatePEM := newVaultTestCertificatePEM(t)
	server := httptest.NewTLSServer(newVaultHTTPHandler(certificatePEM, []string{"aa"}, []string{"aa"}))
	defer server.Close()
	serverURL, parseErr := url.Parse(server.URL)
	if parseErr != nil {
		t.Fatalf("failed to parse server url: %v", parseErr)
	}
	hostname := serverURL.Hostname()
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.TLS.Certificates[0].Certificate[0]})
	encoded := base64.RawStdEncoding.EncodeToString(pemBytes)
	c, err := NewClientFromConfig(config.VaultConfig{Addr: server.URL, ReadToken: "token", PKIMounts: []string{"pki"}, TLSCACertBase64: encoded, TLSServerName: hostname})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := c.CheckConnection(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestNewClientFromConfig_TLSCACertBase64_InvalidBase64ReturnsError(t *testing.T) {
	_, err := NewClientFromConfig(config.VaultConfig{Addr: "https://vault.example", ReadToken: "token", PKIMounts: []string{"pki"}, TLSCACertBase64: "not base64"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

// assertParseMountAndSerial asserts the parse outcome for one test case.
func assertParseMountAndSerial(t *testing.T, client *realClient, value string, expectedMnt string, expectedSer string, expectErr bool) {
	t.Helper()
	mount, serial, err := client.parseMountAndSerial(value)
	if expectErr {
		if err == nil {
			t.Fatalf("expected error")
		}
		return
	}
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mount != expectedMnt {
		t.Fatalf("expected mount %q, got %q", expectedMnt, mount)
	}
	if serial != expectedSer {
		t.Fatalf("expected serial %q, got %q", expectedSer, serial)
	}
}

func TestParseMountAndSerial(t *testing.T) {
	client := &realClient{mounts: []string{"pki", "pki_dev"}}
	tests := []struct {
		name        string
		value       string
		expectedMnt string
		expectedSer string
		expectErr   bool
	}{
		{name: "prefixed configured mount", value: "pki:aa", expectedMnt: "pki", expectedSer: "aa", expectErr: false},
		{name: "prefixed unconfigured mount", value: "unknown:aa", expectErr: true},
		{name: "legacy no prefix", value: "aa", expectedMnt: "pki", expectedSer: "aa", expectErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertParseMountAndSerial(t, client, tt.value, tt.expectedMnt, tt.expectedSer, tt.expectErr)
		})
	}
	clientNoMounts := &realClient{mounts: []string{}}
	_, _, err := clientNoMounts.parseMountAndSerial("aa")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestCheckConnection(t *testing.T) {
	certificatePEM := newVaultTestCertificatePEM(t)
	server := newVaultTestServer(vaultTestServerState{certificatePEM: certificatePEM})
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	err := client.CheckConnection(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestRealClient_ListCertificates_And_Details(t *testing.T) {
	certificatePEM := newVaultTestCertificatePEM(t)
	server := newVaultTestServer(vaultTestServerState{certificatePEM: certificatePEM})
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	ctx := context.Background()
	certificates, err := client.ListCertificates(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(certificates) != 2 {
		t.Fatalf("expected 2 certificates, got %d", len(certificates))
	}
	if certificates[0].CertType != "machine" {
		t.Fatalf("expected machine certificate type, got %q", certificates[0].CertType)
	}
	details, err := client.GetCertificateDetails(ctx, "pki:aa")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if details.SerialNumber != "aa" {
		t.Fatalf("expected serial %q, got %q", "aa", details.SerialNumber)
	}
	if details.CertType != "machine" {
		t.Fatalf("expected machine certificate type, got %q", details.CertType)
	}
	if details.PEM == "" {
		t.Fatalf("expected pem")
	}
	pemResponse, err := client.GetCertificatePEM(ctx, "pki:bb")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if pemResponse.SerialNumber != "bb" {
		t.Fatalf("expected serial %q, got %q", "bb", pemResponse.SerialNumber)
	}
	if pemResponse.PEM == "" {
		t.Fatalf("expected pem")
	}
	client.InvalidateCache()
	client.Shutdown()
}

func TestRealClient_ListCertificates_CacheHit(t *testing.T) {
	certificatePEM := newVaultTestCertificatePEM(t)
	var requestCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)
		newVaultHTTPHandler(certificatePEM, []string{"aa", "bb"}, []string{"aa", "bb"}).ServeHTTP(w, r)
	}))
	defer server.Close()

	client := newRealClientForTest(t, server.URL, []string{"pki"})
	ctx := context.Background()

	first, err := client.ListCertificates(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(first) != 2 {
		t.Fatalf("expected 2 certificates, got %d", len(first))
	}
	countAfterFirst := requestCount.Load()
	if countAfterFirst == 0 {
		t.Fatalf("expected the first call to reach the vault server")
	}

	second, err := client.ListCertificates(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(second) != len(first) {
		t.Fatalf("expected cached result length %d, got %d", len(first), len(second))
	}
	if got := requestCount.Load(); got != countAfterFirst {
		t.Fatalf("expected second ListCertificates call to be served from cache with no new vault requests, got %d additional requests", got-countAfterFirst)
	}
}

func TestRealClient_GetIntermediateCA(t *testing.T) {
	certificatePEM := newVaultTestCertificatePEM(t)
	server := newVaultTestServer(vaultTestServerState{certificatePEM: certificatePEM})
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	ctx := context.Background()
	caDetails, err := client.GetIntermediateCA(ctx, "pki")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if caDetails.CommonName != "test.example.com" {
		t.Fatalf("expected common name %q, got %q", "test.example.com", caDetails.CommonName)
	}
	if caDetails.PEM == "" {
		t.Fatalf("expected pem")
	}
	// Cache hit
	caDetails2, err := client.GetIntermediateCA(ctx, "pki")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if caDetails2.CommonName != "test.example.com" {
		t.Fatalf("expected cached common name %q, got %q", "test.example.com", caDetails2.CommonName)
	}
}

func TestRealClient_GetIntermediateCA_UnconfiguredMount(t *testing.T) {
	certificatePEM := newVaultTestCertificatePEM(t)
	server := newVaultTestServer(vaultTestServerState{certificatePEM: certificatePEM})
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	_, err := client.GetIntermediateCA(context.Background(), "other")
	if err == nil {
		t.Fatalf("expected error for unconfigured mount")
	}
}

func TestRealClient_GetIntermediateCA_BadResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/v1/pki/ca/pem" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"ca_chain": []string{"not a pem"}}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	_, err := client.GetIntermediateCA(context.Background(), "pki")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestCheckConnection_NotInitialized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/sys/health" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"initialized": false, "sealed": false})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	err := client.CheckConnection(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestCheckConnection_Sealed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/sys/health" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"initialized": true, "sealed": true})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	err := client.CheckConnection(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestListCertificatesFromMount_KeysWrongType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if (r.Method == "LIST" || (r.Method == http.MethodGet && r.URL.Query().Get("list") == "true")) && r.URL.Path == "/v1/pki/certs" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"keys": "nope"}})
			return
		}
		if r.URL.Path == "/v1/sys/health" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"initialized": true, "sealed": false})
			return
		}
		if r.URL.Path == "/v1/auth/token/lookup-self" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "token"}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	_, _, err := client.listCertificatesFromMount(context.Background(), "pki")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestReadCertificateFromMount_MissingCertificateField(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == "/v1/pki/cert/aa" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	_, err := client.readCertificateFromMount(context.Background(), "pki", "aa")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestReadCertificateFromMount_InvalidPEM(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == "/v1/pki/cert/aa" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"certificate": "not a pem"}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	_, err := client.readCertificateFromMount(context.Background(), "pki", "aa")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestGetCertificateDetails_CacheHit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	cacheKey := "v2:details_pki:aa"
	client.cache.Set(cacheKey, certs.DetailedCertificate{Certificate: certs.Certificate{SerialNumber: "aa"}})
	result, err := client.GetCertificateDetails(context.Background(), "pki:aa")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.SerialNumber != "aa" {
		t.Fatalf("expected cached details")
	}
}

func TestRealClient_CacheSize(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	if client.CacheSize() != 0 {
		t.Fatalf("expected cache size 0")
	}
	client.cache.Set("k1", "v1")
	client.cache.Set("k2", "v2")
	if client.CacheSize() != 2 {
		t.Fatalf("expected cache size 2")
	}
}

// assertLogContains asserts that the captured log output contains every
// expected substring.
func assertLogContains(t *testing.T, buf *bytes.Buffer, expected []string) {
	t.Helper()
	output := buf.String()
	for _, want := range expected {
		if !strings.Contains(output, want) {
			t.Errorf("Expected %q in log, got: %s", want, output)
		}
	}
}

// TestRealClient_Logging tests that logging works correctly for vault operations
func TestRealClient_Logging(t *testing.T) {
	// Setup logger to capture output
	logger.Init("debug")
	var buf bytes.Buffer
	logger.SetOutput(&buf)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/sys/health":
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"initialized": true, "sealed": false, "version": "1.12.0"})
		case "/v1/auth/token/lookup-self":
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": "token"}})
		case "/v1/pki/certs":
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string][]string{"keys": {"01"}}})
		case "/v1/pki/cert/01":
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]string{"certificate": newVaultTestCertificatePEM(t)}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := newRealClientForTest(t, server.URL, []string{"pki"})

	// Test CheckConnection logging
	buf.Reset()
	err := client.CheckConnection(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertLogContains(t, &buf, []string{"checking vault connection", "vault connection successful"})

	// Test ListCertificates logging
	buf.Reset()
	_, err = client.ListCertificates(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertLogContains(t, &buf, []string{
		"listing certificates from vault mounts",
		"listing certificates from mount",
		"successfully listed certificates from mount",
		"completed certificate listing and cached result",
	})

	// Test GetCertificateDetails logging
	buf.Reset()
	_, err = client.GetCertificateDetails(context.Background(), "01")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertLogContains(t, &buf, []string{"getting certificate details", "successfully retrieved and cached certificate details"})

	// Test InvalidateCache logging
	buf.Reset()
	client.InvalidateCache()
	assertLogContains(t, &buf, []string{"invalidating vault client cache", "cache invalidated successfully"})
}

// TestRealClient_LoggingErrors tests that error logging works correctly
func TestRealClient_LoggingErrors(t *testing.T) {
	// Setup logger to capture output
	logger.Init("debug")
	var buf bytes.Buffer
	logger.SetOutput(&buf)

	// Create a server that returns errors
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/sys/health":
			w.WriteHeader(http.StatusInternalServerError)
		case "/v1/pki/certs":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := newRealClientForTest(t, server.URL, []string{"pki"})

	// Test CheckConnection error logging
	buf.Reset()
	err := client.CheckConnection(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}

	output := buf.String()
	if !strings.Contains(output, "vault health check failed") {
		t.Errorf("Expected health check error log, got: %s", output)
	}

	// Test ListCertificates error logging
	buf.Reset()
	_, err = client.ListCertificates(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}

	output = buf.String()
	if !strings.Contains(output, "failed to list certificates from mount") {
		t.Errorf("Expected mount listing error log, got: %s", output)
	}
}

func TestListCertificatesFromMount_FetchesConcurrentlyWithinBound(t *testing.T) {
	certificatePEM := newVaultTestCertificatePEM(t)
	const serialCount = 20
	keys := make([]any, 0, serialCount)
	for i := 0; i < serialCount; i++ {
		keys = append(keys, fmt.Sprintf("%02x", i))
	}
	var inFlight atomic.Int32
	var maxInFlight atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case isVaultListRequest(r, "/v1/pki/certs"):
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"keys": keys}})
		case isVaultListRequest(r, "/v1/pki/certs/revoked"):
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"keys": []string{}}})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/pki/cert/"):
			current := inFlight.Add(1)
			for {
				observed := maxInFlight.Load()
				if current <= observed || maxInFlight.CompareAndSwap(observed, current) {
					break
				}
			}
			time.Sleep(50 * time.Millisecond)
			inFlight.Add(-1)
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"certificate": certificatePEM}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})
	certificates, _, err := client.listCertificatesFromMount(context.Background(), "pki")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(certificates) != serialCount {
		t.Fatalf("expected %d certificates, got %d", serialCount, len(certificates))
	}
	if max := maxInFlight.Load(); max < 2 {
		t.Fatalf("expected concurrent certificate fetches, max in-flight was %d", max)
	} else if max > certFetchConcurrency {
		t.Fatalf("expected at most %d concurrent fetches, got %d", certFetchConcurrency, max)
	}
}

func TestRealClient_ListCertificates_PartialResultNotCached(t *testing.T) {
	// Concurrent skip warnings: earlier tests leave a non thread-safe buffer as output.
	logger.SetOutput(io.Discard)
	certificatePEM := newVaultTestCertificatePEM(t)
	var listCount atomic.Int32
	// "bb" is listed but unreadable, so the inventory is incomplete.
	handler := newVaultHTTPHandler(certificatePEM, []string{"aa", "bb"}, []string{"aa"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isVaultListRequest(r, "/v1/pki/certs") {
			listCount.Add(1)
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})

	for i := 0; i < 2; i++ {
		certificates, err := client.ListCertificates(context.Background())
		if err != nil {
			t.Fatalf("call %d: expected no error, got %v", i, err)
		}
		if len(certificates) != 1 {
			t.Fatalf("call %d: expected 1 readable certificate, got %d", i, len(certificates))
		}
	}
	if got := listCount.Load(); got != 2 {
		t.Fatalf("expected partial result to bypass cache (2 vault listings), got %d", got)
	}
}

func TestRealClient_ListCertificates_ConcurrentColdCallsShareOneListing(t *testing.T) {
	logger.SetOutput(io.Discard)
	certificatePEM := newVaultTestCertificatePEM(t)
	var listCount atomic.Int32
	handler := newVaultHTTPHandler(certificatePEM, []string{"aa", "bb"}, []string{"aa", "bb"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isVaultListRequest(r, "/v1/pki/certs") {
			listCount.Add(1)
			// Hold the listing open so every concurrent caller joins it.
			time.Sleep(150 * time.Millisecond)
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})

	const callers = 10
	start := make(chan struct{})
	results := make(chan int, callers)
	errs := make(chan error, callers)
	for i := 0; i < callers; i++ {
		go func() {
			<-start
			certificates, err := client.ListCertificates(context.Background())
			errs <- err
			results <- len(certificates)
		}()
	}
	close(start)
	for i := 0; i < callers; i++ {
		if err := <-errs; err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if n := <-results; n != 2 {
			t.Fatalf("expected 2 certificates, got %d", n)
		}
	}
	if got := listCount.Load(); got != 1 {
		t.Fatalf("expected one shared vault listing, got %d", got)
	}
	if size := client.CacheSize(); size != 1 {
		t.Fatalf("expected the shared listing to fill the cache, cache size %d", size)
	}
}

func TestRealClient_ListCertificates_CancelledCallerStillFillsCache(t *testing.T) {
	// Concurrent skip warnings: earlier tests leave a non thread-safe buffer as output.
	logger.SetOutput(io.Discard)
	certificatePEM := newVaultTestCertificatePEM(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	handler := newVaultHTTPHandler(certificatePEM, []string{"aa", "bb"}, []string{"aa", "bb"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate the client going away while certificates are being read.
		if strings.HasPrefix(r.URL.Path, "/v1/pki/cert/") {
			cancel()
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})

	// The caller may observe either the cancellation or a finished listing.
	if _, err := client.ListCertificates(ctx); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("expected nil or context.Canceled, got %v", err)
	}
	// The listing runs detached from the request, so it must still fill the cache.
	// Wait for the flight to fully finish, including its logging, before returning.
	waitForListingIdle(t, client)
	if size := client.CacheSize(); size != 1 {
		t.Fatalf("expected listing to fill the cache after cancellation, cache size %d", size)
	}
}

// waitForListingIdle blocks until no certificate listing is in flight, so a
// detached listing cannot log after its test has returned.
func waitForListingIdle(t *testing.T, client *realClient) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		client.listMu.Lock()
		idle := client.inflight == nil
		client.listMu.Unlock()
		if idle {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("certificate listing still in flight after 5s")
}

// listResult is one ListCertificates outcome.
type listResult struct {
	certificates []certs.Certificate
	err          error
}

// callConcurrently runs n ListCertificates calls that start together and
// returns each caller's outcome.
func callConcurrently(client *realClient, n int) []listResult {
	start := make(chan struct{})
	results := make([]listResult, n)
	done := make(chan struct{}, n)
	for i := 0; i < n; i++ {
		go func(i int) {
			<-start
			results[i].certificates, results[i].err = client.ListCertificates(context.Background())
			done <- struct{}{}
		}(i)
	}
	close(start)
	for i := 0; i < n; i++ {
		<-done
	}
	return results
}

func TestRealClient_ListCertificates_ListingErrorReachesAllWaiters(t *testing.T) {
	logger.SetOutput(io.Discard)
	var listCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isVaultListRequest(r, "/v1/pki/certs") {
			listCount.Add(1)
			time.Sleep(150 * time.Millisecond)
			writeVaultTestJSON(w, http.StatusForbidden, map[string]any{"errors": []string{"denied"}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})

	const callers = 5
	for i, result := range callConcurrently(client, callers) {
		if result.err == nil {
			t.Fatalf("caller %d: expected the listing error, got nil", i)
		}
	}
	if got := listCount.Load(); got != 1 {
		t.Fatalf("expected one shared failing listing, got %d", got)
	}
	if size := client.CacheSize(); size != 0 {
		t.Fatalf("expected failed listing not to be cached, cache size %d", size)
	}
}

func TestRealClient_ListCertificates_UnparsableSerialStillCached(t *testing.T) {
	// Concurrent skip warnings: earlier tests leave a non thread-safe buffer as output.
	logger.SetOutput(io.Discard)
	certificatePEM := newVaultTestCertificatePEM(t)
	var requestCount atomic.Int32
	handler := newVaultHTTPHandler(certificatePEM, []string{"aa", "bb"}, []string{"aa", "bb"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)
		// "bb" is listed but its PEM is permanently unparsable.
		if r.URL.Path == "/v1/pki/cert/bb" {
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"certificate": "not a pem"}})
			return
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	client := newRealClientForTest(t, server.URL, []string{"pki"})

	first, err := client.ListCertificates(context.Background())
	if err != nil {
		t.Fatalf("first call: expected no error, got %v", err)
	}
	if len(first) != 1 {
		t.Fatalf("first call: expected 1 readable certificate, got %d", len(first))
	}
	countAfterFirst := requestCount.Load()

	second, err := client.ListCertificates(context.Background())
	if err != nil {
		t.Fatalf("second call: expected no error, got %v", err)
	}
	if len(second) != 1 {
		t.Fatalf("second call: expected 1 readable certificate, got %d", len(second))
	}
	if got := requestCount.Load(); got != countAfterFirst {
		t.Fatalf("expected second call served from cache with no vault requests, got %d additional", got-countAfterFirst)
	}
}

func TestRealClient_ListCertificates_PanickingListingReachesWaitersAndClears(t *testing.T) {
	logger.SetOutput(io.Discard)
	// A nil api client makes the listing panic on its first Vault request.
	client := &realClient{mounts: []string{"pki"}, cache: cache.New(time.Minute), stopChan: make(chan struct{})}

	for i, result := range callConcurrently(client, 3) {
		if result.err == nil {
			t.Fatalf("caller %d: expected an error from the panicking listing, got nil", i)
		}
	}
	client.listMu.Lock()
	inflight := client.inflight
	client.listMu.Unlock()
	if inflight != nil {
		t.Fatalf("expected inflight cleared after a panicking listing")
	}
}

func TestRealClient_ListCertificates_ShutdownDuringSecondMountIsAnError(t *testing.T) {
	logger.SetOutput(io.Discard)
	certificatePEM := newVaultTestCertificatePEM(t)
	firstMount := newVaultHTTPHandler(certificatePEM, []string{"aa"}, []string{"aa"})
	var client atomic.Pointer[realClient]
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/v1/pki2/") {
			firstMount.ServeHTTP(w, r)
			return
		}
		// The second mount starts after the first one listed fine: shut down now
		// and hold the request until the client aborts it.
		client.Load().Shutdown()
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	listed := newRealClientForTest(t, server.URL, []string{"pki", "pki2"})
	client.Store(listed)

	for i, result := range callConcurrently(listed, 3) {
		if result.err == nil {
			t.Fatalf("caller %d: expected an error when shut down mid-listing, got nil", i)
		}
		if result.certificates != nil {
			t.Fatalf("caller %d: expected no partial inventory, got %d certificates", i, len(result.certificates))
		}
	}
	waitForListingIdle(t, listed)
	if size := listed.CacheSize(); size != 0 {
		t.Fatalf("expected interrupted listing not to be cached, cache size %d", size)
	}
}

func TestRealClient_Shutdown_IsIdempotent(t *testing.T) {
	client := &realClient{cache: cache.New(time.Minute), stopChan: make(chan struct{})}
	client.Shutdown()
	client.Shutdown()
}

func TestListCertificatesFromMount_BoundsGoroutinesToConcurrency(t *testing.T) {
	// Concurrent skip warnings: earlier tests leave a non thread-safe buffer as output.
	logger.SetOutput(io.Discard)
	certificatePEM := newVaultTestCertificatePEM(t)
	const serialCount = 1000
	keys := make([]any, 0, serialCount)
	for i := 0; i < serialCount; i++ {
		keys = append(keys, fmt.Sprintf("%04x", i))
	}
	var inFlight atomic.Int32
	arrived := make(chan struct{}, serialCount)
	release := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case isVaultListRequest(r, "/v1/pki/certs"):
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"keys": keys}})
		case isVaultListRequest(r, "/v1/pki/certs/revoked"):
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"keys": []string{}}})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/pki/cert/"):
			inFlight.Add(1)
			arrived <- struct{}{}
			<-release
			inFlight.Add(-1)
			writeVaultTestJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"certificate": certificatePEM}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	defer unblock()
	client := newRealClientForTest(t, server.URL, []string{"pki"})

	type listResult struct {
		count int
		err   error
	}
	done := make(chan listResult, 1)
	baseline := runtime.NumGoroutine()
	go func() {
		certificates, _, err := client.listCertificatesFromMount(context.Background(), "pki")
		done <- listResult{count: len(certificates), err: err}
	}()

	for i := 0; i < certFetchConcurrency; i++ {
		select {
		case <-arrived:
		case <-time.After(10 * time.Second):
			t.Fatalf("timed out waiting for read %d to reach the server", i)
		}
	}
	time.Sleep(100 * time.Millisecond)
	if got := inFlight.Load(); got > certFetchConcurrency {
		t.Fatalf("expected at most %d in-flight reads, got %d", certFetchConcurrency, got)
	}
	if extra := runtime.NumGoroutine() - baseline; extra >= serialCount/2 {
		t.Fatalf("expected goroutines bounded by concurrency, got %d extra for %d serials", extra, serialCount)
	}
	unblock()

	result := <-done
	if result.err != nil {
		t.Fatalf("expected no error, got %v", result.err)
	}
	if result.count != serialCount {
		t.Fatalf("expected %d certificates, got %d", serialCount, result.count)
	}
}
