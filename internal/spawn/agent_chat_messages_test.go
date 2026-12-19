// Seam: opencode V2 HTTP boundary — agent chat message history against an httptest fake opencode
// server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

type fakeAgentChatOpenCodeRequest struct {
	Path      string
	Query     url.Values
	Username  string
	Password  string
	AuthOK    bool
	SessionID string
	Cursor    string
}

type fakeAgentChatOpenCode struct {
	mu       sync.Mutex
	server   *httptest.Server
	password string
	requests []fakeAgentChatOpenCodeRequest
	status   int
	body     string
	pages    map[string]string
}

func newFakeAgentChatOpenCode(t *testing.T) *fakeAgentChatOpenCode {
	t.Helper()
	f := &fakeAgentChatOpenCode{password: "chat-secret", pages: map[string]string{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAgentChatOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, authOK := r.BasicAuth()
	f.mu.Lock()
	f.requests = append(f.requests, fakeAgentChatOpenCodeRequest{
		Path:     r.URL.Path,
		Query:    r.URL.Query(),
		Username: username,
		Password: password,
		AuthOK:   authOK,
		Cursor:   r.URL.Query().Get("cursor"),
	})
	status := f.status
	body := f.body
	page := ""
	if strings.HasSuffix(r.URL.Path, "/message") {
		page = f.pages[r.URL.Query().Get("cursor")]
		if page == "" && r.URL.Query().Get("cursor") == "" {
			page = f.pages[""]
		}
	}
	f.mu.Unlock()
	if status != 0 && status != http.StatusOK {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if body != "" {
		_, _ = w.Write([]byte(body))
		return
	}
	if page != "" {
		_, _ = w.Write([]byte(page))
		return
	}
	switch {
	case r.URL.Path == "/api/session":
		_, _ = w.Write([]byte(`{"data":[{"id":"ses_chat","location":{"directory":"/work"}}]}`))
		return
	case r.URL.Path == "/api/form":
		_, _ = w.Write([]byte(`{"location":{"directory":"/work"},"data":[]}`))
		return
	case strings.HasPrefix(r.URL.Path, "/api/session/") && !strings.HasSuffix(r.URL.Path, "/message"):
		id := strings.TrimPrefix(r.URL.Path, "/api/session/")
		_, _ = w.Write([]byte(`{"data":{"id":"` + id + `","location":{"directory":"/work"}}}`))
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (f *fakeAgentChatOpenCode) set(fn func(*fakeAgentChatOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func seedAgentChatRow(t *testing.T, db *gorm.DB, sessionId string) {
	t.Helper()
	if err := db.Create(&ticket.AgentChat{
		RecordId:  idutil.New(),
		SessionId: sessionId,
		Agent:     AgentOpencode,
		CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed Agent Chat %s: %v", sessionId, err)
	}
}

func TestAgentChatMessagesFollowsOpencodeDiscoveryAuthPaginationAndTextFiltering(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_4","time":{"created":4000},"type":"assistant","content":[
					{"type":"reasoning","text":"secret reasoning"},
					{"type":"text","text":"Latest answer"},
					{"type":"tool","id":"call_1","name":"shell","state":{"status":"completed"}},
					{"type":"text","text":"Part two"}
				]},
				{"id":"msg_3","time":{"created":3000},"type":"assistant","content":[
					{"type":"reasoning","text":"only thinking"}
				]},
				{"id":"msg_2","time":{"created":2000},"type":"user","text":"Hello\nworld"},
				{"id":"msg_sys","time":{"created":1500},"type":"system","text":"system note"},
				{"id":"msg_blank","time":{"created":1200},"type":"assistant","content":[{"type":"text","text":"   "}]},
				{"id":"msg_1","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"Older answer"}]}
			],
			"cursor": {"previous":"newer-token","next":"older-token"}
		}`
		f.pages["older-token"] = `{
			"data": [
				{"id":"msg_u0","time":{"created":900},"type":"user","text":"Earlier question"},
				{"id":"msg_a0","time":{"created":800},"type":"assistant","content":[{"type":"text","text":"Earlier answer"}]}
			],
			"cursor": {"previous":"unused","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	u, err := url.Parse(oc.server.URL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}
	u.Host = net.JoinHostPort("0.0.0.0", u.Port())
	writeServiceFile(t, home, u.String(), oc.password)

	first, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages first page: %v", err)
	}
	if first.SessionId != "ses_chat" {
		t.Fatalf("sessionId = %q, want ses_chat", first.SessionId)
	}
	wantMessages := []AgentChatMessage{
		{ID: "msg_1", Role: "assistant", Text: "Older answer", CreatedAt: 1000},
		{ID: "msg_2", Role: "user", Text: "Hello\nworld", CreatedAt: 2000},
		{ID: "msg_4", Role: "assistant", Text: "Latest answer\n\nPart two", CreatedAt: 4000},
	}
	if len(first.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", first.Messages, wantMessages)
	}
	for i := range wantMessages {
		if first.Messages[i] != wantMessages[i] {
			t.Fatalf("messages[%d] = %+v, want %+v", i, first.Messages[i], wantMessages[i])
		}
	}
	if first.NextCursor == nil || *first.NextCursor != "older-token" {
		t.Fatalf("nextCursor = %v, want older-token", first.NextCursor)
	}
	if first.PendingForms == nil || len(first.PendingForms) != 0 {
		t.Fatalf("pendingForms = %#v, want empty array", first.PendingForms)
	}

	second, err := GetAgentChatMessages(rail, db, "ses_chat", "older-token")
	if err != nil {
		t.Fatalf("GetAgentChatMessages older page: %v", err)
	}
	wantOlder := []AgentChatMessage{
		{ID: "msg_a0", Role: "assistant", Text: "Earlier answer", CreatedAt: 800},
		{ID: "msg_u0", Role: "user", Text: "Earlier question", CreatedAt: 900},
	}
	if len(second.Messages) != len(wantOlder) {
		t.Fatalf("older messages = %+v, want %+v", second.Messages, wantOlder)
	}
	for i := range wantOlder {
		if second.Messages[i] != wantOlder[i] {
			t.Fatalf("older messages[%d] = %+v, want %+v", i, second.Messages[i], wantOlder[i])
		}
	}
	if second.NextCursor != nil {
		t.Fatalf("older nextCursor = %q, want nil", *second.NextCursor)
	}

	oc.mu.Lock()
	rawRequests := append([]fakeAgentChatOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	requests := make([]fakeAgentChatOpenCodeRequest, 0, 2)
	for _, req := range rawRequests {
		if req.Path == "/api/session/ses_chat/message" {
			requests = append(requests, req)
		}
	}
	if len(requests) != 2 {
		t.Fatalf("message requests = %+v, want 2", requests)
	}
	for i, req := range requests {
		if req.Path != "/api/session/ses_chat/message" {
			t.Fatalf("request %d path = %q, want /api/session/ses_chat/message", i, req.Path)
		}
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request %d auth = %q/%q ok=%v, want opencode/%q", i, req.Username, req.Password, req.AuthOK, oc.password)
		}
	}
	if got := requests[0].Query.Get("cursor"); got != "" {
		t.Fatalf("first request cursor = %q, want empty", got)
	}
	if got := requests[1].Query.Get("cursor"); got != "older-token" {
		t.Fatalf("second request cursor = %q, want older-token", got)
	}
}

func TestAgentChatMessagesDiscoversServicePerOperationAndDefaultsToHttp(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	first := newFakeAgentChatOpenCode(t)
	first.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1},"type":"assistant","content":[{"type":"text","text":"from first"}]}],"cursor":{"next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, strings.TrimPrefix(first.server.URL, "http:"), first.password)
	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("first service request: %v", err)
	}
	if len(got.Messages) != 1 || got.Messages[0].Text != "from first" {
		t.Fatalf("first messages = %+v, want from first", got.Messages)
	}

	second := newFakeAgentChatOpenCode(t)
	second.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_2","time":{"created":2},"type":"assistant","content":[{"type":"text","text":"from second"}]}],"cursor":{"next":""}}`
	})
	writeServiceFile(t, home, second.server.URL, second.password)
	got, err = GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("second service request: %v", err)
	}
	if len(got.Messages) != 1 || got.Messages[0].Text != "from second" {
		t.Fatalf("second messages = %+v, want from second", got.Messages)
	}
	first.mu.Lock()
	firstCount := 0
	for _, req := range first.requests {
		if req.Path == "/api/session/ses_chat/message" {
			firstCount++
		}
	}
	first.mu.Unlock()
	second.mu.Lock()
	secondCount := 0
	for _, req := range second.requests {
		if req.Path == "/api/session/ses_chat/message" {
			secondCount++
		}
	}
	second.mu.Unlock()
	if firstCount != 1 || secondCount != 1 {
		t.Fatalf("message request counts = %d/%d, want one per discovered service", firstCount, secondCount)
	}
}

func TestAgentChatMessagesMapsValidationMissingRowAndOpencodeFailures(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	if _, err := GetAgentChatMessages(rail, db, "  ", ""); spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank session err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
	if _, err := GetAgentChatMessages(rail, db, "ses_unknown", ""); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat err = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
	}

	cases := []struct {
		name  string
		setup func(*fakeAgentChatOpenCode)
		code  string
	}{
		{
			name:  "auth rejected",
			setup: func(f *fakeAgentChatOpenCode) { f.status = http.StatusUnauthorized },
			code:  ErrCodeAgentServiceUnavailable,
		},
		{name: "session not found", setup: func(f *fakeAgentChatOpenCode) { f.status = http.StatusNotFound }, code: ErrCodeAgentSessionNotFound},
		{name: "upstream error", setup: func(f *fakeAgentChatOpenCode) { f.status = http.StatusInternalServerError }, code: ErrCodeAgentChatFailed},
		{name: "malformed json", setup: func(f *fakeAgentChatOpenCode) { f.body = "{not json" }, code: ErrCodeAgentChatFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(c.setup)
			_, err := GetAgentChatMessages(rail, db, "ses_chat", "")
			if spawnErrorCode(err) != c.code {
				t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
		})
	}

	if err := removeServiceFile(home); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	if _, err := GetAgentChatMessages(rail, db, "ses_chat", ""); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service file err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
	}
}

func removeServiceFile(home string) error {
	return os.Remove(filepath.Join(home, ".local", "state", "opencode", "service.json"))
}
