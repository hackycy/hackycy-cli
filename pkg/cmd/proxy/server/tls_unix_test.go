//go:build !windows

package server_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServerRefusesInvalidManagementIdentity(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	tlsDir := filepath.Join(state, "https")
	if err := os.MkdirAll(tlsDir, 0700); err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keyBytes, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(tlsDir, "key.pem")
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes}), 0600); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, tc := range []struct {
		name    string
		expiry  time.Time
		usage   x509.KeyUsage
		keyMode os.FileMode
	}{
		{"expired", now.Add(-time.Minute), x509.KeyUsageDigitalSignature, 0600},
		{"wrong key usage", now.Add(time.Hour), x509.KeyUsageCRLSign, 0600},
		{"world-readable private key", now.Add(time.Hour), x509.KeyUsageDigitalSignature, 0644},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cert := &x509.Certificate{
				IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}, NotBefore: now.Add(-time.Hour),
				NotAfter: tc.expiry, KeyUsage: tc.usage, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
			}
			der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(tlsDir, "cert.pem"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(keyFile, tc.keyMode); err != nil {
				t.Fatal(err)
			}
			err, _ = executeServer(t, brokenOutput{}, "-p", "0", "-a", "0.0.0.0", "--state-dir", state, "--instance-dir", filepath.Join(dir, "instances"))
			if err == nil || !strings.Contains(err.Error(), "HTTPS") {
				t.Fatalf("expected HTTPS refusal, got %v", err)
			}
		})
	}
}
