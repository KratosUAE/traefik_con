// Package certs provides X.509 certificate parsing from Traefik's acme.json.
package certs

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"sort"
	"time"

	"traefik_con/internal/ansi"
)

// Package-level aliases for tests within this package that reference these names.
// They delegate to the shared ansi constants.
const (
	colorRed    = ansi.Red
	colorYellow = ansi.Yellow
	colorGreen  = ansi.Green
)

// CertInfo holds parsed certificate information for display.
type CertInfo struct {
	Domain    string
	Issuer    string
	NotBefore time.Time
	NotAfter  time.Time
	DaysLeft  int
}

const (
	daysWarning = 7
	daysCaution = 30
	hoursPerDay = 24
)

// resolverEntry matches the top-level structure of acme.json (Traefik v2+).
type resolverEntry struct {
	Certificates []acmeCert `json:"Certificates"`
}

// acmeCert represents a single certificate entry in acme.json.
type acmeCert struct {
	Domain      acmeDomain `json:"domain"`
	Certificate string     `json:"certificate"`
	Key         string     `json:"key"`
}

// acmeDomain holds the domain names for a certificate.
type acmeDomain struct {
	Main string   `json:"main"`
	SANs []string `json:"sans"`
}

// ParseAcmeJSON parses Traefik's acme.json and returns certificate information.
// The format is map[resolverName]resolverEntry.
func ParseAcmeJSON(data []byte) ([]CertInfo, error) {
	var resolvers map[string]resolverEntry
	if err := json.Unmarshal(data, &resolvers); err != nil {
		return nil, fmt.Errorf("certs: failed to parse acme.json: %w", err)
	}

	var certs []CertInfo

	for _, resolver := range resolvers {
		for _, ac := range resolver.Certificates {
			info, err := parseCert(ac)
			if err != nil {
				// Skip unparseable certificates.
				continue
			}
			certs = append(certs, info)
		}
	}

	// Sort by DaysLeft ascending (most urgent first).
	sort.Slice(certs, func(i, j int) bool {
		return certs[i].DaysLeft < certs[j].DaysLeft
	})

	return certs, nil
}

// parseCert decodes a base64 certificate and extracts X.509 information.
func parseCert(ac acmeCert) (CertInfo, error) {
	decoded, err := base64.StdEncoding.DecodeString(ac.Certificate)
	if err != nil {
		return CertInfo{}, fmt.Errorf("certs: failed to decode base64: %w", err)
	}

	// Try parsing as DER first.
	x509Certs, err := x509.ParseCertificates(decoded)
	if err != nil {
		// Try PEM: acme.json from some Traefik versions stores PEM-encoded certs.
		derBytes := extractDERFromPEM(decoded)
		if derBytes == nil {
			return CertInfo{}, fmt.Errorf("certs: failed to parse certificate data: %w", err)
		}
		x509Certs, err = x509.ParseCertificates(derBytes)
		if err != nil {
			return CertInfo{}, fmt.Errorf("certs: failed to parse x509 from PEM: %w", err)
		}
	}

	if len(x509Certs) == 0 {
		return CertInfo{}, fmt.Errorf("certs: no certificates found in decoded data")
	}

	leaf := x509Certs[0]
	domain := ac.Domain.Main
	if domain == "" && len(leaf.DNSNames) > 0 {
		domain = leaf.DNSNames[0]
	}
	if domain == "" {
		domain = leaf.Subject.CommonName
	}

	daysLeft := int(time.Until(leaf.NotAfter).Hours() / hoursPerDay)

	return CertInfo{
		Domain:    domain,
		Issuer:    leaf.Issuer.CommonName,
		NotBefore: leaf.NotBefore,
		NotAfter:  leaf.NotAfter,
		DaysLeft:  daysLeft,
	}, nil
}

// extractDERFromPEM extracts DER bytes from PEM-encoded data.
func extractDERFromPEM(data []byte) []byte {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil
	}
	return block.Bytes
}

// ColorForDays returns an ANSI color code based on days until expiry.
// Green: >30 days, Yellow: >7 days, Red: <=7 days.
func ColorForDays(days int) string {
	switch {
	case days <= daysWarning:
		return ansi.Red
	case days <= daysCaution:
		return ansi.Yellow
	default:
		return ansi.Green
	}
}

// ColorReset returns the ANSI reset code.
func ColorReset() string {
	return ansi.Reset
}
