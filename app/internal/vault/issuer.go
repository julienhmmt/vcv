package vault

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"vcv/internal/certs"
	"vcv/internal/logger"

	"github.com/hashicorp/vault/api"
)

// ErrIssuerNotFound means no configured mount holds the certificate's issuer,
// typically because it was signed by a CA that lives outside Vault.
var ErrIssuerNotFound = errors.New("issuer certificate not found")

// caReference is the part after the mount in the ID of a CA returned by
// GetIntermediateCA. A mount can hold several issuers, so the SHA-256
// fingerprint tells them apart. It never reaches a Vault path.
var caReference = regexp.MustCompile(`^ca-[0-9a-f]{64}$`)

// caCandidate is a CA certificate held by a mount.
type caCandidate struct {
	mount       string
	certificate *x509.Certificate
	pem         string
}

func (candidate caCandidate) reference() string {
	fingerprint := sha256.Sum256(candidate.certificate.Raw)
	return "ca-" + hex.EncodeToString(fingerprint[:])
}

// caSource reads CA certificates of one mount.
type caSource struct {
	name string
	read func(ctx context.Context, mount string) ([]caCandidate, error)
}

// caSources go from the cheapest to the most complete. The default issuer and
// its chain cover most mounts, so the issuers are only listed when needed.
func (c *realClient) caSources() []caSource {
	return []caSource{
		{name: "default", read: c.readDefaultCA},
		{name: "issuers", read: c.readIssuers},
	}
}

// GetIntermediateCA returns the CA that signed the given certificate. The ID is
// either "mount:serial" or the ID of a CA returned by a previous call, which
// lets callers climb the chain up to the root.
func (c *realClient) GetIntermediateCA(ctx context.Context, certificateID string) (certs.DetailedCertificate, error) {
	mount, reference, err := c.parseMountAndSerial(certificateID)
	if err != nil {
		return certs.DetailedCertificate{}, err
	}
	child, err := c.loadChild(ctx, mount, reference)
	if err != nil {
		return certs.DetailedCertificate{}, err
	}
	now := time.Now()
	issuer, err := c.findCA(ctx, mount, func(candidate caCandidate) matchLevel {
		switch {
		case !issued(candidate.certificate, child):
			return noMatch
		case now.After(candidate.certificate.NotAfter):
			// A renewed CA keeps its key: prefer the certificate still valid.
			return fallbackMatch
		default:
			return fullMatch
		}
	})
	if err != nil {
		return certs.DetailedCertificate{}, fmt.Errorf("issuer of %s: %w", certificateID, err)
	}
	return issuer.details(), nil
}

// loadChild returns the certificate whose issuer is wanted.
func (c *realClient) loadChild(ctx context.Context, mount, reference string) (*x509.Certificate, error) {
	if caReference.MatchString(reference) {
		candidate, err := c.findCA(ctx, mount, func(candidate caCandidate) matchLevel {
			if candidate.reference() == reference {
				return fullMatch
			}
			return noMatch
		})
		if err != nil {
			return nil, err
		}
		return candidate.certificate, nil
	}
	certificatePEM, err := c.fetchCertificatePEM(ctx, mount, reference)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode([]byte(certificatePEM))
	return x509.ParseCertificate(block.Bytes)
}

type matchLevel int

const (
	noMatch matchLevel = iota
	fallbackMatch
	fullMatch
)

// findCA looks for a CA in the given mount, then in the other mounts of this
// vault: a root often lives in its own mount. A source that fails does not hide
// a match found elsewhere, but it is reported when nothing matches.
func (c *realClient) findCA(ctx context.Context, mount string, match func(caCandidate) matchLevel) (caCandidate, error) {
	mounts := []string{mount}
	for _, other := range c.mounts {
		if other != mount {
			mounts = append(mounts, other)
		}
	}
	var fallback *caCandidate
	var readErr error
	for _, currentMount := range mounts {
		for _, source := range c.caSources() {
			candidates, err := c.cachedCandidates(ctx, currentMount, source)
			if err != nil {
				logger.Get().Warn().
					Str("vault_addr", c.addr).
					Str("mount", currentMount).
					Str("source", source.name).
					Err(err).
					Msg("failed to read CA certificates from mount")
				readErr = err
			}
			for _, candidate := range candidates {
				switch match(candidate) {
				case fullMatch:
					return candidate, nil
				case fallbackMatch:
					if fallback == nil {
						fallback = &candidate
					}
				}
			}
		}
	}
	if fallback != nil {
		return *fallback, nil
	}
	if readErr != nil {
		return caCandidate{}, readErr
	}
	return caCandidate{}, ErrIssuerNotFound
}

// cachedCandidates caches complete reads only.
func (c *realClient) cachedCandidates(ctx context.Context, mount string, source caSource) ([]caCandidate, error) {
	cacheKey := fmt.Sprintf("%s:ca_%s_%s", cacheVersion, source.name, mount)
	if cached, found := c.cache.Get(cacheKey); found {
		if candidates, ok := cached.([]caCandidate); ok {
			return candidates, nil
		}
	}
	generation := c.cacheGeneration()
	candidates, err := source.read(ctx, mount)
	if err != nil {
		return candidates, err
	}
	c.cacheSet(generation, cacheKey, candidates)
	return candidates, nil
}

// readDefaultCA reads the mount's default issuer and its chain. The <mount>/ca
// endpoint returns raw DER, which Logical() cannot read.
func (c *realClient) readDefaultCA(ctx context.Context, mount string) ([]caCandidate, error) {
	var candidates []caCandidate
	for _, name := range []string{"ca", "ca_chain"} {
		data, err := c.readOptional(ctx, fmt.Sprintf("%s/cert/%s", mount, name))
		if err != nil {
			return candidates, err
		}
		bundle, _ := data["certificate"].(string)
		candidates = append(candidates, parseCABundle(mount, bundle)...)
	}
	return candidates, nil
}

// readIssuers reads every issuer of the mount (Vault 1.11+ and OpenBao).
func (c *realClient) readIssuers(ctx context.Context, mount string) ([]caCandidate, error) {
	secret, err := c.client.Logical().ListWithContext(ctx, mount+"/issuers")
	if err != nil {
		if isMissing(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to list issuers of mount %s: %w", mount, err)
	}
	if secret == nil {
		return nil, nil
	}
	keys, _ := secret.Data["keys"].([]any)
	var candidates []caCandidate
	for _, key := range keys {
		issuerID, ok := key.(string)
		if !ok || issuerID == "" {
			continue
		}
		data, err := c.readOptional(ctx, fmt.Sprintf("%s/issuer/%s/json", mount, url.PathEscape(issuerID)))
		if err != nil {
			return candidates, err
		}
		bundle, _ := data["certificate"].(string)
		candidates = append(candidates, parseCABundle(mount, bundle)...)
	}
	return candidates, nil
}

// readOptional reads a path that older servers, narrow policies or empty mounts
// may not serve. It returns nil data in that case.
func (c *realClient) readOptional(ctx context.Context, path string) (map[string]any, error) {
	secret, err := c.client.Logical().ReadWithContext(ctx, path)
	if err != nil {
		if isMissing(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read %s: %w", path, err)
	}
	if secret == nil {
		return nil, nil
	}
	return secret.Data, nil
}

// isMissing reports a client error answered by Vault, as opposed to an outage.
func isMissing(err error) bool {
	var responseErr *api.ResponseError
	return errors.As(err, &responseErr) && slices.Contains([]int{http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound, http.StatusMethodNotAllowed}, responseErr.StatusCode)
}

// parseCABundle returns the CA certificates of a PEM bundle, ignoring the rest.
func parseCABundle(mount, bundle string) []caCandidate {
	var candidates []caCandidate
	rest := []byte(bundle)
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			return candidates
		}
		certificate, err := x509.ParseCertificate(block.Bytes)
		if err != nil || !certificate.IsCA {
			continue
		}
		candidates = append(candidates, caCandidate{mount: mount, certificate: certificate, pem: string(pem.EncodeToMemory(block))})
	}
}

// issued reports whether parent signed child. Names alone are not enough: a
// rotated CA often keeps its name with a new key.
func issued(parent, child *x509.Certificate) bool {
	if !bytes.Equal(parent.RawSubject, child.RawIssuer) {
		return false
	}
	err := child.CheckSignatureFrom(parent)
	var insecure x509.InsecureAlgorithmError
	if errors.As(err, &insecure) {
		// Go refuses to verify SHA-1 signatures; fall back on the key identifiers.
		return len(child.AuthorityKeyId) > 0 && bytes.Equal(child.AuthorityKeyId, parent.SubjectKeyId)
	}
	return err == nil
}

func (candidate caCandidate) details() certs.DetailedCertificate {
	certificate := candidate.certificate
	caType := "intermediate"
	if bytes.Equal(certificate.RawSubject, certificate.RawIssuer) {
		caType = "root"
	}
	sha1Fingerprint := sha1.Sum(certificate.Raw)
	sha256Fingerprint := sha256.Sum256(certificate.Raw)
	algo, keySize := certs.KeyAlgoAndSize(certificate)
	return certs.DetailedCertificate{
		Certificate: certs.Certificate{
			ID:           candidate.mount + ":" + candidate.reference(),
			SerialNumber: formatSerial(certificate.SerialNumber.Bytes()),
			CommonName:   certificate.Subject.CommonName,
			Sans:         buildSANs(certificate),
			CertType:     certs.InferCertType(certificate),
			CreatedAt:    certificate.NotBefore.UTC(),
			ExpiresAt:    certificate.NotAfter.UTC(),
			IssuerCN:     certificate.Issuer.CommonName,
			KeyAlgorithm: algo,
			KeySize:      keySize,
		},
		Issuer:            certificate.Issuer.String(),
		Subject:           certificate.Subject.String(),
		KeyAlgorithm:      algo,
		KeySize:           keySize,
		FingerprintSHA1:   hex.EncodeToString(sha1Fingerprint[:]),
		FingerprintSHA256: hex.EncodeToString(sha256Fingerprint[:]),
		PEM:               candidate.pem,
		CAType:            caType,
	}
}

// formatSerial writes a serial the way Vault does: colon-separated hex bytes.
func formatSerial(serial []byte) string {
	parts := make([]string, len(serial))
	for i, value := range serial {
		parts[i] = fmt.Sprintf("%02x", value)
	}
	return strings.Join(parts, ":")
}
