// Seam: opencode V2 HTTP boundary — agent chat session diff against an httptest fake opencode
// server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type fakeAgentChatDiffRequest struct {
	Method   string
	Path     string
	Query    url.Values
	Username string
	Password string
	AuthOK   bool
	Body     []byte
}

type fakeAgentChatDiffOpenCode struct {
	mu                sync.Mutex
	server            *httptest.Server
	password          string
	pages             map[string]string
	diffStatus          int
	diffStatusAfterMove int
	diffBody            string
	diffDelay           time.Duration
	diffHang            bool
	requests            []fakeAgentChatDiffRequest
	diffRequests        []fakeAgentChatDiffRequest
	diffBodyAfterMove   string
}

func newFakeAgentChatDiffOpenCode(t *testing.T) *fakeAgentChatDiffOpenCode {
	t.Helper()
	f := &fakeAgentChatDiffOpenCode{password: "chat-secret", pages: map[string]string{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAgentChatDiffOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, headerOK := r.BasicAuth()
	authOK := headerOK && username == "opencode" && password == f.password
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	req := fakeAgentChatDiffRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		Query:    r.URL.Query(),
		Username: username,
		Password: password,
		AuthOK:   authOK,
		Body:     body,
	}
	isMove := strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/move")
	f.mu.Lock()
	f.requests = append(f.requests, req)
	isMessage := strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/message")
	isDiff := strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/diff")
	page := ""
	diffStatus := f.diffStatus
	diffBody := f.diffBody
	diffDelay := f.diffDelay
	diffHang := f.diffHang
	if isMessage {
		page = f.pages[r.URL.Query().Get("cursor")]
	}
	if isDiff {
		f.diffRequests = append(f.diffRequests, req)
	}
	f.mu.Unlock()
	if !authOK {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if isMove {
		f.mu.Lock()
		f.diffStatus = f.diffStatusAfterMove
		f.diffBody = f.diffBodyAfterMove
		f.diffBodyAfterMove = ""
		f.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if isDiff {
		if diffHang {
			<-r.Context().Done()
			return
		}
		if diffDelay > 0 {
			timer := time.NewTimer(diffDelay)
			select {
			case <-timer.C:
			case <-r.Context().Done():
				timer.Stop()
				return
			}
		}
		if diffStatus != 0 && diffStatus != http.StatusOK {
			w.WriteHeader(diffStatus)
			if diffBody != "" {
				_, _ = w.Write([]byte(diffBody))
			}
			return
		}
		if diffBody == "" {
			diffBody = `{"data":[]}`
		}
		_, _ = w.Write([]byte(diffBody))
		return
	}
	if isMessage {
		if page == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(page))
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (f *fakeAgentChatDiffOpenCode) set(fn func(*fakeAgentChatDiffOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeAgentChatDiffOpenCode) snapshot() ([]fakeAgentChatDiffRequest, []fakeAgentChatDiffRequest) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeAgentChatDiffRequest(nil), f.requests...), append([]fakeAgentChatDiffRequest(nil), f.diffRequests...)
}

func TestAgentChatDiffValidatesSessionIdAndOwnership(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")

	_, err := GetAgentChatDiff(rail, db, "  ")
	if spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank session err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
	_, err = GetAgentChatDiff(rail, db, "ses_unknown")
	if spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat err = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
	}
}

func TestAgentChatDiffSelectsWholeSessionRangeSinceNewestLocationSwitch(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_5","time":{"created":5000},"type":"user","text":"Newest prompt"},
				{"id":"msg_a5","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"answer"}]},
				{"id":"msg_4","time":{"created":3000},"type":"user","text":"First after newest switch"},
				{"id":"msg_switch_2","time":{"created":2500},"type":"location-switched"},
				{"id":"msg_3","time":{"created":2000},"type":"user","text":"Before newest switch"},
				{"id":"msg_switch_1","time":{"created":1500},"type":"location-switched"},
				{"id":"msg_2","time":{"created":1400},"type":"user","text":"Before first switch"}
			],
			"cursor": {"previous":"","next":"older-token"}
		}`
		f.pages["older-token"] = `{
			"data": [
				{"id":"msg_a1","time":{"created":1200},"type":"assistant","content":[{"type":"text","text":"older answer"}]},
				{"id":"msg_1","time":{"created":1000},"type":"user","text":"Oldest prompt"}
			],
			"cursor": {"previous":"","next":""}
		}`
		f.diffBody = `{"data":[
			{"file":"pkg/b.ts","patch":"diff --git a/pkg/b.ts b/pkg/b.ts\n@@ -1 +1 @@\n-old\n+new\n","additions":1,"deletions":1,"status":"modified"},
			{"file":"empty.bin","patch":"","additions":0,"deletions":0,"status":"added"},
			{"file":"gone.txt","patch":"","additions":0,"deletions":5,"status":"deleted"},
			{"file":"moved.txt","patch":"","additions":0,"deletions":0,"status":"  renamed  "}
		]}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatDiff(rail, db, "ses_chat")
	if err != nil {
		t.Fatalf("GetAgentChatDiff: %v", err)
	}
	wantFiles := []AgentChatDiffFile{
		{File: "pkg/b.ts", Patch: "diff --git a/pkg/b.ts b/pkg/b.ts\n@@ -1 +1 @@\n-old\n+new\n", Additions: 1, Deletions: 1, Status: "modified", StatusLabel: "Modified"},
		{File: "empty.bin", Patch: "", Additions: 0, Deletions: 0, Status: "added", StatusLabel: "Added"},
		{File: "gone.txt", Patch: "", Additions: 0, Deletions: 5, Status: "deleted", StatusLabel: "Deleted"},
		{File: "moved.txt", Patch: "", Additions: 0, Deletions: 0, Status: "  renamed  ", StatusLabel: "renamed"},
	}
	if len(got.Files) != len(wantFiles) {
		t.Fatalf("files = %+v, want %+v", got.Files, wantFiles)
	}
	for i, want := range wantFiles {
		if got.Files[i] != want {
			t.Fatalf("files[%d] = %+v, want %+v", i, got.Files[i], want)
		}
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal diff: %v", err)
	}
	for _, field := range []string{`"files":[`, `"file":"pkg/b.ts"`, `"patch":"`, `"additions":1`, `"deletions":5`, `"status":"modified"`, `"statusLabel":"Modified"`, `"statusLabel":"renamed"`} {
		if !strings.Contains(string(raw), field) {
			t.Fatalf("diff JSON = %s, want %s", raw, field)
		}
	}
	if strings.Contains(string(raw), oc.password) {
		t.Fatalf("diff JSON = %s, must not contain OpenCode password", raw)
	}

	requests, diffRequests := oc.snapshot()
	messageRequests := make([]fakeAgentChatDiffRequest, 0)
	for _, req := range requests {
		if strings.HasSuffix(req.Path, "/message") {
			messageRequests = append(messageRequests, req)
		}
	}
	if len(messageRequests) != 2 {
		t.Fatalf("message requests = %+v, want 2", messageRequests)
	}
	if messageRequests[0].Query.Get("cursor") != "" || messageRequests[1].Query.Get("cursor") != "older-token" {
		t.Fatalf("message cursors = %q/%q, want empty then older-token", messageRequests[0].Query.Get("cursor"), messageRequests[1].Query.Get("cursor"))
	}
	for i, req := range messageRequests {
		if req.Path != "/api/session/ses_chat/message" || !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("message request %d = %+v, want authenticated GET /api/session/ses_chat/message", i, req)
		}
	}
	if len(diffRequests) != 1 {
		t.Fatalf("diff requests = %+v, want 1", diffRequests)
	}
	diff := diffRequests[0]
	if diff.Path != "/api/session/ses_chat/diff" || !diff.AuthOK || diff.Username != "opencode" || diff.Password != oc.password {
		t.Fatalf("diff request = %+v, want authenticated GET /api/session/ses_chat/diff", diff)
	}
	if diff.Query.Get("from") != "msg_4" || diff.Query.Get("to") != "msg_5" || diff.Query.Get("context") != "12" {
		t.Fatalf("diff query = %v, want from=msg_4 to=msg_5 context=12", diff.Query)
	}
}

func TestAgentChatDiffSendsOnlyFromWhenFromEqualsTo(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_a1","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"answer"}]},
				{"id":"msg_1","time":{"created":1000},"type":"user","text":"Only prompt"}
			],
			"cursor": {"previous":"","next":""}
		}`
		f.diffBody = `{"data":[]}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	if _, err := GetAgentChatDiff(rail, db, "ses_chat"); err != nil {
		t.Fatalf("GetAgentChatDiff: %v", err)
	}
	_, diffRequests := oc.snapshot()
	if len(diffRequests) != 1 {
		t.Fatalf("diff requests = %+v, want 1", diffRequests)
	}
	query := diffRequests[0].Query
	if query.Get("from") != "msg_1" || query.Has("to") || query.Get("context") != "12" {
		t.Fatalf("diff query = %v, want from=msg_1 no to and context=12", query)
	}
}

func TestAgentChatDiffUsesFirstUserWhenSessionNeverSwitched(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_3","time":{"created":3000},"type":"user","text":"Newest prompt"},
				{"id":"msg_a2","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"answer"}]},
				{"id":"msg_1","time":{"created":1000},"type":"user","text":"First prompt"}
			],
			"cursor": {"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	if _, err := GetAgentChatDiff(rail, db, "ses_chat"); err != nil {
		t.Fatalf("GetAgentChatDiff: %v", err)
	}
	_, diffRequests := oc.snapshot()
	if len(diffRequests) != 1 {
		t.Fatalf("diff requests = %+v, want 1", diffRequests)
	}
	query := diffRequests[0].Query
	if query.Get("from") != "msg_1" || query.Get("to") != "msg_3" || query.Get("context") != "12" {
		t.Fatalf("diff query = %v, want from=msg_1 to=msg_3 context=12", query)
	}
}

func TestAgentChatDiffReturnsEmptyFilesWithoutCallingDiffWhenNoUserFollowsNewestSwitch(t *testing.T) {
	cases := []struct {
		name string
		page string
	}{
		{
			name: "only user before switch",
			page: `{
				"data": [
					{"id":"msg_a2","time":{"created":3000},"type":"assistant","content":[{"type":"text","text":"after"}]},
					{"id":"msg_switch","time":{"created":2000},"type":"location-switched"},
					{"id":"msg_1","time":{"created":1000},"type":"user","text":"before"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		},
		{
			name: "no user messages",
			page: `{
				"data": [
					{"id":"msg_a2","time":{"created":3000},"type":"assistant","content":[{"type":"text","text":"only"}]}
				],
				"cursor": {"previous":"","next":""}
			}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatRow(t, db, "ses_chat")
			oc := newFakeAgentChatDiffOpenCode(t)
			oc.set(func(f *fakeAgentChatDiffOpenCode) {
				f.pages[""] = c.page
			})
			home := t.TempDir()
			t.Setenv("HOME", home)
			writeServiceFile(t, home, oc.server.URL, oc.password)

			got, err := GetAgentChatDiff(rail, db, "ses_chat")
			if err != nil {
				t.Fatalf("GetAgentChatDiff: %v", err)
			}
			if got.Files == nil || len(got.Files) != 0 {
				t.Fatalf("files = %#v, want non-nil empty array", got.Files)
			}
			raw, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("marshal diff: %v", err)
			}
			if string(raw) != `{"files":[]}` {
				t.Fatalf("diff JSON = %s, want {\"files\":[]}", raw)
			}
			_, diffRequests := oc.snapshot()
			if len(diffRequests) != 0 {
				t.Fatalf("diff requests = %+v, want none", diffRequests)
			}
		})
	}
}

func TestAgentChatDiffMapsOpencodeFailuresAndServiceDiscovery(t *testing.T) {
	setup := func(t *testing.T) (miso.Rail, *gorm.DB, *fakeAgentChatDiffOpenCode, string) {
		t.Helper()
		db := newSpawnTestDB(t)
		rail := miso.EmptyRail()
		seedAgentChatRow(t, db, "ses_chat")
		oc := newFakeAgentChatDiffOpenCode(t)
		oc.set(func(f *fakeAgentChatDiffOpenCode) {
			f.pages[""] = `{
				"data": [
					{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}
				],
				"cursor": {"previous":"","next":""}
			}`
		})
		home := t.TempDir()
		t.Setenv("HOME", home)
		writeServiceFile(t, home, oc.server.URL, oc.password)
		return rail, db, oc, home
	}
	cases := []struct {
		name  string
		setup func(*fakeAgentChatDiffOpenCode)
		code  string
	}{
		{name: "auth rejected", setup: func(f *fakeAgentChatDiffOpenCode) { f.diffStatus = http.StatusUnauthorized }, code: ErrCodeAgentServiceUnavailable},
		{name: "session not found", setup: func(f *fakeAgentChatDiffOpenCode) { f.diffStatus = http.StatusNotFound }, code: ErrCodeAgentSessionNotFound},
		{name: "invalid range", setup: func(f *fakeAgentChatDiffOpenCode) { f.diffStatus = http.StatusBadRequest }, code: ErrCodeAgentChatFailed},
		{name: "upstream error", setup: func(f *fakeAgentChatDiffOpenCode) { f.diffStatus = http.StatusInternalServerError }, code: ErrCodeAgentChatFailed},
		{name: "malformed json", setup: func(f *fakeAgentChatDiffOpenCode) { f.diffBody = "{not json" }, code: ErrCodeAgentChatFailed},
		{name: "missing data", setup: func(f *fakeAgentChatDiffOpenCode) { f.diffBody = `{}` }, code: ErrCodeAgentChatFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, oc, _ := setup(t)
			oc.set(c.setup)
			_, err := GetAgentChatDiff(rail, db, "ses_chat")
			if spawnErrorCode(err) != c.code {
				t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
		})
	}
	t.Run("missing service file", func(t *testing.T) {
		rail, db, _, home := setup(t)
		if err := removeServiceFile(home); err != nil {
			t.Fatalf("remove service file: %v", err)
		}
		_, err := GetAgentChatDiff(rail, db, "ses_chat")
		if spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
	})
	t.Run("network failure", func(t *testing.T) {
		rail, db, oc, home := setup(t)
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen for closed port: %v", err)
		}
		addr := listener.Addr().String()
		if err := listener.Close(); err != nil {
			t.Fatalf("close listener: %v", err)
		}
		writeServiceFile(t, home, "http://"+addr, oc.password)
		_, err = GetAgentChatDiff(rail, db, "ses_chat")
		if spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
	})
}

func TestAgentChatDiffUsesDedicatedTimeoutAndRespectsRequestCancellation(t *testing.T) {
	setup := func(t *testing.T) (miso.Rail, *gorm.DB, *fakeAgentChatDiffOpenCode) {
		t.Helper()
		db := newSpawnTestDB(t)
		rail := miso.EmptyRail()
		seedAgentChatRow(t, db, "ses_chat")
		oc := newFakeAgentChatDiffOpenCode(t)
		oc.set(func(f *fakeAgentChatDiffOpenCode) {
			f.pages[""] = `{
				"data": [
					{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}
				],
				"cursor": {"previous":"","next":""}
			}`
			f.diffBody = `{"data":[{"file":"a.go","patch":"","additions":1,"deletions":0,"status":"added"}]}`
		})
		home := t.TempDir()
		t.Setenv("HOME", home)
		writeServiceFile(t, home, oc.server.URL, oc.password)
		return rail, db, oc
	}

	t.Run("dedicated timeout exceeds short request timeout", func(t *testing.T) {
		rail, db, oc := setup(t)
		oc.set(func(f *fakeAgentChatDiffOpenCode) {
			f.diffDelay = openCodeRequestTimeout + 300*time.Millisecond
		})
		got, err := GetAgentChatDiff(rail, db, "ses_chat")
		if err != nil {
			t.Fatalf("GetAgentChatDiff: %v", err)
		}
		if len(got.Files) != 1 || got.Files[0].File != "a.go" {
			t.Fatalf("files = %+v, want delayed diff file a.go", got.Files)
		}
	})

	t.Run("canceled request context", func(t *testing.T) {
		_, db, oc := setup(t)
		oc.set(func(f *fakeAgentChatDiffOpenCode) { f.diffHang = true })
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(200*time.Millisecond, cancel)
		start := time.Now()
		_, err := GetAgentChatDiff(miso.NewRail(ctx), db, "ses_chat")
		elapsed := time.Since(start)
		if err == nil {
			t.Fatal("err = nil, want error for canceled request")
		}
		if spawnErrorCode(err) != ErrCodeAgentChatFailed {
			t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFailed)
		}
		if elapsed > time.Second {
			t.Fatalf("canceled diff request took %v, want prompt cancellation", elapsed)
		}
	})

	t.Run("request deadline exceeded", func(t *testing.T) {
		_, db, oc := setup(t)
		oc.set(func(f *fakeAgentChatDiffOpenCode) { f.diffHang = true })
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		start := time.Now()
		_, err := GetAgentChatDiff(miso.NewRail(ctx), db, "ses_chat")
		elapsed := time.Since(start)
		if err == nil {
			t.Fatal("err = nil, want error for expired request deadline")
		}
		if spawnErrorCode(err) != ErrCodeAgentChatFailed {
			t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFailed)
		}
		if elapsed > time.Second {
			t.Fatalf("expired diff request took %v, want prompt deadline handling", elapsed)
		}
	})
}
