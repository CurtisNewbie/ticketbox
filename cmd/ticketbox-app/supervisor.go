package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/loopback"
	"github.com/curtisnewbie/miso/errs"
	"github.com/natefinch/lumberjack"
)

const (
	backendHost     = "127.0.0.1"
	defaultPort     = "7788"
	probeTimeout    = 2 * time.Second
	readyTimeout    = 10 * time.Second
	pollInterval    = 100 * time.Millisecond
	shutdownTimeout = 30 * time.Second
	logMaxSizeMB    = 10
	logMaxBackups   = 3
	logMaxAgeDays   = 30
)

type supervisorOptions struct {
	url             string
	binaryPath      string
	logPath         string
	probeTimeout    time.Duration
	readyTimeout    time.Duration
	pollInterval    time.Duration
	shutdownTimeout time.Duration
}

type launchResult struct {
	ready     bool
	errorPage string
}

type supervisor struct {
	opts supervisorOptions

	mu       sync.Mutex
	cmd      *exec.Cmd
	log      io.WriteCloser
	done     chan struct{}
	exitErr  error
	exited   bool
	stopped  bool
	stopOnce sync.Once
}

func newSupervisor(opts supervisorOptions) *supervisor {
	return &supervisor{opts: opts}
}

func backendPort() string {
	if port := os.Getenv("MISO_SERVER_PORT"); port != "" {
		return port
	}
	return defaultPort
}

func defaultSupervisorOptions() (supervisorOptions, error) {
	exe, err := os.Executable()
	if err != nil {
		return supervisorOptions{}, errs.Wrapf(err, "resolve executable path")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return supervisorOptions{}, errs.Wrapf(err, "resolve home directory")
	}
	return supervisorOptions{
		url:             "https://" + backendHost + ":" + backendPort(),
		binaryPath:      filepath.Join(filepath.Dir(exe), "ticketbox"),
		logPath:         filepath.Join(home, ".ticketbox", "ticketbox.log"),
		probeTimeout:    probeTimeout,
		readyTimeout:    readyTimeout,
		pollInterval:    pollInterval,
		shutdownTimeout: shutdownTimeout,
	}, nil
}

func (s *supervisor) backendURL() string {
	return s.opts.url
}

func (s *supervisor) launch() launchResult {
	if s.probe(s.opts.probeTimeout) {
		return launchResult{errorPage: errorPageHTML("ticketbox is already running at " + s.opts.url + ".")}
	}
	if err := s.start(); err != nil {
		return launchResult{errorPage: s.failurePage(err)}
	}
	if err := s.waitReady(); err != nil {
		go s.stop()
		return launchResult{errorPage: s.failurePage(err)}
	}
	return launchResult{ready: true}
}

func (s *supervisor) failurePage(err error) string {
	return errorPageHTML(fmt.Sprintf("ticketbox failed to start: %v. See log at %s.", err, s.opts.logPath))
}

func (s *supervisor) start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return errors.New("supervisor is stopped")
	}
	if err := os.MkdirAll(filepath.Dir(s.opts.logPath), 0o755); err != nil {
		return err
	}
	logger := &lumberjack.Logger{
		Filename:   s.opts.logPath,
		MaxSize:    logMaxSizeMB,
		MaxBackups: logMaxBackups,
		MaxAge:     logMaxAgeDays,
	}
	// lumberjack removes stale backups only when a write opens the log.
	if _, err := logger.Write(nil); err != nil {
		if cerr := logger.Close(); cerr != nil {
			log.Printf("ticketbox-app: close log: %v", cerr)
		}
		return errs.Wrapf(err, "open log file %s", s.opts.logPath)
	}
	s.log = logger
	cmd := exec.Command(s.opts.binaryPath)
	cmd.Stdout = logger
	cmd.Stderr = logger
	if err := cmd.Start(); err != nil {
		s.closeLogLocked()
		return err
	}
	done := make(chan struct{})
	s.cmd = cmd
	s.done = done
	go func() {
		err := cmd.Wait()
		s.mu.Lock()
		s.exitErr = err
		s.exited = true
		s.mu.Unlock()
		close(done)
	}()
	return nil
}

func (s *supervisor) waitReady() error {
	s.mu.Lock()
	done := s.done
	s.mu.Unlock()
	deadline := time.Now().Add(s.opts.readyTimeout)
	for {
		if exited, err := s.childExited(); exited {
			return childExitError(err)
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errors.New("ticketbox did not become ready in time")
		}
		timeout := s.opts.probeTimeout
		if timeout > remaining {
			timeout = remaining
		}
		if s.probe(timeout) {
			return nil
		}
		wait := s.opts.pollInterval
		if wait > remaining {
			wait = remaining
		}
		timer := time.NewTimer(wait)
		select {
		case <-done:
			timer.Stop()
			_, err := s.childExited()
			return childExitError(err)
		case <-timer.C:
		}
	}
}

func childExitError(err error) error {
	if err != nil {
		return errs.Wrapf(err, "ticketbox exited before ready")
	}
	return errors.New("ticketbox exited before ready")
}

func (s *supervisor) probe(timeout time.Duration) bool {
	client := probeClient(timeout, s.opts.url)
	resp, err := client.Get(s.opts.url)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}

func probeClient(timeout time.Duration, target string) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if isLoopbackURLHost(target) {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	return &http.Client{Timeout: timeout, Transport: transport}
}

func isLoopbackURLHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return loopback.IsLoopbackHost(u.Hostname())
}

func (s *supervisor) closeLogLocked() {
	if s.log != nil {
		if err := s.log.Close(); err != nil {
			log.Printf("ticketbox-app: close log: %v", err)
		}
		s.log = nil
	}
}

func (s *supervisor) stop() {
	s.stopOnce.Do(s.stopChild)
}

func (s *supervisor) stopChild() {
	s.mu.Lock()
	s.stopped = true
	cmd := s.cmd
	done := s.done
	s.mu.Unlock()

	if cmd != nil {
		if !s.hasExited() {
			if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
				log.Printf("ticketbox-app: signal ticketbox SIGTERM: %v", err)
			}
			if !waitClosed(done, s.opts.shutdownTimeout) {
				if err := cmd.Process.Signal(syscall.SIGKILL); err != nil {
					log.Printf("ticketbox-app: signal ticketbox SIGKILL: %v", err)
				}
				if done != nil {
					<-done
				}
			}
		}
		s.mu.Lock()
		s.cmd = nil
		s.mu.Unlock()
	}
	s.mu.Lock()
	s.closeLogLocked()
	s.mu.Unlock()
}

func waitClosed(done <-chan struct{}, d time.Duration) bool {
	if done == nil {
		return true
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

func (s *supervisor) hasExited() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exited
}

func (s *supervisor) childExited() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exited, s.exitErr
}

func errorPageHTML(message string) string {
	return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>` + windowTitle + `</title>
</head>
<body>
<h1>` + windowTitle + `</h1>
<p>` + html.EscapeString(message) + `</p>
</body>
</html>
`
}
