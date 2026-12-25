package remote

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/curtisnewbie/miso/errs"
)

const (
	CertFileName = "remote-cert.pem"
	KeyFileName  = "remote-key.pem"
)

type Certificate struct {
	CertPath string
	KeyPath  string
	CertPEM  []byte
	KeyPEM   []byte
}

func EnsureCertificate(dir string, lanIPv4s []string, hostname string) (Certificate, error) {
	certPath := filepath.Join(dir, CertFileName)
	keyPath := filepath.Join(dir, KeyFileName)
	certPEM, certErr := os.ReadFile(certPath)
	keyPEM, keyErr := os.ReadFile(keyPath)
	if certErr == nil && keyErr == nil {
		if _, err := parseCertificatePair(certPEM, keyPEM); err != nil {
			return Certificate{}, errs.Wrapf(err, "invalid HTTPS certificate/key pair at %s and %s; remove both files to regenerate", certPath, keyPath)
		}
		return Certificate{CertPath: certPath, KeyPath: keyPath, CertPEM: certPEM, KeyPEM: keyPEM}, nil
	}
	if certErr != nil && !errors.Is(certErr, os.ErrNotExist) {
		return Certificate{}, errs.Wrapf(certErr, "failed to read HTTPS certificate %s", certPath)
	}
	if keyErr != nil && !errors.Is(keyErr, os.ErrNotExist) {
		return Certificate{}, errs.Wrapf(keyErr, "failed to read HTTPS key %s", keyPath)
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return Certificate{}, errs.Wrapf(err, "failed to generate HTTPS key")
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return Certificate{}, errs.Wrapf(err, "failed to generate HTTPS certificate serial")
	}
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "ticketbox"},
		NotBefore:             now,
		NotAfter:              now.AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              certificateDNSNames(hostname),
		IPAddresses:           certificateIPAddresses(lanIPv4s),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return Certificate{}, errs.Wrapf(err, "failed to create HTTPS certificate")
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return Certificate{}, errs.Wrapf(err, "failed to marshal HTTPS key")
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return Certificate{}, errs.Wrapf(err, "failed to write HTTPS key %s", keyPath)
	}
	if err := os.Chmod(keyPath, 0o600); err != nil {
		return Certificate{}, errs.Wrapf(err, "failed to set HTTPS key permissions %s", keyPath)
	}
	if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
		return Certificate{}, errs.Wrapf(err, "failed to write HTTPS certificate %s", certPath)
	}
	return Certificate{CertPath: certPath, KeyPath: keyPath, CertPEM: certPEM, KeyPEM: keyPEM}, nil
}

func parseCertificatePair(certPEM, keyPEM []byte) (*x509.Certificate, error) {
	if _, err := tls.X509KeyPair(certPEM, keyPEM); err != nil {
		return nil, err
	}
	block, _ := pem.Decode(certPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("no certificate PEM block")
	}
	return x509.ParseCertificate(block.Bytes)
}

func certificateDNSNames(hostname string) []string {
	names := []string{"localhost"}
	hostname = strings.TrimSpace(hostname)
	if hostname != "" && !strings.EqualFold(hostname, "localhost") {
		names = append(names, hostname)
	}
	return names
}

func certificateIPAddresses(lanIPv4s []string) []net.IP {
	ips := []net.IP{net.ParseIP("127.0.0.1")}
	seen := map[string]bool{"127.0.0.1": true}
	for _, raw := range lanIPv4s {
		ip := net.ParseIP(strings.TrimSpace(raw)).To4()
		if ip == nil {
			continue
		}
		text := ip.String()
		if seen[text] {
			continue
		}
		seen[text] = true
		ips = append(ips, ip)
	}
	return ips
}
