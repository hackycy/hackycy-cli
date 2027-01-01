package server

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

var (
	errHTTPS    = errors.New("management HTTPS requires a valid https/cert.pem and https/key.pem in the state directory")
	errAgentTLS = errors.New("Agent mTLS requires valid agent/ca.pem, agent/cert.pem and agent/key.pem in the state directory")
)

func managementTLS(input Input, now time.Time) (*tls.Config, string, error) {
	if input.Management.Addr().IsLoopback() {
		return nil, input.Management.Addr().String(), nil
	}
	return serverTLS(filepath.Join(input.StateDir, "https"), input.Management.Addr(), nil, now)
}

func agentTLS(input Input, now time.Time) (*tls.Config, error) {
	dir := filepath.Join(input.StateDir, "agent")
	caPath := filepath.Join(dir, "ca.pem")
	if !regularCertificateFile(caPath) {
		return nil, errAgentTLS
	}
	data, err := os.ReadFile(caPath)
	if err != nil {
		return nil, errAgentTLS
	}
	block, rest := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errAgentTLS
	}
	ca, err := x509.ParseCertificate(block.Bytes)
	if err != nil || !ca.IsCA || ca.CheckSignatureFrom(ca) != nil {
		return nil, errAgentTLS
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	config, _, err := serverTLS(dir, input.AgentListen.Addr(), roots, now)
	if err != nil {
		return nil, errAgentTLS
	}
	config.ClientCAs = roots
	config.ClientAuth = tls.RequireAndVerifyClientCert
	return config, nil
}

func serverTLS(dir string, address netip.Addr, roots *x509.CertPool, now time.Time) (*tls.Config, string, error) {
	keyPath, certPath := filepath.Join(dir, "key.pem"), filepath.Join(dir, "cert.pem")
	if !privateKey(keyPath) || !regularCertificateFile(certPath) {
		return nil, "", errHTTPS
	}
	pair, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, "", errHTTPS
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || leaf.IsCA || (leaf.KeyUsage != 0 && leaf.KeyUsage&x509.KeyUsageDigitalSignature == 0) {
		return nil, "", errHTTPS
	}
	host := address.String()
	if address.IsUnspecified() {
		host = consoleHost(leaf)
	}
	if host == "" {
		return nil, "", errHTTPS
	}
	opts := x509.VerifyOptions{DNSName: host, CurrentTime: now, Roots: roots, Intermediates: x509.NewCertPool()}
	last := leaf
	for _, der := range pair.Certificate[1:] {
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			return nil, "", errHTTPS
		}
		opts.Intermediates.AddCert(cert)
		last = cert
	}
	// A supplied private root (or self-signed leaf) is a local trust anchor
	// for management startup only. Clients still establish their own trust.
	if roots == nil && bytes.Equal(last.RawIssuer, last.RawSubject) {
		if err := last.CheckSignature(last.SignatureAlgorithm, last.RawTBSCertificate, last.Signature); err != nil {
			return nil, "", errHTTPS
		}
		opts.Roots = x509.NewCertPool()
		opts.Roots.AddCert(last)
	}
	if _, err := leaf.Verify(opts); err != nil {
		return nil, "", errHTTPS
	}
	return &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}, host, nil
}

var dnsName = regexp.MustCompile(`^[A-Za-z0-9.-]+$`)

// A wildcard bind isn't a destination. Advertise a concrete name from the certificate.
func consoleHost(cert *x509.Certificate) string {
	for _, name := range cert.DNSNames {
		if dnsName.MatchString(name) {
			return name
		}
	}
	for _, ip := range cert.IPAddresses {
		if !ip.IsUnspecified() {
			return ip.String()
		}
	}
	return ""
}

// Never block startup waiting for a writer to a named pipe.
func regularCertificateFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
