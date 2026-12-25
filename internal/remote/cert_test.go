// Seam: remote certificate ensure — self-signed HTTPS certificate/key generation with
// LAN/local SANs, key permissions, reuse of existing files and corrupt/mismatched pair rejection
// against a temporary directory.
package remote

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func parseTestCertificate(t *testing.T, certPEM []byte) *x509.Certificate {
	t.Helper()
	block, _ := pem.Decode(certPEM)
	if block == nil {
		t.Fatal("no PEM block in certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	return cert
}

func certHasIP(cert *x509.Certificate, raw string) bool {
	want := net.ParseIP(raw)
	for _, ip := range cert.IPAddresses {
		if ip.Equal(want) {
			return true
		}
	}
	return false
}

func TestEnsureCertificateGeneratesSelfSignedFilesWithSANs(t *testing.T) {
	dir := t.TempDir()
	lan := []string{"192.168.1.20", "10.0.0.2"}
	hostname := "ticketbox-host.local"

	cert, err := EnsureCertificate(dir, lan, hostname)
	if err != nil {
		t.Fatalf("EnsureCertificate: %v", err)
	}

	certPath := filepath.Join(dir, "remote-cert.pem")
	keyPath := filepath.Join(dir, "remote-key.pem")
	if cert.CertPath != certPath {
		t.Fatalf("CertPath = %q, want %q", cert.CertPath, certPath)
	}
	if cert.KeyPath != keyPath {
		t.Fatalf("KeyPath = %q, want %q", cert.KeyPath, keyPath)
	}

	keyInfo, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("key file: %v", err)
	}
	if keyInfo.Mode().Perm() != 0o600 {
		t.Fatalf("key file mode = %o, want 0600", keyInfo.Mode().Perm())
	}
	if _, err := os.Stat(certPath); err != nil {
		t.Fatalf("cert file: %v", err)
	}

	diskCertPEM, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatalf("read cert file: %v", err)
	}
	diskKeyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key file: %v", err)
	}
	if !bytes.Equal(cert.CertPEM, diskCertPEM) {
		t.Fatal("returned CertPEM differs from written cert file")
	}
	if !bytes.Equal(cert.KeyPEM, diskKeyPEM) {
		t.Fatal("returned KeyPEM differs from written key file")
	}

	leaf := parseTestCertificate(t, diskCertPEM)
	if err := leaf.CheckSignature(leaf.SignatureAlgorithm, leaf.RawTBSCertificate, leaf.Signature); err != nil {
		t.Fatalf("certificate is not self-signed: %v", err)
	}
	pub, ok := leaf.PublicKey.(*ecdsa.PublicKey)
	if !ok || pub.Curve != elliptic.P256() {
		t.Fatalf("certificate public key = %T, want ECDSA P-256", leaf.PublicKey)
	}
	if leaf.SerialNumber == nil || leaf.SerialNumber.Sign() <= 0 {
		t.Fatalf("certificate serial = %v, want positive", leaf.SerialNumber)
	}
	validity := leaf.NotAfter.Sub(leaf.NotBefore)
	if validity < 9*365*24*time.Hour || validity > 10*366*24*time.Hour {
		t.Fatalf("certificate validity = %v, want about 10 years", validity)
	}

	if !certHasIP(leaf, "127.0.0.1") {
		t.Fatalf("certificate IP SANs = %v, missing 127.0.0.1", leaf.IPAddresses)
	}
	for _, ip := range lan {
		if !certHasIP(leaf, ip) {
			t.Fatalf("certificate IP SANs = %v, missing %s", leaf.IPAddresses, ip)
		}
	}
	for _, name := range []string{"localhost", hostname} {
		if !slices.Contains(leaf.DNSNames, name) {
			t.Fatalf("certificate DNS SANs = %v, missing %s", leaf.DNSNames, name)
		}
	}
	if len(leaf.IPAddresses) != len(lan)+1 {
		t.Fatalf("certificate IP SAN count = %d (%v), want %d", len(leaf.IPAddresses), leaf.IPAddresses, len(lan)+1)
	}
	if len(leaf.DNSNames) != 2 {
		t.Fatalf("certificate DNS SAN count = %d (%v), want 2", len(leaf.DNSNames), leaf.DNSNames)
	}
}

func TestEnsureCertificateReusesExistingFiles(t *testing.T) {
	dir := t.TempDir()
	first, err := EnsureCertificate(dir, []string{"192.168.1.20"}, "host-a")
	if err != nil {
		t.Fatalf("first EnsureCertificate: %v", err)
	}
	certPath := filepath.Join(dir, "remote-cert.pem")
	keyPath := filepath.Join(dir, "remote-key.pem")
	certBefore, err := os.Stat(certPath)
	if err != nil {
		t.Fatalf("stat cert: %v", err)
	}
	keyBefore, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("stat key: %v", err)
	}

	time.Sleep(20 * time.Millisecond)
	second, err := EnsureCertificate(dir, []string{"172.16.0.9"}, "host-b")
	if err != nil {
		t.Fatalf("second EnsureCertificate: %v", err)
	}
	firstLeaf := parseTestCertificate(t, first.CertPEM)
	secondLeaf := parseTestCertificate(t, second.CertPEM)
	if firstLeaf.SerialNumber.Cmp(secondLeaf.SerialNumber) != 0 {
		t.Fatalf("reused certificate serial = %v, want %v", secondLeaf.SerialNumber, firstLeaf.SerialNumber)
	}
	if !bytes.Equal(first.CertPEM, second.CertPEM) || !bytes.Equal(first.KeyPEM, second.KeyPEM) {
		t.Fatal("second call returned different certificate/key material")
	}
	certDisk, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatalf("read cert: %v", err)
	}
	keyDisk, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key: %v", err)
	}
	if !bytes.Equal(certDisk, first.CertPEM) || !bytes.Equal(keyDisk, first.KeyPEM) {
		t.Fatal("existing certificate/key files were rewritten")
	}
	certAfter, err := os.Stat(certPath)
	if err != nil {
		t.Fatalf("stat cert after: %v", err)
	}
	keyAfter, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("stat key after: %v", err)
	}
	if !certAfter.ModTime().Equal(certBefore.ModTime()) || !keyAfter.ModTime().Equal(keyBefore.ModTime()) {
		t.Fatal("existing certificate/key file modification times changed")
	}
}

func TestEnsureCertificateGeneratesBothWhenEitherFileIsMissing(t *testing.T) {
	for _, missing := range []string{"remote-cert.pem", "remote-key.pem"} {
		t.Run(missing, func(t *testing.T) {
			dir := t.TempDir()
			first, err := EnsureCertificate(dir, []string{"192.168.1.20"}, "host")
			if err != nil {
				t.Fatalf("first EnsureCertificate: %v", err)
			}
			missingPath := filepath.Join(dir, missing)
			if err := os.Remove(missingPath); err != nil {
				t.Fatalf("remove %s: %v", missing, err)
			}
			second, err := EnsureCertificate(dir, []string{"192.168.1.20"}, "host")
			if err != nil {
				t.Fatalf("EnsureCertificate with missing %s: %v", missing, err)
			}
			if _, err := os.Stat(filepath.Join(dir, "remote-cert.pem")); err != nil {
				t.Fatalf("cert file after regeneration: %v", err)
			}
			keyInfo, err := os.Stat(filepath.Join(dir, "remote-key.pem"))
			if err != nil {
				t.Fatalf("key file after regeneration: %v", err)
			}
			if keyInfo.Mode().Perm() != 0o600 {
				t.Fatalf("regenerated key file mode = %o, want 0600", keyInfo.Mode().Perm())
			}
			firstLeaf := parseTestCertificate(t, first.CertPEM)
			secondLeaf := parseTestCertificate(t, second.CertPEM)
			if firstLeaf.SerialNumber.Cmp(secondLeaf.SerialNumber) == 0 {
				t.Fatal("missing file did not trigger generation of a new certificate pair")
			}
		})
	}
}

func TestEnsureCertificateRejectsCorruptOrMismatchedFiles(t *testing.T) {
	t.Run("corrupt certificate", func(t *testing.T) {
		dir := t.TempDir()
		original, err := EnsureCertificate(dir, []string{"192.168.1.20"}, "host")
		if err != nil {
			t.Fatalf("EnsureCertificate: %v", err)
		}
		certPath := filepath.Join(dir, "remote-cert.pem")
		keyPath := filepath.Join(dir, "remote-key.pem")
		badCert := []byte("not a certificate")
		if err := os.WriteFile(certPath, badCert, 0o644); err != nil {
			t.Fatalf("write corrupt cert: %v", err)
		}
		if _, err := EnsureCertificate(dir, []string{"192.168.1.20"}, "host"); err == nil {
			t.Fatal("EnsureCertificate with corrupt certificate returned nil error, want error")
		}
		certAfter, err := os.ReadFile(certPath)
		if err != nil {
			t.Fatalf("read cert after: %v", err)
		}
		keyAfter, err := os.ReadFile(keyPath)
		if err != nil {
			t.Fatalf("read key after: %v", err)
		}
		if !bytes.Equal(certAfter, badCert) || !bytes.Equal(keyAfter, original.KeyPEM) {
			t.Fatal("corrupt certificate files were overwritten")
		}
	})

	t.Run("mismatched key pair", func(t *testing.T) {
		dirA := t.TempDir()
		dirB := t.TempDir()
		first, err := EnsureCertificate(dirA, []string{"192.168.1.20"}, "host")
		if err != nil {
			t.Fatalf("first EnsureCertificate: %v", err)
		}
		second, err := EnsureCertificate(dirB, []string{"192.168.1.20"}, "host")
		if err != nil {
			t.Fatalf("second EnsureCertificate: %v", err)
		}
		certPath := filepath.Join(dirA, "remote-cert.pem")
		keyPath := filepath.Join(dirA, "remote-key.pem")
		if err := os.WriteFile(keyPath, second.KeyPEM, 0o600); err != nil {
			t.Fatalf("write mismatched key: %v", err)
		}
		if _, err := EnsureCertificate(dirA, []string{"192.168.1.20"}, "host"); err == nil {
			t.Fatal("EnsureCertificate with mismatched key pair returned nil error, want error")
		}
		certAfter, err := os.ReadFile(certPath)
		if err != nil {
			t.Fatalf("read cert after: %v", err)
		}
		keyAfter, err := os.ReadFile(keyPath)
		if err != nil {
			t.Fatalf("read key after: %v", err)
		}
		if !bytes.Equal(certAfter, first.CertPEM) || !bytes.Equal(keyAfter, second.KeyPEM) {
			t.Fatal("mismatched certificate/key files were overwritten")
		}
	})
}
