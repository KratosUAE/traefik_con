package certs

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"testing"
	"time"
)

// generateTestCert creates a self-signed certificate and returns base64-encoded DER.
func generateTestCert(t *testing.T, domain string, notBefore, notAfter time.Time) string {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: domain},
		Issuer:       pkix.Name{CommonName: "Test CA"},
		NotBefore:    notBefore,
		NotAfter:     notAfter,
		DNSNames:     []string{domain},
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("failed to create certificate: %v", err)
	}

	return base64.StdEncoding.EncodeToString(derBytes)
}

func TestParseAcmeJSON(t *testing.T) {
	now := time.Now()
	certB64 := generateTestCert(t, "example.com", now.Add(-30*24*time.Hour), now.Add(60*24*time.Hour))

	acmeData := map[string]resolverEntry{
		"myresolver": {
			Certificates: []acmeCert{
				{
					Domain:      acmeDomain{Main: "example.com"},
					Certificate: certB64,
					Key:         "",
				},
			},
		},
	}

	data, err := json.Marshal(acmeData)
	if err != nil {
		t.Fatalf("failed to marshal test data: %v", err)
	}

	certs, err := ParseAcmeJSON(data)
	if err != nil {
		t.Fatalf("ParseAcmeJSON failed: %v", err)
	}

	if len(certs) != 1 {
		t.Fatalf("expected 1 cert, got %d", len(certs))
	}

	if certs[0].Domain != "example.com" {
		t.Errorf("Domain = %q, want %q", certs[0].Domain, "example.com")
	}

	if certs[0].DaysLeft < 50 || certs[0].DaysLeft > 70 {
		t.Errorf("DaysLeft = %d, expected ~60", certs[0].DaysLeft)
	}
}

func TestParseAcmeJSON_SortedByExpiry(t *testing.T) {
	now := time.Now()

	// Cert expiring soon.
	soonCert := generateTestCert(t, "soon.example.com", now.Add(-80*24*time.Hour), now.Add(5*24*time.Hour))
	// Cert expiring later.
	laterCert := generateTestCert(t, "later.example.com", now.Add(-30*24*time.Hour), now.Add(90*24*time.Hour))

	acmeData := map[string]resolverEntry{
		"resolver": {
			Certificates: []acmeCert{
				{Domain: acmeDomain{Main: "later.example.com"}, Certificate: laterCert},
				{Domain: acmeDomain{Main: "soon.example.com"}, Certificate: soonCert},
			},
		},
	}

	data, _ := json.Marshal(acmeData)
	certs, err := ParseAcmeJSON(data)
	if err != nil {
		t.Fatalf("ParseAcmeJSON failed: %v", err)
	}

	if len(certs) != 2 {
		t.Fatalf("expected 2 certs, got %d", len(certs))
	}

	// Should be sorted: soon first.
	if certs[0].Domain != "soon.example.com" {
		t.Errorf("first cert should be soon.example.com, got %q", certs[0].Domain)
	}
}

func TestParseAcmeJSON_InvalidJSON(t *testing.T) {
	_, err := ParseAcmeJSON([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestParseAcmeJSON_EmptyResolvers(t *testing.T) {
	data, _ := json.Marshal(map[string]resolverEntry{})
	certs, err := ParseAcmeJSON(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(certs) != 0 {
		t.Errorf("expected 0 certs, got %d", len(certs))
	}
}

func TestColorForDays(t *testing.T) {
	tests := []struct {
		name string
		days int
		want string
	}{
		{"expired", -1, colorRed},
		{"critical", 3, colorRed},
		{"warning boundary", 7, colorRed},
		{"caution", 15, colorYellow},
		{"caution boundary", 30, colorYellow},
		{"safe", 60, colorGreen},
		{"very safe", 90, colorGreen},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ColorForDays(tt.days)
			if got != tt.want {
				t.Errorf("ColorForDays(%d) = %q, want %q", tt.days, got, tt.want)
			}
		})
	}
}
