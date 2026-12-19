// Seam: opencode V2 HTTP boundary — sending an Agent Chat message against an httptest fake
// opencode server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type fakeAgentChatSendRequest struct {
	Method   string
	Path     string
	Username string
	Password string
	AuthOK   bool
	Body     []byte
}

type fakeAgentChatSendOpenCode struct {
	mu       sync.Mutex
	server   *httptest.Server
	password string
	requests []fakeAgentChatSendRequest
	status   int
	body     string
}

func newFakeAgentChatSendOpenCode(t *testing.T) *fakeAgentChatSendOpenCode {
	t.Helper()
	f := &fakeAgentChatSendOpenCode{password: "send-secret"}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAgentChatSendOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, authOK := r.BasicAuth()
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	f.mu.Lock()
	f.requests = append(f.requests, fakeAgentChatSendRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		Username: username,
		Password: password,
		AuthOK:   authOK,
		Body:     body,
	})
	status := f.status
	respBody := f.body
	f.mu.Unlock()
	if status != 0 && status != http.StatusOK {
		w.WriteHeader(status)
		return
	}
	if respBody == "" {
		respBody = `{"data":{"id":"msg_admitted","sessionID":"ses_chat","type":"user"}}`
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(respBody))
}

func (f *fakeAgentChatSendOpenCode) set(fn func(*fakeAgentChatSendOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func TestSendAgentChatMessagePostsSteerResumePromptAndReturnsAdmittedId(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "  Hello\nworld  ")
	if err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
		t.Fatalf("result = %+v, want sessionId ses_chat messageId msg_admitted", res)
	}
	oc.mu.Lock()
	requests := append([]fakeAgentChatSendRequest(nil), oc.requests...)
	oc.mu.Unlock()
	if len(requests) != 1 {
		t.Fatalf("requests = %+v, want one prompt request", requests)
	}
	req := requests[0]
	if req.Method != http.MethodPost || req.Path != "/api/session/ses_chat/prompt" {
		t.Fatalf("request = %s %s, want POST /api/session/ses_chat/prompt", req.Method, req.Path)
	}
	if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
		t.Fatalf("request auth = %q/%q ok=%v, want opencode/%q", req.Username, req.Password, req.AuthOK, oc.password)
	}
	var payload map[string]any
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(req.Body), err)
	}
	if payload["text"] != "Hello\nworld" {
		t.Fatalf("prompt text = %#v, want trimmed Hello\\nworld", payload["text"])
	}
	if payload["delivery"] != "steer" || payload["resume"] != true {
		t.Fatalf("prompt payload = %#v, want delivery steer resume true", payload)
	}
	if _, hasID := payload["id"]; hasID {
		t.Fatalf("prompt payload = %#v, must not include an idempotency id", payload)
	}
	if len(payload) != 3 {
		t.Fatalf("prompt payload = %#v, want only text, delivery and resume", payload)
	}
}

func TestSendAgentChatMessageMapsValidationMissingRowAndOpencodeFailuresWithoutRetry(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	assertCode := func(name string, err error, want string) {
		t.Helper()
		if got := spawnErrorCode(err); got != want {
			t.Fatalf("%s err = %v (code %q), want %q", name, err, got, want)
		}
	}
	_, err := SendAgentChatMessage(rail, db, "  ", "hello")
	assertCode("blank session", err, ErrCodeValidationFailed)
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "  \n ")
	assertCode("blank text", err, ErrCodeValidationFailed)
	_, err = SendAgentChatMessage(rail, db, "ses_unknown", "hello")
	assertCode("missing chat row", err, ticket.ErrCodeAgentChatNotFound)
	if len(oc.requests) != 0 {
		t.Fatalf("requests before any valid send = %d, want 0", len(oc.requests))
	}

	cases := []struct {
		name  string
		setup func(*fakeAgentChatSendOpenCode)
		code  string
	}{
		{
			name:  "auth rejected",
			setup: func(f *fakeAgentChatSendOpenCode) { f.status = http.StatusUnauthorized },
			code:  ErrCodeAgentServiceUnavailable,
		},
		{
			name:  "session not found",
			setup: func(f *fakeAgentChatSendOpenCode) { f.status = http.StatusNotFound },
			code:  ErrCodeAgentSessionNotFound,
		},
		{
			name:  "upstream error",
			setup: func(f *fakeAgentChatSendOpenCode) { f.status = http.StatusInternalServerError },
			code:  ErrCodeAgentSendFailed,
		},
		{
			name:  "malformed json",
			setup: func(f *fakeAgentChatSendOpenCode) { f.body = "{not json" },
			code:  ErrCodeAgentSendFailed,
		},
		{
			name:  "missing message id",
			setup: func(f *fakeAgentChatSendOpenCode) { f.body = `{"data":{"id":""}}` },
			code:  ErrCodeAgentSendFailed,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *fakeAgentChatSendOpenCode) {
				f.status = 0
				f.body = ""
				f.requests = nil
				c.setup(f)
			})
			_, err := SendAgentChatMessage(rail, db, "ses_chat", "hello")
			if got := spawnErrorCode(err); got != c.code {
				t.Fatalf("err = %v (code %q), want %q", err, got, c.code)
			}
			oc.mu.Lock()
			requests := len(oc.requests)
			oc.mu.Unlock()
			if requests != 1 {
				t.Fatalf("prompt requests = %d, want exactly 1 without automatic retry", requests)
			}
		})
	}

	if err := removeServiceFile(home); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "hello")
	assertCode("missing service file", err, ErrCodeAgentServiceUnavailable)

	closed := newFakeAgentChatSendOpenCode(t)
	closed.server.Close()
	writeServiceFile(t, home, closed.server.URL, closed.password)
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "hello")
	assertCode("connection refused", err, ErrCodeAgentServiceUnavailable)
}
