// Seam: spawn OpenCode context usage boundary — the experimental context usage HTTP endpoint
// against an httptest fake OpenCode service discovered through HOME's service.json.
package spawn

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func contextUsageRequest(t *testing.T, oc *fakeOpenCode) fakeOpenCodeRequest {
	t.Helper()
	oc.mu.Lock()
	defer oc.mu.Unlock()
	for _, req := range oc.requests {
		if req.Path == "/api/experimental/session/ses_usage/context/usage" {
			return req
		}
	}
	t.Fatalf("requests = %+v, missing context usage request", oc.requests)
	return fakeOpenCodeRequest{}
}

func TestOpenCodeContextUsageRequestsExperimentalEndpointAndParsesUsage(t *testing.T) {
	rail, _, _, _, oc := newSessionStatusFixture(t)
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`
	})

	result := fetchOpenCodeContextUsage(rail, "ses_usage")
	if result.TransientError {
		t.Fatal("transient error = true, want false for valid usage")
	}
	if result.Usage == nil || result.Usage.UsedTokens != 172738 || result.Usage.LimitTokens != 1000000 {
		t.Fatalf("usage = %+v, want 172738/1000000", result.Usage)
	}
	req := contextUsageRequest(t, oc)
	query, err := url.ParseQuery(req.Query)
	if err != nil {
		t.Fatalf("parse query %q: %v", req.Query, err)
	}
	if query.Get("topItems") != "1" || query.Get("includeText") != "false" || len(query) != 2 {
		t.Fatalf("query = %q, want topItems=1 and includeText=false", req.Query)
	}
	if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
		t.Fatalf("auth = %q/%q ok=%v, want opencode/%s", req.Username, req.Password, req.AuthOK, oc.password)
	}
	if result.Usage.UsedTokens != int64(172738) || result.Usage.LimitTokens != int64(1000000) {
		t.Fatalf("usage = %+v, want positive token counts", result.Usage)
	}
	var _ ticket.AgentChatContextUsage = *result.Usage
}

func TestOpenCodeContextUsageParsesLatestCacheStats(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "cache hit",
			body: `{"data":{"estimatedTotal":172738,"window":{"limit":1000000},"cache":{"session":{"input":60000,"cacheRead":90000,"cacheWrite":100},"last":{"input":1028,"cacheRead":57344,"cacheWrite":2}}}}`,
			want: `{"usedTokens":172738,"limitTokens":1000000,"inputTokens":1028,"cacheReadTokens":57344,"cacheWriteTokens":2}`,
		},
		{
			name: "zero cache read",
			body: `{"data":{"estimatedTotal":172738,"window":{"limit":1000000},"cache":{"last":{"input":100,"cacheRead":0,"cacheWrite":0}}}}`,
			want: `{"usedTokens":172738,"limitTokens":1000000,"inputTokens":100,"cacheReadTokens":0,"cacheWriteTokens":0}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, _, _, _, oc := newSessionStatusFixture(t)
			oc.set(func(f *fakeOpenCode) { f.contextUsageBody = c.body })
			result := fetchOpenCodeContextUsage(rail, "ses_usage")
			if result.TransientError || result.Usage == nil {
				t.Fatalf("result = %+v, want usage", result)
			}
			raw, err := json.Marshal(result.Usage)
			if err != nil {
				t.Fatalf("marshal usage: %v", err)
			}
			if string(raw) != c.want {
				t.Fatalf("usage JSON = %s, want %s", raw, c.want)
			}
		})
	}
}

func TestOpenCodeContextUsageOmitsInvalidCacheStatsWhileKeepingUsage(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{name: "missing cache", body: `{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`},
		{name: "missing last", body: `{"data":{"estimatedTotal":172738,"window":{"limit":1000000},"cache":{}}}`},
		{name: "session only", body: `{"data":{"estimatedTotal":172738,"window":{"limit":1000000},"cache":{"session":{"input":10,"cacheRead":20,"cacheWrite":3}}}}`},
		{name: "zero denominator", body: `{"data":{"estimatedTotal":172738,"window":{"limit":1000000},"cache":{"last":{"input":0,"cacheRead":0,"cacheWrite":0}}}}`},
		{name: "negative input", body: `{"data":{"estimatedTotal":172738,"window":{"limit":1000000},"cache":{"last":{"input":-1,"cacheRead":100,"cacheWrite":0}}}}`},
		{name: "negative cache read", body: `{"data":{"estimatedTotal":172738,"window":{"limit":1000000},"cache":{"last":{"input":100,"cacheRead":-1,"cacheWrite":0}}}}`},
		{name: "negative cache write", body: `{"data":{"estimatedTotal":172738,"window":{"limit":1000000},"cache":{"last":{"input":100,"cacheRead":1,"cacheWrite":-1}}}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, _, _, _, oc := newSessionStatusFixture(t)
			oc.set(func(f *fakeOpenCode) { f.contextUsageBody = c.body })
			result := fetchOpenCodeContextUsage(rail, "ses_usage")
			if result.TransientError || result.Usage == nil {
				t.Fatalf("result = %+v, want usage without transient error", result)
			}
			if result.Usage.UsedTokens != 172738 || result.Usage.LimitTokens != 1000000 {
				t.Fatalf("usage = %+v, want 172738/1000000", result.Usage)
			}
			raw, err := json.Marshal(result.Usage)
			if err != nil {
				t.Fatalf("marshal usage: %v", err)
			}
			want := `{"usedTokens":172738,"limitTokens":1000000}`
			if string(raw) != want {
				t.Fatalf("usage JSON = %s, want %s", raw, want)
			}
		})
	}
}

func TestOpenCodeContextUsageTreatsUnsupportedAndNonPositiveResponsesAsUnavailable(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "404", status: http.StatusNotFound},
		{name: "405", status: http.StatusMethodNotAllowed},
		{name: "501", status: http.StatusNotImplemented},
		{name: "malformed", body: `{not json`},
		{name: "missing data", body: `{}`},
		{name: "missing limit", body: `{"data":{"estimatedTotal":100}}`},
		{name: "missing limit field", body: `{"data":{"estimatedTotal":100,"window":{}}}`},
		{name: "zero used", body: `{"data":{"estimatedTotal":0,"window":{"limit":1000}}}`},
		{name: "negative used", body: `{"data":{"estimatedTotal":-1,"window":{"limit":1000}}}`},
		{name: "zero limit", body: `{"data":{"estimatedTotal":100,"window":{"limit":0}}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, _, _, _, oc := newSessionStatusFixture(t)
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageStatus = c.status
				f.contextUsageBody = c.body
			})
			result := fetchOpenCodeContextUsage(rail, "ses_usage")
			if result.TransientError {
				t.Fatal("transient error = true, want false for definitive unavailability")
			}
			if result.Usage != nil {
				t.Fatalf("usage = %+v, want nil for definitive unavailability", result.Usage)
			}
		})
	}
}

func TestOpenCodeContextUsageClassifiesTransientFailures(t *testing.T) {
	t.Run("5xx", func(t *testing.T) {
		rail, _, _, _, oc := newSessionStatusFixture(t)
		oc.set(func(f *fakeOpenCode) { f.contextUsageStatus = http.StatusBadGateway })
		assertContextUsageTransient(t, rail)
	})
	t.Run("429 rate limit", func(t *testing.T) {
		rail, _, _, _, oc := newSessionStatusFixture(t)
		oc.set(func(f *fakeOpenCode) { f.contextUsageStatus = http.StatusTooManyRequests })
		assertContextUsageTransient(t, rail)
	})
	t.Run("408 request timeout", func(t *testing.T) {
		rail, _, _, _, oc := newSessionStatusFixture(t)
		oc.set(func(f *fakeOpenCode) { f.contextUsageStatus = http.StatusRequestTimeout })
		assertContextUsageTransient(t, rail)
	})
	t.Run("auth failure", func(t *testing.T) {
		rail, _, _, _, oc := newSessionStatusFixture(t)
		writeServiceFile(t, os.Getenv("HOME"), oc.server.URL, "wrong-password")
		assertContextUsageTransient(t, rail)
	})
	t.Run("missing discovery", func(t *testing.T) {
		rail, _, _, _, _ := newSessionStatusFixture(t)
		path := filepath.Join(os.Getenv("HOME"), ".local", "state", "opencode", "service.json")
		if err := os.Remove(path); err != nil {
			t.Fatalf("remove service file: %v", err)
		}
		assertContextUsageTransient(t, rail)
	})
	t.Run("network failure", func(t *testing.T) {
		rail, _, _, _, oc := newSessionStatusFixture(t)
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen for closed port: %v", err)
		}
		addr := listener.Addr().String()
		if err := listener.Close(); err != nil {
			t.Fatalf("close listener: %v", err)
		}
		writeServiceFile(t, os.Getenv("HOME"), "http://"+addr, oc.password)
		assertContextUsageTransient(t, rail)
	})
	t.Run("timeout", func(t *testing.T) {
		rail, _, _, _, oc := newSessionStatusFixture(t)
		oc.set(func(f *fakeOpenCode) { f.hang = true })
		start := time.Now()
		assertContextUsageTransient(t, rail)
		elapsed := time.Since(start)
		if elapsed < 1500*time.Millisecond || elapsed > 4*time.Second {
			t.Fatalf("timed out context usage took %v, want per-request timeout around 2s", elapsed)
		}
	})
}

func assertContextUsageTransient(t *testing.T, rail miso.Rail) {
	t.Helper()
	result := fetchOpenCodeContextUsage(rail, "ses_usage")
	if !result.TransientError {
		t.Fatal("transient error = false, want true")
	}
	if result.Usage != nil {
		t.Fatalf("usage = %+v, want nil on transient failure", result.Usage)
	}
}

func TestOpenCodeContextUsageUsesRailContext(t *testing.T) {
	_, _, _, _, oc := newSessionStatusFixture(t)
	oc.set(func(f *fakeOpenCode) { f.hang = true })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	result := fetchOpenCodeContextUsage(miso.NewRail(ctx), "ses_usage")
	elapsed := time.Since(start)
	if !result.TransientError {
		t.Fatal("transient error = false, want true for canceled rail context")
	}
	if result.Usage != nil {
		t.Fatalf("usage = %+v, want nil for canceled rail context", result.Usage)
	}
	if elapsed > time.Second {
		t.Fatalf("canceled rail context request took %v, want immediate cancellation", elapsed)
	}
}

func TestGetAgentChatEntryEnrichesContextUsageWithoutChangingAgentChatList(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_entry_usage", time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`
	})
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_entry_usage")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.ContextUsage == nil || entry.ContextUsage.UsedTokens != 172738 || entry.ContextUsage.LimitTokens != 1000000 {
		t.Fatalf("entry contextUsage = %+v, want 172738/1000000", entry.ContextUsage)
	}
	if entry.ContextUsageError {
		t.Fatal("entry contextUsageError = true, want false")
	}

	oc.resetRequests()
	list, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged: %v", err)
	}
	if len(list.Chats) != 1 {
		t.Fatalf("list chats = %+v, want one entry", list.Chats)
	}
	if list.Chats[0].ContextUsage != nil || list.Chats[0].ContextUsageError {
		t.Fatalf("list entry context usage = %+v error=%v, want absent", list.Chats[0].ContextUsage, list.Chats[0].ContextUsageError)
	}
	for _, path := range oc.requestPaths() {
		if strings.Contains(path, "/context/usage") {
			t.Fatalf("list request paths = %v, must not fetch context usage", oc.requestPaths())
		}
	}
}

func TestGetAgentChatEntryContextUsageErrorClassificationNeverFailsTheEntry(t *testing.T) {
	cases := []struct {
		name           string
		status         int
		body           string
		wantError      bool
		wantUsage      bool
		wantBodyAbsent bool
	}{
		{name: "transient 5xx", status: http.StatusInternalServerError, wantError: true, wantBodyAbsent: true},
		{name: "auth failure", status: http.StatusUnauthorized, wantError: true, wantBodyAbsent: true},
		{name: "definitive 404", status: http.StatusNotFound, wantBodyAbsent: true},
		{name: "definitive zero used", body: `{"data":{"estimatedTotal":0,"window":{"limit":1000}}}`, wantBodyAbsent: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_entry_usage_err", time.Date(2026, 12, 23, 9, 1, 0, 0, time.UTC))
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageStatus = c.status
				f.contextUsageBody = c.body
			})
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_entry_usage_err")
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if entry.SessionId != "ses_entry_usage_err" {
				t.Fatalf("entry sessionId = %q, want entry still returned", entry.SessionId)
			}
			if c.wantUsage && entry.ContextUsage == nil {
				t.Fatal("contextUsage = nil, want present")
			}
			if !c.wantUsage && entry.ContextUsage != nil {
				t.Fatalf("contextUsage = %+v, want nil", entry.ContextUsage)
			}
			if entry.ContextUsageError != c.wantError {
				t.Fatalf("contextUsageError = %v, want %v", entry.ContextUsageError, c.wantError)
			}
			if c.wantBodyAbsent {
				raw, err := json.Marshal(entry)
				if err != nil {
					t.Fatalf("marshal entry: %v", err)
				}
				if strings.Contains(string(raw), `"contextUsage":`) {
					t.Fatalf("entry JSON = %s, want contextUsage object absent", raw)
				}
				if !c.wantError && strings.Contains(string(raw), "contextUsage") {
					t.Fatalf("entry JSON = %s, want request error", raw)
				}
			}
		})
	}
}
