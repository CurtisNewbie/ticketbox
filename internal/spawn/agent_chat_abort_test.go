// Seam: opencode V2 HTTP boundary — Agent Chat abort against an httptest fake opencode server
// discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type fakeAbortOpenCodeSession struct {
	ID        string
	ParentID  string
	Directory string
}

type fakeAbortOpenCodeRequest struct {
	Method   string
	Path     string
	RawQuery string
	Resume   string
	Username string
	Password string
	AuthOK   bool
}

type fakeAbortOpenCode struct {
	mu                       sync.Mutex
	server                   *httptest.Server
	password                 string
	requests                 []fakeAbortOpenCodeRequest
	sessions                 []fakeAbortOpenCodeSession
	active                   []string
	sessionsStatus           int
	sessionsBody             string
	activeStatus             int
	activeBody               string
	interruptStatus          int
	interruptBody            string
	interruptStatusBySession map[string]int
	interruptedBySession     map[string]bool
	inboxBodies              map[string]string
}

func newFakeAbortOpenCode(t *testing.T) *fakeAbortOpenCode {
	t.Helper()
	f := &fakeAbortOpenCode{
		password:                 "abort-secret",
		interruptStatusBySession: map[string]int{},
		interruptedBySession:     map[string]bool{},
		inboxBodies:              map[string]string{},
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAbortOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, authOK := r.BasicAuth()
	if r.Body != nil {
		_, _ = io.Copy(io.Discard, r.Body)
	}
	sessionId := ""
	if strings.HasPrefix(r.URL.Path, "/api/session/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/api/session/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 && parts[len(parts)-1] == "interrupt" {
			sessionId = strings.Join(parts[:len(parts)-1], "/")
		}
	}
	f.mu.Lock()
	f.requests = append(f.requests, fakeAbortOpenCodeRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		RawQuery: r.URL.RawQuery,
		Resume:   r.URL.Query().Get("resume"),
		Username: username,
		Password: password,
		AuthOK:   authOK,
	})
	sessions := append([]fakeAbortOpenCodeSession(nil), f.sessions...)
	active := append([]string(nil), f.active...)
	sessionsStatus := f.sessionsStatus
	sessionsBody := f.sessionsBody
	activeStatus := f.activeStatus
	activeBody := f.activeBody
	interruptStatus := f.interruptStatus
	if status := f.interruptStatusBySession[sessionId]; status != 0 {
		interruptStatus = status
	}
	interruptBody := f.interruptBody
	interrupted := true
	if value, ok := f.interruptedBySession[sessionId]; ok {
		interrupted = value
	}
	inboxBody := f.inboxBodies[sessionId]
	f.mu.Unlock()

	if !authOK || username != "opencode" || password != f.password {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/interrupt") {
		if interruptStatus != 0 && interruptStatus != http.StatusOK {
			w.WriteHeader(interruptStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if interruptBody != "" {
			_, _ = w.Write([]byte(interruptBody))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"interrupted": interrupted})
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/session" {
		if sessionsStatus != 0 && sessionsStatus != http.StatusOK {
			w.WriteHeader(sessionsStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if sessionsBody != "" {
			_, _ = w.Write([]byte(sessionsBody))
			return
		}
		data := make([]map[string]any, 0, len(sessions))
		for _, session := range sessions {
			item := map[string]any{
				"id":       session.ID,
				"location": map[string]any{"directory": session.Directory},
			}
			if session.ParentID != "" {
				item["parentID"] = session.ParentID
			}
			data = append(data, item)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/session/active" {
		if activeStatus != 0 && activeStatus != http.StatusOK {
			w.WriteHeader(activeStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if activeBody != "" {
			_, _ = w.Write([]byte(activeBody))
			return
		}
		data := make(map[string]any, len(active))
		for _, id := range active {
			data[id] = true
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		return
	}
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/inbox") {
		w.Header().Set("Content-Type", "application/json")
		body := inboxBody
		if body == "" {
			body = `{"data":[]}`
		}
		_, _ = w.Write([]byte(body))
		return
	}
	if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/session/") {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (f *fakeAbortOpenCode) set(fn func(*fakeAbortOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeAbortOpenCode) snapshot() []fakeAbortOpenCodeRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeAbortOpenCodeRequest(nil), f.requests...)
}

func (f *fakeAbortOpenCode) resetRequests() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = nil
}

func seedAbortFixture(t *testing.T, oc *fakeAbortOpenCode) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAbortOpenCode) {
		f.sessions = []fakeAbortOpenCodeSession{
			{ID: "ses_root", Directory: "/work/root"},
			{ID: "ses_child", ParentID: "ses_root", Directory: "/work/root"},
			{ID: "ses_idle", ParentID: "ses_root", Directory: "/work/root"},
			{ID: "ses_grand", ParentID: "ses_child", Directory: "/work/root"},
			{ID: "ses_other", Directory: "/work/root"},
			{ID: "ses_other_child", ParentID: "ses_other", Directory: "/work/root"},
		}
		f.inboxBodies["ses_root"] = `{"data":[{"id":"msg_queued","type":"user","delivery":"queue","payload":{"text":"Keep queued"}}]}`
	})
	return home
}

func TestAbortAgentChatInterruptsActiveRootThenDescendantsWithResumeFalse(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAbortOpenCode(t)
	seedAbortFixture(t, oc)
	oc.set(func(f *fakeAbortOpenCode) {
		f.active = []string{"ses_grand", "ses_other_child", "ses_root", "ses_child", "ses_other"}
		f.interruptedBySession = map[string]bool{
			"ses_root":  false,
			"ses_child": true,
			"ses_grand": false,
		}
	})

	res, err := AbortAgentChat(rail, db, " ses_root ")
	if err != nil {
		t.Fatalf("AbortAgentChat: %v", err)
	}
	if res.SessionId != "ses_root" || !res.Interrupted {
		t.Fatalf("result = %+v, want ses_root interrupted true", res)
	}

	requests := oc.snapshot()
	var interruptIds []string
	for _, req := range requests {
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request auth = %+v, want opencode basic auth", req)
		}
		if strings.Contains(req.Path, "/inbox") || req.Method == http.MethodDelete {
			t.Fatalf("abort request = %+v, must not touch inbox items or delete the session", req)
		}
		if req.Method == http.MethodPost && strings.HasSuffix(req.Path, "/interrupt") {
			id := strings.TrimSuffix(strings.TrimPrefix(req.Path, "/api/session/"), "/interrupt")
			interruptIds = append(interruptIds, id)
			if req.RawQuery != "resume=false" {
				t.Fatalf("interrupt query = %q, want resume=false", req.RawQuery)
			}
		}
	}
	wantOrder := []string{"ses_root", "ses_child", "ses_grand"}
	if !reflect.DeepEqual(interruptIds, wantOrder) {
		t.Fatalf("interrupt order = %v, want %v", interruptIds, wantOrder)
	}
	if len(requests) != 2+len(wantOrder) {
		t.Fatalf("requests = %+v, want session list, active lookup and %d interrupts only", requests, len(wantOrder))
	}
	for _, req := range requests[:2] {
		if req.Method != http.MethodGet || (req.Path != "/api/session" && req.Path != "/api/session/active") {
			t.Fatalf("lookup request = %+v, want GET session list/active", req)
		}
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, "ses_root")
	if err != nil {
		t.Fatalf("ObserveAgentChatSession: %v", err)
	}
	if !observed {
		t.Fatal("Agent Chat row was removed by abort")
	}
}

func TestAbortAgentChatIdleReturnsInterruptedFalseWithoutInterruptCall(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAbortOpenCode(t)
	seedAbortFixture(t, oc)
	oc.set(func(f *fakeAbortOpenCode) {
		f.active = []string{"ses_other", "ses_other_child"}
	})

	res, err := AbortAgentChat(rail, db, " ses_root ")
	if err != nil {
		t.Fatalf("AbortAgentChat: %v", err)
	}
	if res.SessionId != "ses_root" || res.Interrupted {
		t.Fatalf("result = %+v, want ses_root interrupted false", res)
	}
	requests := oc.snapshot()
	for _, req := range requests {
		if strings.HasSuffix(req.Path, "/interrupt") {
			t.Fatalf("idle abort called interrupt: %+v", req)
		}
	}
	if len(requests) != 2 {
		t.Fatalf("requests = %+v, want only session list and active lookup", requests)
	}
	if requests[0].Method != http.MethodGet || requests[0].Path != "/api/session" ||
		requests[1].Method != http.MethodGet || requests[1].Path != "/api/session/active" {
		t.Fatalf("requests = %+v, want GET session list then GET active", requests)
	}
}

func TestAbortAgentChatValidatesAndMapsFailures(t *testing.T) {
	rail := miso.EmptyRail()
	assertCode := func(t *testing.T, name string, err error, want string) {
		t.Helper()
		if got := spawnErrorCode(err); got != want {
			t.Fatalf("%s err = %v (code %q), want %q", name, err, got, want)
		}
	}

	t.Run("blank session", func(t *testing.T) {
		db := newSpawnTestDB(t)
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		_, err := AbortAgentChat(rail, db, "   ")
		assertCode(t, "blank session", err, ErrCodeValidationFailed)
		if len(oc.snapshot()) != 0 {
			t.Fatalf("requests = %+v, want none", oc.snapshot())
		}
	})

	t.Run("unknown chat", func(t *testing.T) {
		db := newSpawnTestDB(t)
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		_, err := AbortAgentChat(rail, db, "ses_unknown")
		assertCode(t, "unknown chat", err, ticket.ErrCodeAgentChatNotFound)
		if len(oc.snapshot()) != 0 {
			t.Fatalf("requests = %+v, want none", oc.snapshot())
		}
	})

	t.Run("missing service file", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		home := t.TempDir()
		t.Setenv("HOME", home)
		_, err := AbortAgentChat(rail, db, "ses_root")
		assertCode(t, "missing service file", err, ErrCodeAgentServiceUnavailable)
	})

	t.Run("unreachable service", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		oc.server.Close()
		_, err := AbortAgentChat(rail, db, "ses_root")
		assertCode(t, "unreachable service", err, ErrCodeAgentServiceUnavailable)
	})

	listCases := []struct {
		name     string
		setup    func(f *fakeAbortOpenCode)
		wantCode string
	}{
		{name: "session list unauthorized", setup: func(f *fakeAbortOpenCode) { f.sessionsStatus = http.StatusUnauthorized }, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "session list server error", setup: func(f *fakeAbortOpenCode) { f.sessionsStatus = http.StatusInternalServerError }, wantCode: ErrCodeAgentChatFailed},
		{name: "session list malformed", setup: func(f *fakeAbortOpenCode) { f.sessionsBody = `{"data":[` }, wantCode: ErrCodeAgentChatFailed},
		{name: "session list missing data", setup: func(f *fakeAbortOpenCode) { f.sessionsBody = `{}` }, wantCode: ErrCodeAgentChatFailed},
		{name: "active unauthorized", setup: func(f *fakeAbortOpenCode) { f.activeStatus = http.StatusUnauthorized }, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "active server error", setup: func(f *fakeAbortOpenCode) { f.activeStatus = http.StatusInternalServerError }, wantCode: ErrCodeAgentChatFailed},
		{name: "active malformed", setup: func(f *fakeAbortOpenCode) { f.activeBody = `{"data":` }, wantCode: ErrCodeAgentChatFailed},
		{name: "active missing data", setup: func(f *fakeAbortOpenCode) { f.activeBody = `{}` }, wantCode: ErrCodeAgentChatFailed},
		{name: "interrupt unauthorized", setup: func(f *fakeAbortOpenCode) { f.interruptStatus = http.StatusUnauthorized }, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "interrupt server error", setup: func(f *fakeAbortOpenCode) { f.interruptStatus = http.StatusInternalServerError }, wantCode: ErrCodeAgentChatFailed},
		{name: "interrupt not found", setup: func(f *fakeAbortOpenCode) { f.interruptStatus = http.StatusNotFound }, wantCode: ErrCodeAgentChatFailed},
		{name: "interrupt malformed", setup: func(f *fakeAbortOpenCode) { f.interruptBody = `{` }, wantCode: ErrCodeAgentChatFailed},
	}
	for _, c := range listCases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			seedAgentChatRow(t, db, "ses_root")
			oc := newFakeAbortOpenCode(t)
			seedAbortFixture(t, oc)
			oc.set(func(f *fakeAbortOpenCode) {
				f.active = []string{"ses_root", "ses_child", "ses_grand"}
				c.setup(f)
			})
			_, err := AbortAgentChat(rail, db, "ses_root")
			assertCode(t, c.name, err, c.wantCode)
		})
	}

	t.Run("stops on first interrupt failure", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		oc.set(func(f *fakeAbortOpenCode) {
			f.active = []string{"ses_root", "ses_child", "ses_grand"}
			f.interruptStatusBySession["ses_root"] = http.StatusInternalServerError
		})
		_, err := AbortAgentChat(rail, db, "ses_root")
		assertCode(t, "root interrupt failure", err, ErrCodeAgentChatFailed)
		var interruptIds []string
		for _, req := range oc.snapshot() {
			if strings.HasSuffix(req.Path, "/interrupt") {
				interruptIds = append(interruptIds, strings.TrimSuffix(strings.TrimPrefix(req.Path, "/api/session/"), "/interrupt"))
			}
		}
		if !reflect.DeepEqual(interruptIds, []string{"ses_root"}) {
			t.Fatalf("interrupt ids = %v, want only ses_root before stopping", interruptIds)
		}
	})

	t.Run("partial failure after root interrupted returns error", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		oc.set(func(f *fakeAbortOpenCode) {
			f.active = []string{"ses_root", "ses_child", "ses_grand"}
			f.interruptedBySession["ses_root"] = true
			f.interruptStatusBySession["ses_child"] = http.StatusBadGateway
		})
		_, err := AbortAgentChat(rail, db, "ses_root")
		assertCode(t, "descendant interrupt failure", err, ErrCodeAgentChatFailed)
		var interruptIds []string
		for _, req := range oc.snapshot() {
			if strings.HasSuffix(req.Path, "/interrupt") {
				interruptIds = append(interruptIds, strings.TrimSuffix(strings.TrimPrefix(req.Path, "/api/session/"), "/interrupt"))
			}
		}
		if !reflect.DeepEqual(interruptIds, []string{"ses_root", "ses_child"}) {
			t.Fatalf("interrupt ids = %v, want root then child before stopping", interruptIds)
		}
	})
}
