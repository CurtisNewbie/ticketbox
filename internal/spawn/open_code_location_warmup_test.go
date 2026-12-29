// Seam: opencode V2 location warm-up — readiness polling against an httptest fake opencode
// service discovered through HOME's service.json.
package spawn

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
)

type fakeWarmupOpenCode struct {
	mu            sync.Mutex
	server        *httptest.Server
	password      string
	directory     string
	agentCalls    int
	modelCalls    int
	authFailures  int
	queryFailures int
	readyAgentAt  int
	readyModelAt  int
	status        int
}

func newFakeWarmupOpenCode(t *testing.T, directory string, readyAgentAt, readyModelAt, status int) *fakeWarmupOpenCode {
	t.Helper()
	f := &fakeWarmupOpenCode{
		password:     "warmup-secret",
		directory:    directory,
		readyAgentAt: readyAgentAt,
		readyModelAt: readyModelAt,
		status:       status,
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeWarmupOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, ok := r.BasicAuth()
	f.mu.Lock()
	defer f.mu.Unlock()
	if !ok || username != "opencode" || password != f.password {
		f.authFailures++
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.URL.Query().Get("location[directory]") != f.directory {
		f.queryFailures++
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	switch r.URL.Path {
	case "/api/agent":
		f.agentCalls++
	case "/api/model/default":
		f.modelCalls++
	}
	if f.status != 0 && f.status != http.StatusOK {
		w.WriteHeader(f.status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/api/agent":
		data := make([]map[string]any, 0)
		if f.agentCalls >= f.readyAgentAt {
			data = append(data, map[string]any{"name": "orchestrator"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	case "/api/model/default":
		var data any
		if f.modelCalls >= f.readyModelAt {
			data = map[string]any{"providerID": "test-provider", "modelID": "test-model"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func useWarmupTiming(t *testing.T, interval, timeout time.Duration) {
	t.Helper()
	oldInterval := openCodeWarmupPollInterval
	oldTimeout := openCodeWarmupTimeout
	openCodeWarmupPollInterval = interval
	openCodeWarmupTimeout = timeout
	t.Cleanup(func() {
		openCodeWarmupPollInterval = oldInterval
		openCodeWarmupTimeout = oldTimeout
	})
}

func TestWarmOpenCodeLocationWaitsForAgentsAndDefaultModel(t *testing.T) {
	useWarmupTiming(t, 2*time.Millisecond, 500*time.Millisecond)
	home := t.TempDir()
	t.Setenv("HOME", home)
	directory := "/tmp/work dir with spaces"
	f := newFakeWarmupOpenCode(t, directory, 2, 4, http.StatusOK)
	writeServiceFile(t, home, f.server.URL, f.password)

	WarmOpenCodeLocation(miso.EmptyRail(), directory)

	f.mu.Lock()
	defer f.mu.Unlock()
	if f.authFailures != 0 || f.queryFailures != 0 {
		t.Fatalf("warm-up request failures auth=%d query=%d, want none", f.authFailures, f.queryFailures)
	}
	if f.agentCalls != 2 || f.modelCalls != 4 {
		t.Fatalf("warm-up calls agent=%d model=%d, want 2/4 after readiness", f.agentCalls, f.modelCalls)
	}
}

func TestWarmOpenCodeLocationTimesOutWithoutErrorWhenNeverReady(t *testing.T) {
	cases := []struct {
		name   string
		status int
	}{
		{"never ready", http.StatusOK},
		{"request failure", http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			useWarmupTiming(t, 2*time.Millisecond, 30*time.Millisecond)
			home := t.TempDir()
			t.Setenv("HOME", home)
			directory := "/tmp/never-ready"
			f := newFakeWarmupOpenCode(t, directory, 1000, 1000, c.status)
			writeServiceFile(t, home, f.server.URL, f.password)

			start := time.Now()
			WarmOpenCodeLocation(miso.EmptyRail(), directory)
			elapsed := time.Since(start)

			if elapsed < 30*time.Millisecond || elapsed > 500*time.Millisecond {
				t.Fatalf("warm-up elapsed = %s, want bounded around timeout", elapsed)
			}
			f.mu.Lock()
			calls := f.modelCalls
			f.mu.Unlock()
			if calls < 2 {
				t.Fatalf("warm-up polls = %d, want repeated polling before timeout", calls)
			}
		})
	}
}

func TestWarmOpenCodeLocationNoOpWithoutServiceFile(t *testing.T) {
	useWarmupTiming(t, time.Millisecond, time.Second)
	t.Setenv("HOME", t.TempDir())

	start := time.Now()
	WarmOpenCodeLocation(miso.EmptyRail(), "/tmp/no-service")
	elapsed := time.Since(start)

	if elapsed > 100*time.Millisecond {
		t.Fatalf("warm-up without service file elapsed = %s, want immediate no-op", elapsed)
	}
}
