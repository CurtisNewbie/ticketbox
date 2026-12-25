// Seam: config.PrepareTLS — HTTPS certificate/key preparation under HOME and miso
// server.https.* props.
package config

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func resetHTTPSProps(t *testing.T) {
	t.Helper()
	prevEnabled := miso.GetPropBool(miso.PropServerHttpsEnabled)
	prevCert := miso.GetPropStr(miso.PropServerHttpsCertFile)
	prevKey := miso.GetPropStr(miso.PropServerHttpsKeyFile)
	t.Cleanup(func() {
		miso.SetProp(miso.PropServerHttpsEnabled, prevEnabled)
		miso.SetProp(miso.PropServerHttpsCertFile, prevCert)
		miso.SetProp(miso.PropServerHttpsKeyFile, prevKey)
	})
}

func TestPrepareTLSCreatesCertificateAndConfiguresHTTPS(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	resetHTTPSProps(t)

	if err := PrepareTLS(miso.EmptyRail()); err != nil {
		t.Fatalf("PrepareTLS: %v", err)
	}

	certPath := filepath.Join(home, ".ticketbox", "remote-cert.pem")
	keyPath := filepath.Join(home, ".ticketbox", "remote-key.pem")
	if _, err := os.Stat(certPath); err != nil {
		t.Fatalf("certificate file: %v", err)
	}
	if _, err := os.Stat(keyPath); err != nil {
		t.Fatalf("key file: %v", err)
	}
	if !miso.GetPropBool(miso.PropServerHttpsEnabled) {
		t.Fatalf("%s = false, want true", miso.PropServerHttpsEnabled)
	}
	if got := miso.GetPropStr(miso.PropServerHttpsCertFile); got != certPath {
		t.Fatalf("%s = %q, want %q", miso.PropServerHttpsCertFile, got, certPath)
	}
	if got := miso.GetPropStr(miso.PropServerHttpsKeyFile); got != keyPath {
		t.Fatalf("%s = %q, want %q", miso.PropServerHttpsKeyFile, got, keyPath)
	}
}

func TestPrepareTLSRejectsCorruptOrMismatchedCertificateFiles(t *testing.T) {
	t.Run("corrupt certificate", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		resetHTTPSProps(t)
		dir := filepath.Join(home, ".ticketbox")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		certPath := filepath.Join(dir, "remote-cert.pem")
		keyPath := filepath.Join(dir, "remote-key.pem")
		badCert := []byte("not a certificate")
		badKey := []byte("not a key")
		if err := os.WriteFile(certPath, badCert, 0o644); err != nil {
			t.Fatalf("write cert: %v", err)
		}
		if err := os.WriteFile(keyPath, badKey, 0o600); err != nil {
			t.Fatalf("write key: %v", err)
		}
		if err := PrepareTLS(miso.EmptyRail()); err == nil {
			t.Fatal("PrepareTLS with corrupt certificate files returned nil error, want error")
		}
		certAfter, err := os.ReadFile(certPath)
		if err != nil {
			t.Fatalf("read cert after: %v", err)
		}
		keyAfter, err := os.ReadFile(keyPath)
		if err != nil {
			t.Fatalf("read key after: %v", err)
		}
		if !bytes.Equal(certAfter, badCert) || !bytes.Equal(keyAfter, badKey) {
			t.Fatal("corrupt certificate files were overwritten")
		}
	})

	t.Run("mismatched key pair", func(t *testing.T) {
		homeA := t.TempDir()
		t.Setenv("HOME", homeA)
		resetHTTPSProps(t)
		if err := PrepareTLS(miso.EmptyRail()); err != nil {
			t.Fatalf("PrepareTLS home A: %v", err)
		}
		certA, err := os.ReadFile(filepath.Join(homeA, ".ticketbox", "remote-cert.pem"))
		if err != nil {
			t.Fatalf("read cert A: %v", err)
		}
		homeB := t.TempDir()
		t.Setenv("HOME", homeB)
		if err := PrepareTLS(miso.EmptyRail()); err != nil {
			t.Fatalf("PrepareTLS home B: %v", err)
		}
		keyB, err := os.ReadFile(filepath.Join(homeB, ".ticketbox", "remote-key.pem"))
		if err != nil {
			t.Fatalf("read key B: %v", err)
		}

		homeC := t.TempDir()
		t.Setenv("HOME", homeC)
		dir := filepath.Join(homeC, ".ticketbox")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		certPath := filepath.Join(dir, "remote-cert.pem")
		keyPath := filepath.Join(dir, "remote-key.pem")
		if err := os.WriteFile(certPath, certA, 0o644); err != nil {
			t.Fatalf("write cert: %v", err)
		}
		if err := os.WriteFile(keyPath, keyB, 0o600); err != nil {
			t.Fatalf("write key: %v", err)
		}
		if err := PrepareTLS(miso.EmptyRail()); err == nil {
			t.Fatal("PrepareTLS with mismatched key pair returned nil error, want error")
		}
		certAfter, err := os.ReadFile(certPath)
		if err != nil {
			t.Fatalf("read cert after: %v", err)
		}
		keyAfter, err := os.ReadFile(keyPath)
		if err != nil {
			t.Fatalf("read key after: %v", err)
		}
		if !bytes.Equal(certAfter, certA) || !bytes.Equal(keyAfter, keyB) {
			t.Fatal("mismatched certificate/key files were overwritten")
		}
	})
}
