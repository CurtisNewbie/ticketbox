// Seam: backend supervision — app probes URL, spawns/terminates sibling ticketbox child, and writes child output to a rotating log; exercised with fake child processes and a local TLS test server.
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

const testReadyTimeout = 10 * time.Second

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

func writeFakeChild(t *testing.T, dir string, env map[string]string) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	b.WriteString("export GORACE=atexit_sleep_ms=0\n")
	for k, v := range env {
		b.WriteString("export " + k + "=" + shellQuote(v) + "\n")
	}
	b.WriteString("exec " + shellQuote(exe) + " -test.run=^TestHelperProcess$\n")
	binary := filepath.Join(dir, "ticketbox")
	if err := os.WriteFile(binary, []byte(b.String()), 0o755); err != nil {
		t.Fatal(err)
	}
	return binary
}

func waitForFileContains(t *testing.T, path, substr string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), substr) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("file %s does not contain %q (err=%v, content=%q)", path, substr, err, string(data))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForFileRemoved(t *testing.T, path string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("file %s still exists after %v", path, timeout)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func generateTestTLSCert() (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

func serveTLSOn(addr string, handler http.Handler) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	cert, err := generateTestTLSCert()
	if err != nil {
		ln.Close()
		return err
	}
	srv := &http.Server{Handler: handler, TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
	return srv.Serve(tls.NewListener(ln, srv.TLSConfig))
}

func mustServeTLS(addr string, handler http.Handler) {
	if err := serveTLSOn(addr, handler); err != nil && err != http.ErrServerClosed {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serveOK(addr string) {
	mustServeTLS(addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

func TestDefaultOptionsUseDefaultBackendURLAndSiblingBinary(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TICKETBOX_URL", "https://127.0.0.1:9999")
	t.Setenv("MISO_SERVER_PORT", "")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	opts, err := defaultSupervisorOptions()
	if err != nil {
		t.Fatal(err)
	}
	if opts.url != "https://127.0.0.1:7788" {
		t.Fatalf("default url = %q, want https://127.0.0.1:7788", opts.url)
	}
	if opts.binaryPath != filepath.Join(filepath.Dir(exe), "ticketbox") {
		t.Fatalf("default binaryPath = %q, want sibling ticketbox next to %q", opts.binaryPath, exe)
	}
	if opts.logPath != filepath.Join(home, ".ticketbox", "ticketbox.log") {
		t.Fatalf("default logPath = %q, want %q", opts.logPath, filepath.Join(home, ".ticketbox", "ticketbox.log"))
	}
	if opts.readyTimeout != 10*time.Second {
		t.Fatalf("default readyTimeout = %v, want 10s", opts.readyTimeout)
	}
	if opts.shutdownTimeout != 30*time.Second {
		t.Fatalf("default shutdownTimeout = %v, want 30s", opts.shutdownTimeout)
	}
}

func TestDefaultOptionsUseServerPortFromEnv(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("MISO_SERVER_PORT", "17788")
	opts, err := defaultSupervisorOptions()
	if err != nil {
		t.Fatal(err)
	}
	if opts.url != "https://127.0.0.1:17788" {
		t.Fatalf("url = %q, want https://127.0.0.1:17788", opts.url)
	}
}

func TestProbeClientTrustsCertificateOnlyForLoopbackHosts(t *testing.T) {
	cases := []struct {
		name string
		url  string
		want bool
	}{
		{name: "ipv4 loopback", url: "https://127.0.0.1:7788", want: true},
		{name: "localhost", url: "https://localhost:7788", want: true},
		{name: "ipv6 loopback", url: "https://[::1]:7788", want: true},
		{name: "lan ipv4", url: "https://192.168.1.20:7788", want: false},
		{name: "hostname", url: "https://example.test:7788", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := probeClient(time.Second, tc.url)
			transport, ok := client.Transport.(*http.Transport)
			if !ok || transport == nil {
				t.Fatalf("probeClient transport = %T, want *http.Transport", client.Transport)
			}
			got := false
			if transport.TLSClientConfig != nil {
				got = transport.TLSClientConfig.InsecureSkipVerify
			}
			if got != tc.want {
				t.Fatalf("InsecureSkipVerify for %s = %v, want %v", tc.url, got, tc.want)
			}
		})
	}
}

func TestDefaultOptionsFailWhenHomeUnavailable(t *testing.T) {
	t.Setenv("HOME", "")
	if _, err := defaultSupervisorOptions(); err == nil {
		t.Fatal("defaultSupervisorOptions() error = nil, want error when HOME is unavailable")
	}
}

func TestLaunchStartFailureNamesLogPath(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, dir string) string
	}{
		{
			name: "missing binary",
			setup: func(t *testing.T, dir string) string {
				return filepath.Join(dir, "missing-ticketbox")
			},
		},
		{
			name: "non-executable binary",
			setup: func(t *testing.T, dir string) string {
				binary := filepath.Join(dir, "not-executable")
				if err := os.WriteFile(binary, []byte("#!/bin/sh\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				return binary
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			addr := freeAddr(t)
			logPath := filepath.Join(dir, ".ticketbox", "ticketbox.log")
			sup := newSupervisor(supervisorOptions{
				url:             "https://" + addr,
				binaryPath:      tc.setup(t, dir),
				logPath:         logPath,
				probeTimeout:    time.Second,
				readyTimeout:    500 * time.Millisecond,
				pollInterval:    20 * time.Millisecond,
				shutdownTimeout: time.Second,
			})
			result := sup.launch()
			if result.ready {
				t.Fatalf("launch ready = true, want false on %s", tc.name)
			}
			if !strings.Contains(result.errorPage, logPath) {
				t.Fatalf("error page does not name log path %q: %s", logPath, result.errorPage)
			}
			if !strings.Contains(result.errorPage, "ticketbox failed to start") {
				t.Fatalf("error page does not report ticketbox failed to start: %s", result.errorPage)
			}
			if _, err := os.Stat(filepath.Dir(logPath)); err != nil {
				t.Fatalf("log directory was not created: %v", err)
			}
		})
	}
}

func readPid(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil {
			pid, perr := strconv.Atoi(strings.TrimSpace(string(data)))
			if perr == nil && pid > 0 {
				return pid
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("could not read child pid from %s: %v", path, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestLaunchFailsWhenChildExitsBeforeReady(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	pidFile := filepath.Join(dir, "pid")
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD":    "exit-early",
		"TICKETBOX_FAKE_PID_FILE": pidFile,
	})
	logPath := filepath.Join(dir, ".ticketbox", "ticketbox.log")
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         logPath,
		probeTimeout:    time.Second,
		readyTimeout:    testReadyTimeout,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: time.Second,
	})
	t.Cleanup(sup.stop)
	result := sup.launch()
	if result.ready {
		t.Fatalf("launch ready = true, want false when child exits before ready")
	}
	if !strings.Contains(result.errorPage, "exited before ready") {
		t.Fatalf("error page does not report child exit before ready: %s", result.errorPage)
	}
	if !strings.Contains(result.errorPage, "ticketbox exited before ready") {
		t.Fatalf("error page does not name ticketbox child exit: %s", result.errorPage)
	}
	if !strings.Contains(result.errorPage, logPath) {
		t.Fatalf("error page does not name log path %q: %s", logPath, result.errorPage)
	}
	pid := readPid(t, pidFile)
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("exited child process %d was not reaped: kill err = %v", pid, err)
	}
}

func TestLaunchTimesOutWhenBackendNeverBecomesReady(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	pidFile := filepath.Join(dir, "pid")
	startFile := filepath.Join(dir, "starts")
	binary := filepath.Join(dir, "ticketbox")
	script := "#!/bin/sh\necho $$ > " + shellQuote(pidFile) + "\necho started >> " + shellQuote(startFile) + "\nexec sleep 600\n"
	if err := os.WriteFile(binary, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(dir, ".ticketbox", "ticketbox.log")
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         logPath,
		probeTimeout:    time.Second,
		readyTimeout:    1500 * time.Millisecond,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: time.Second,
	})
	t.Cleanup(sup.stop)
	result := sup.launch()
	if result.ready {
		t.Fatalf("launch ready = true, want false on readiness timeout")
	}
	if !strings.Contains(result.errorPage, logPath) {
		t.Fatalf("error page does not name log path %q: %s", logPath, result.errorPage)
	}
	if !strings.Contains(result.errorPage, "did not become ready") {
		t.Fatalf("error page does not report readiness timeout: %s", result.errorPage)
	}
	if !strings.Contains(result.errorPage, "ticketbox did not become ready in time") {
		t.Fatalf("error page does not name ticketbox readiness timeout: %s", result.errorPage)
	}
	sup.stop()
	pid := readPid(t, pidFile)
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("spawned child %d still exists after readiness timeout: kill err = %v", pid, err)
	}
	data, err := os.ReadFile(startFile)
	if err != nil {
		t.Fatalf("read start marker: %v", err)
	}
	if got := strings.Count(string(data), "started"); got != 1 {
		t.Fatalf("child spawned %d times, want 1 (no auto-restart)", got)
	}
}

func TestLaunchTimeoutReturnsBeforeShutdownCleanup(t *testing.T) {
	dir := t.TempDir()
	childAddr := freeAddr(t)
	supAddr := freeAddr(t)
	pidFile := filepath.Join(dir, "pid")
	signalFile := filepath.Join(dir, "signal")
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD":       "ignore-term",
		"TICKETBOX_FAKE_ADDR":        childAddr,
		"TICKETBOX_FAKE_PID_FILE":    pidFile,
		"TICKETBOX_FAKE_SIGNAL_FILE": signalFile,
	})
	const shutdownTimeout = 2 * time.Second
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + supAddr,
		binaryPath:      binary,
		logPath:         filepath.Join(dir, ".ticketbox", "ticketbox.log"),
		probeTimeout:    100 * time.Millisecond,
		readyTimeout:    time.Second,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: shutdownTimeout,
	})
	t.Cleanup(func() {
		if data, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		sup.stop()
	})
	started := time.Now()
	result := sup.launch()
	elapsed := time.Since(started)
	if result.ready {
		t.Fatalf("launch ready = true, want false on readiness timeout")
	}
	if !strings.Contains(result.errorPage, "did not become ready") {
		t.Fatalf("error page does not report readiness timeout: %s", result.errorPage)
	}
	if elapsed >= shutdownTimeout {
		t.Fatalf("launch returned after %v, want before shutdown timeout %v", elapsed, shutdownTimeout)
	}
	pid := readPid(t, pidFile)
	sup.stop()
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("spawned child %d still exists after cleanup: kill err = %v", pid, err)
	}
	data, err := os.ReadFile(signalFile)
	if err != nil {
		t.Fatalf("child did not receive SIGTERM during cleanup: %v", err)
	}
	if strings.TrimSpace(string(data)) != "TERM" {
		t.Fatalf("child signal marker = %q, want TERM", string(data))
	}
}

func TestStopEscalatesToSIGKILLWhenChildIgnoresSIGTERM(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	pidFile := filepath.Join(dir, "pid")
	signalFile := filepath.Join(dir, "signal")
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD":       "ignore-term",
		"TICKETBOX_FAKE_ADDR":        addr,
		"TICKETBOX_FAKE_PID_FILE":    pidFile,
		"TICKETBOX_FAKE_SIGNAL_FILE": signalFile,
	})
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         filepath.Join(dir, ".ticketbox", "ticketbox.log"),
		probeTimeout:    time.Second,
		readyTimeout:    testReadyTimeout,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: 300 * time.Millisecond,
	})
	t.Cleanup(func() {
		if data, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		sup.stop()
	})
	result := sup.launch()
	if !result.ready {
		t.Fatalf("launch ready = false, error page: %s", result.errorPage)
	}
	pid := readPid(t, pidFile)
	started := time.Now()
	sup.stop()
	elapsed := time.Since(started)
	if elapsed < 250*time.Millisecond {
		t.Fatalf("stop returned after %v, want wait up to shutdownTimeout before SIGKILL", elapsed)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("stop took %v, want bounded SIGKILL escalation", elapsed)
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child process %d still exists after SIGKILL escalation: kill err = %v", pid, err)
	}
	data, err := os.ReadFile(signalFile)
	if err != nil {
		t.Fatalf("child did not receive SIGTERM before SIGKILL: %v", err)
	}
	if strings.TrimSpace(string(data)) != "TERM" {
		t.Fatalf("child signal marker = %q, want TERM", string(data))
	}
}

func TestStopSendsSIGTERMGracefully(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	pidFile := filepath.Join(dir, "pid")
	signalFile := filepath.Join(dir, "signal")
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD":       "graceful",
		"TICKETBOX_FAKE_ADDR":        addr,
		"TICKETBOX_FAKE_PID_FILE":    pidFile,
		"TICKETBOX_FAKE_SIGNAL_FILE": signalFile,
	})
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         filepath.Join(dir, ".ticketbox", "ticketbox.log"),
		probeTimeout:    time.Second,
		readyTimeout:    testReadyTimeout,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: 2 * time.Second,
	})
	t.Cleanup(sup.stop)
	result := sup.launch()
	if !result.ready {
		t.Fatalf("launch ready = false, error page: %s", result.errorPage)
	}
	pid := readPid(t, pidFile)
	started := time.Now()
	sup.stop()
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("stop took %v for graceful child, want prompt SIGTERM exit", elapsed)
	}
	data, err := os.ReadFile(signalFile)
	if err != nil {
		t.Fatalf("child did not receive SIGTERM: %v", err)
	}
	if strings.TrimSpace(string(data)) != "TERM" {
		t.Fatalf("child signal marker = %q, want TERM", string(data))
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child process %d still exists after stop: kill err = %v", pid, err)
	}
}

func TestStopIsIdempotentAndThreadSafe(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	pidFile := filepath.Join(dir, "pid")
	signalFile := filepath.Join(dir, "signal")
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD":       "graceful",
		"TICKETBOX_FAKE_ADDR":        addr,
		"TICKETBOX_FAKE_PID_FILE":    pidFile,
		"TICKETBOX_FAKE_SIGNAL_FILE": signalFile,
	})
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         filepath.Join(dir, ".ticketbox", "ticketbox.log"),
		probeTimeout:    time.Second,
		readyTimeout:    testReadyTimeout,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: 2 * time.Second,
	})
	t.Cleanup(func() {
		if data, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		sup.stop()
	})
	result := sup.launch()
	if !result.ready {
		t.Fatalf("launch ready = false, error page: %s", result.errorPage)
	}
	pid := readPid(t, pidFile)
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sup.stop()
		}()
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("concurrent stop calls did not return promptly")
	}
	data, err := os.ReadFile(signalFile)
	if err != nil {
		t.Fatalf("child did not receive SIGTERM: %v", err)
	}
	if strings.TrimSpace(string(data)) != "TERM" {
		t.Fatalf("child signal marker = %q, want TERM", string(data))
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child process %d still exists after stop: kill err = %v", pid, err)
	}
}

func TestLogWriterRotatesAndBoundsFiles(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	logDir := filepath.Join(dir, ".ticketbox")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(logDir, "ticketbox.log")
	oldBackup := "ticketbox-2000-01-01T00-00-00.000.log"
	if err := os.WriteFile(filepath.Join(logDir, oldBackup), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD": "flood",
		"TICKETBOX_FAKE_ADDR":  addr,
	})
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         logPath,
		probeTimeout:    time.Second,
		readyTimeout:    30 * time.Second,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: 2 * time.Second,
	})
	t.Cleanup(sup.stop)
	result := sup.launch()
	if !result.ready {
		t.Fatalf("launch ready = false, error page: %s", result.errorPage)
	}
	sup.stop()
	deadline := time.Now().Add(5 * time.Second)
	for {
		entries, err := os.ReadDir(logDir)
		if err != nil {
			t.Fatal(err)
		}
		backups := 0
		oldExists := false
		for _, e := range entries {
			if e.Name() == oldBackup {
				oldExists = true
			}
			if strings.HasPrefix(e.Name(), "ticketbox-") {
				backups++
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			if info.Size() > 10*1024*1024 {
				t.Fatalf("log file %s size %d exceeds 10 MiB limit", e.Name(), info.Size())
			}
		}
		if !oldExists && backups >= 1 && backups <= 3 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("log rotation not bounded: backups=%d oldBackupExists=%v entries=%v", backups, oldExists, entries)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestStaleBackupDeletedOnLaunchWithoutChildOutput(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	logDir := filepath.Join(dir, ".ticketbox")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(logDir, "ticketbox.log")
	oldBackup := filepath.Join(logDir, "ticketbox-2000-01-01T00-00-00.000.log")
	if err := os.WriteFile(oldBackup, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD": "quiet",
		"TICKETBOX_FAKE_ADDR":  addr,
	})
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         logPath,
		probeTimeout:    time.Second,
		readyTimeout:    testReadyTimeout,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: time.Second,
	})
	t.Cleanup(sup.stop)
	result := sup.launch()
	if !result.ready {
		t.Fatalf("launch ready = false, error page: %s", result.errorPage)
	}
	waitForFileRemoved(t, oldBackup, time.Second)
}

func TestStaleBackupDeletedOnFirstLogUseWithoutRotation(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	logDir := filepath.Join(dir, ".ticketbox")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(logDir, "ticketbox.log")
	oldBackup := filepath.Join(logDir, "ticketbox-2000-01-01T00-00-00.000.log")
	if err := os.WriteFile(oldBackup, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD": "small",
		"TICKETBOX_FAKE_ADDR":  addr,
	})
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         logPath,
		probeTimeout:    time.Second,
		readyTimeout:    testReadyTimeout,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: time.Second,
	})
	t.Cleanup(sup.stop)
	result := sup.launch()
	if !result.ready {
		t.Fatalf("launch ready = false, error page: %s", result.errorPage)
	}
	waitForFileContains(t, logPath, "small log line", time.Second)
	waitForFileRemoved(t, oldBackup, time.Second)
}

func TestExitedChildIsReaped(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	pidFile := filepath.Join(dir, "pid")
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD":    "serve-once",
		"TICKETBOX_FAKE_ADDR":     addr,
		"TICKETBOX_FAKE_PID_FILE": pidFile,
	})
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         filepath.Join(dir, ".ticketbox", "ticketbox.log"),
		probeTimeout:    time.Second,
		readyTimeout:    2 * time.Second,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: time.Second,
	})
	t.Cleanup(sup.stop)
	result := sup.launch()
	if !result.ready {
		t.Fatalf("launch ready = false, error page: %s", result.errorPage)
	}
	pid := readPid(t, pidFile)
	deadline := time.Now().Add(time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("child process %d still exists after exit (not reaped)", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
	done := make(chan struct{})
	go func() {
		sup.stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stop hung for an already-exited child")
	}
}

func TestHelperProcess(t *testing.T) {
	mode := os.Getenv("TICKETBOX_FAKE_CHILD")
	if mode == "" {
		return
	}
	if mode == "ignore-term" {
		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, syscall.SIGTERM)
		go func() {
			<-sigs
			if marker := os.Getenv("TICKETBOX_FAKE_SIGNAL_FILE"); marker != "" {
				_ = os.WriteFile(marker, []byte("TERM"), 0o644)
			}
		}()
	}
	if pidFile := os.Getenv("TICKETBOX_FAKE_PID_FILE"); pidFile != "" {
		if err := os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	switch mode {
	case "serve":
		fmt.Fprintln(os.Stdout, "fake ticketbox stdout")
		fmt.Fprintln(os.Stderr, "fake ticketbox stderr")
		if ms, err := strconv.Atoi(os.Getenv("TICKETBOX_FAKE_DELAY_MS")); err == nil && ms > 0 {
			time.Sleep(time.Duration(ms) * time.Millisecond)
		}
		requests := os.Getenv("TICKETBOX_FAKE_REQUESTS")
		mustServeTLS(os.Getenv("TICKETBOX_FAKE_ADDR"), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if requests != "" {
				f, err := os.OpenFile(requests, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
				if err == nil {
					fmt.Fprintln(f, r.Method+" "+r.URL.Path)
					f.Close()
				}
			}
			w.WriteHeader(http.StatusOK)
		}))
	case "exit-early":
		fmt.Fprintln(os.Stderr, "fake ticketbox boom")
		os.Exit(3)
	case "flood":
		chunk := append(bytes.Repeat([]byte("x"), 64*1024-1), '\n')
		for i := 0; i < 720; i++ {
			if _, err := os.Stdout.Write(chunk); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if i%16 == 0 {
				time.Sleep(time.Millisecond)
			}
		}
		mustServeTLS(os.Getenv("TICKETBOX_FAKE_ADDR"), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
	case "graceful":
		go mustServeTLS(os.Getenv("TICKETBOX_FAKE_ADDR"), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, syscall.SIGTERM)
		<-sigs
		if marker := os.Getenv("TICKETBOX_FAKE_SIGNAL_FILE"); marker != "" {
			if err := os.WriteFile(marker, []byte("TERM"), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		os.Exit(0)
	case "ignore-term":
		serveOK(os.Getenv("TICKETBOX_FAKE_ADDR"))
	case "small":
		fmt.Fprintln(os.Stdout, "small log line")
		serveOK(os.Getenv("TICKETBOX_FAKE_ADDR"))
	case "quiet":
		serveOK(os.Getenv("TICKETBOX_FAKE_ADDR"))
	case "serve-once":
		var once sync.Once
		mustServeTLS(os.Getenv("TICKETBOX_FAKE_ADDR"), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			once.Do(func() {
				go func() {
					time.Sleep(50 * time.Millisecond)
					os.Exit(0)
				}()
			})
		}))
	default:
		fmt.Fprintf(os.Stderr, "unknown fake child mode %q\n", mode)
		os.Exit(2)
	}
	os.Exit(0)
}

func TestLaunchSpawnsBackendAndWaitsForReadiness(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	requests := filepath.Join(dir, "requests")
	binary := writeFakeChild(t, dir, map[string]string{
		"TICKETBOX_FAKE_CHILD":    "serve",
		"TICKETBOX_FAKE_ADDR":     addr,
		"TICKETBOX_FAKE_REQUESTS": requests,
		"TICKETBOX_FAKE_DELAY_MS": "150",
	})
	logPath := filepath.Join(dir, ".ticketbox", "ticketbox.log")
	sup := newSupervisor(supervisorOptions{
		url:             "https://" + addr,
		binaryPath:      binary,
		logPath:         logPath,
		probeTimeout:    time.Second,
		readyTimeout:    testReadyTimeout,
		pollInterval:    20 * time.Millisecond,
		shutdownTimeout: time.Second,
	})
	result := sup.launch()
	if !result.ready {
		t.Fatalf("launch ready = false, error page: %s", result.errorPage)
	}
	if result.errorPage != "" {
		t.Fatalf("launch returned error page on success: %s", result.errorPage)
	}
	if _, err := os.Stat(requests); err != nil {
		t.Fatalf("readiness probe never reached spawned backend: %v", err)
	}
	waitForFileContains(t, logPath, "fake ticketbox stdout", time.Second)
	waitForFileContains(t, logPath, "fake ticketbox stderr", time.Second)
	sup.stop()
}

func TestLaunchRefusesWhenBackendAlreadyResponds(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	dir := t.TempDir()
	marker := filepath.Join(dir, "spawned")
	binary := filepath.Join(dir, "ticketbox")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\necho spawned > '"+marker+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	sup := newSupervisor(supervisorOptions{
		url:             srv.URL,
		binaryPath:      binary,
		logPath:         filepath.Join(dir, ".ticketbox", "ticketbox.log"),
		probeTimeout:    time.Second,
		readyTimeout:    time.Second,
		pollInterval:    10 * time.Millisecond,
		shutdownTimeout: time.Second,
	})
	result := sup.launch()
	if result.ready {
		t.Fatalf("launch ready = true, want false when backend already responds")
	}
	if !strings.Contains(result.errorPage, srv.URL) {
		t.Fatalf("error page does not name already-running URL %q: %s", srv.URL, result.errorPage)
	}
	if !strings.Contains(result.errorPage, "<title>ticketbox</title>") {
		t.Fatalf("error page title is not ticketbox: %s", result.errorPage)
	}
	if !strings.Contains(result.errorPage, "ticketbox is already running at ") {
		t.Fatalf("error page does not name ticketbox already running: %s", result.errorPage)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("fake child was spawned despite backend already responding")
	}
	sup.stop()
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("fake child was signalled despite backend already responding")
	}
	resp, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatalf("existing backend was disturbed: %v", err)
	}
	resp.Body.Close()
}
