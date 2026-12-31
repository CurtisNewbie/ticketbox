// Seam: opencode V2 HTTP boundary — sending an Agent Chat message against an httptest fake
// opencode server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type fakeAgentChatSendRequest struct {
	Method   string
	Path     string
	RawQuery string
	Username string
	Password string
	AuthOK   bool
	Body     []byte
}

type fakeAgentChatSendOpenCode struct {
	mu                     sync.Mutex
	server                 *httptest.Server
	password               string
	requests               []fakeAgentChatSendRequest
	status                 int
	body                   string
	sessionStatus          int
	sessionBody            string
	modelsStatus           int
	modelsBody             string
	providersStatus        int
	providersBody          string
	modelSwitchStatus      int
	modelSwitchBody        string
	hook                   func()
	moveStatus             int
	moved                  bool
	failLocationUntilMoved bool
	afterMoveStatus        int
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
	isMove := strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/move")
	isModelList := r.Method == http.MethodGet && r.URL.Path == "/api/model"
	isProviderList := r.Method == http.MethodGet && r.URL.Path == "/api/provider"
	isModelSwitch := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") &&
		strings.HasSuffix(r.URL.Path, "/model")
	isSessionGet := r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") &&
		!strings.Contains(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/")
	f.mu.Lock()
	f.requests = append(f.requests, fakeAgentChatSendRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		RawQuery: r.URL.RawQuery,
		Username: username,
		Password: password,
		AuthOK:   authOK,
		Body:     body,
	})
	status := f.status
	respBody := f.body
	hook := f.hook
	if isMove {
		status = f.moveStatus
		respBody = ""
		if status == 0 {
			status = http.StatusNoContent
		}
		if status == http.StatusNoContent {
			f.moved = true
		}
	} else if f.failLocationUntilMoved && !f.moved {
		status = http.StatusNotFound
		respBody = agentChatLocationNotFoundBodyWithDirectory
	} else if isModelSwitch {
		status = f.modelSwitchStatus
		respBody = f.modelSwitchBody
		if status == 0 {
			status = http.StatusNoContent
		}
	} else if isModelList {
		status = f.modelsStatus
		respBody = f.modelsBody
		if status == 0 && respBody == "" {
			respBody = `{"data":[]}`
		}
	} else if isProviderList {
		status = f.providersStatus
		respBody = f.providersBody
		if status == 0 && respBody == "" {
			respBody = `{"data":[]}`
		}
	} else if isSessionGet {
		if f.sessionStatus != 0 || f.sessionBody != "" {
			status = f.sessionStatus
			respBody = f.sessionBody
		}
		if status == 0 && respBody == "" {
			respBody = `{"data":{"id":"` + strings.TrimPrefix(r.URL.Path, "/api/session/") + `","location":{"directory":""}}}`
		}
	} else if f.moved && f.afterMoveStatus != 0 {
		status = f.afterMoveStatus
		respBody = ""
	}
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
	if isMove {
		w.WriteHeader(status)
		return
	}
	if status != 0 && status != http.StatusOK {
		w.WriteHeader(status)
		if respBody != "" {
			_, _ = w.Write([]byte(respBody))
		}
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

func (f *fakeAgentChatSendOpenCode) snapshot() []fakeAgentChatSendRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeAgentChatSendRequest(nil), f.requests...)
}

func TestSendAgentChatMessagePostsSteerResumePromptAndReturnsAdmittedId(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	markAgentChatHinted(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "  Hello\nworld  ", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
		t.Fatalf("result = %+v, want sessionId ses_chat messageId msg_admitted", res)
	}
	oc.mu.Lock()
	requests := append([]fakeAgentChatSendRequest(nil), oc.requests...)
	oc.mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("requests = %+v, want session read then prompt request", requests)
	}
	if requests[0].Method != http.MethodGet || requests[0].Path != "/api/session/ses_chat" {
		t.Fatalf("session request = %s %s, want GET /api/session/ses_chat", requests[0].Method, requests[0].Path)
	}
	req := requests[1]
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

func TestSendAgentChatMessageForwardsClientMessageIdToPromptPayloads(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	markAgentChatHinted(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "  msg_client_1  ", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage plain: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
		t.Fatalf("plain result = %+v, want sessionId ses_chat messageId msg_admitted", res)
	}
	oc.mu.Lock()
	requests := append([]fakeAgentChatSendRequest(nil), oc.requests...)
	oc.requests = nil
	oc.mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("plain requests = %+v, want session read then prompt request", requests)
	}
	var plainPayload map[string]any
	if err := json.Unmarshal(requests[1].Body, &plainPayload); err != nil {
		t.Fatalf("decode plain payload %q: %v", string(requests[1].Body), err)
	}
	if plainPayload["id"] != "msg_client_1" || len(plainPayload) != 4 {
		t.Fatalf("plain payload = %#v, want trimmed id msg_client_1 with text, delivery and resume", plainPayload)
	}

	img := uploadAgentChatSendImage(t, rail, db, "client.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("client")...))
	res, err = SendAgentChatMessage(rail, db, "ses_chat", "with image", "msg_client_img", []string{img.RecordId})
	if err != nil {
		t.Fatalf("SendAgentChatMessage with image: %v", err)
	}
	if res.MessageId != "msg_admitted" {
		t.Fatalf("image result = %+v, want messageId msg_admitted", res)
	}
	oc.mu.Lock()
	requests = append([]fakeAgentChatSendRequest(nil), oc.requests...)
	oc.mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("image requests = %+v, want session read then prompt request", requests)
	}
	var imagePayload map[string]any
	if err := json.Unmarshal(requests[1].Body, &imagePayload); err != nil {
		t.Fatalf("decode image payload %q: %v", string(requests[1].Body), err)
	}
	if imagePayload["id"] != "msg_client_img" || len(imagePayload) != 5 {
		t.Fatalf("image payload = %#v, want id msg_client_img with text, delivery, resume and files", imagePayload)
	}
}

func TestSendAgentChatMessageRoutesSlashCommands(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "  /compact  ", "msg_ignored", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage /compact: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
		t.Fatalf("compact result = %+v, want sessionId ses_chat messageId msg_admitted", res)
	}
	oc.mu.Lock()
	requests := append([]fakeAgentChatSendRequest(nil), oc.requests...)
	oc.requests = nil
	oc.mu.Unlock()
	if len(requests) != 3 {
		t.Fatalf("compact requests = %+v, want session read, message anchor read then compact request", requests)
	}
	if requests[0].Method != http.MethodGet || requests[0].Path != "/api/session/ses_chat" {
		t.Fatalf("session request = %s %s, want GET /api/session/ses_chat", requests[0].Method, requests[0].Path)
	}
	if requests[1].Method != http.MethodGet || requests[1].Path != "/api/session/ses_chat/message" {
		t.Fatalf("anchor read request = %s %s, want GET /api/session/ses_chat/message", requests[1].Method, requests[1].Path)
	}
	req := requests[2]
	if req.Method != http.MethodPost || req.Path != "/api/session/ses_chat/compact" {
		t.Fatalf("compact request = %s %s, want POST /api/session/ses_chat/compact", req.Method, req.Path)
	}
	if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
		t.Fatalf("compact request auth = %q/%q ok=%v, want opencode/%q", req.Username, req.Password, req.AuthOK, oc.password)
	}
	var compactPayload map[string]any
	if err := json.Unmarshal(req.Body, &compactPayload); err != nil {
		t.Fatalf("decode compact payload %q: %v", string(req.Body), err)
	}
	if compactPayload["delivery"] != "steer" || len(compactPayload) != 1 {
		t.Fatalf("compact payload = %#v, want only delivery steer and no client message id", compactPayload)
	}

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNoContent
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
	})
	res, err = SendAgentChatMessage(rail, db, "ses_chat", "/review main...dev", "msg_ignored", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage /review: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "" {
		t.Fatalf("command result = %+v, want sessionId ses_chat with empty messageId", res)
	}
	oc.mu.Lock()
	requests = append([]fakeAgentChatSendRequest(nil), oc.requests...)
	oc.mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("command requests = %+v, want session read then command request", requests)
	}
	req = requests[1]
	if req.Method != http.MethodPost || req.Path != "/api/session/ses_chat/command" {
		t.Fatalf("command request = %s %s, want POST /api/session/ses_chat/command", req.Method, req.Path)
	}
	var commandPayload map[string]any
	if err := json.Unmarshal(req.Body, &commandPayload); err != nil {
		t.Fatalf("decode command payload %q: %v", string(req.Body), err)
	}
	if commandPayload["name"] != "review" || commandPayload["text"] != "main...dev" || commandPayload["delivery"] != "steer" {
		t.Fatalf("command payload = %#v, want name review text main...dev delivery steer", commandPayload)
	}
	if len(commandPayload) != 3 {
		t.Fatalf("command payload = %#v, want only name, text and delivery", commandPayload)
	}
}

func TestSendAgentChatMessageMapsSlashCommandFailures(t *testing.T) {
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

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "/", "", nil)
	if err != nil || res.MessageId != "msg_admitted" {
		t.Fatalf("bare slash = %+v, err %v; want normal prompt success", res, err)
	}

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = `{"_tag":"CommandNotFoundError","command":"missing","message":"Command not found"}`
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
		f.requests = nil
	})
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "/missing", "", nil)
	assertCode("missing command", err, ErrCodeAgentCommandNotFound)

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = `{"_tag":"SessionNotFoundError","sessionID":"ses_chat","message":"Session not found"}`
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
		f.requests = nil
	})
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "/review", "", nil)
	assertCode("missing command session", err, ErrCodeAgentSessionNotFound)

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusConflict
		f.body = `{"_tag":"ConflictError","message":"conflict"}`
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
		f.requests = nil
	})
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "/compact", "", nil)
	assertCode("compact conflict", err, ErrCodeAgentSendFailed)
}

func TestSendAgentChatMessageMapsValidationMissingRowAndOpencodeFailuresWithoutRetry(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	markAgentChatHinted(t, db, "ses_chat")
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
	_, err := SendAgentChatMessage(rail, db, "  ", "hello", "", nil)
	assertCode("blank session", err, ErrCodeValidationFailed)
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "  \n ", "", nil)
	assertCode("blank text", err, ErrCodeValidationFailed)
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "hello", "client_1", nil)
	assertCode("invalid message id prefix", err, ErrCodeValidationFailed)
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "hello", "msg", nil)
	assertCode("message id without underscore prefix", err, ErrCodeValidationFailed)
	_, err = SendAgentChatMessage(rail, db, "ses_unknown", "hello", "", nil)
	assertCode("missing chat row", err, ticket.ErrCodeAgentChatNotFound)
	if len(oc.requests) != 0 {
		t.Fatalf("requests before any valid send = %d, want 0", len(oc.requests))
	}

	cases := []struct {
		name         string
		setup        func(*fakeAgentChatSendOpenCode)
		code         string
		wantRequests int
	}{
		{
			name:         "auth rejected",
			setup:        func(f *fakeAgentChatSendOpenCode) { f.status = http.StatusUnauthorized },
			code:         ErrCodeAgentServiceUnavailable,
			wantRequests: 2,
		},
		{
			name:         "session not found",
			setup:        func(f *fakeAgentChatSendOpenCode) { f.status = http.StatusNotFound },
			code:         ErrCodeAgentSessionNotFound,
			wantRequests: 2,
		},
		{
			name:         "upstream error",
			setup:        func(f *fakeAgentChatSendOpenCode) { f.status = http.StatusInternalServerError },
			code:         ErrCodeAgentSendFailed,
			wantRequests: 2,
		},
		{
			name:         "malformed json",
			setup:        func(f *fakeAgentChatSendOpenCode) { f.body = "{not json" },
			code:         ErrCodeAgentSendFailed,
			wantRequests: 2,
		},
		{
			name:         "missing message id",
			setup:        func(f *fakeAgentChatSendOpenCode) { f.body = `{"data":{"id":""}}` },
			code:         ErrCodeAgentSendFailed,
			wantRequests: 2,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *fakeAgentChatSendOpenCode) {
				f.status = 0
				f.body = ""
				f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
				f.requests = nil
				c.setup(f)
			})
			_, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
			if got := spawnErrorCode(err); got != c.code {
				t.Fatalf("err = %v (code %q), want %q", err, got, c.code)
			}
			oc.mu.Lock()
			requests := len(oc.requests)
			oc.mu.Unlock()
			if requests != c.wantRequests {
				t.Fatalf("requests = %d, want exactly %d without automatic retry", requests, c.wantRequests)
			}
		})
	}

	if err := removeServiceFile(home); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
	assertCode("missing service file", err, ErrCodeAgentServiceUnavailable)

	closed := newFakeAgentChatSendOpenCode(t)
	closed.server.Close()
	writeServiceFile(t, home, closed.server.URL, closed.password)
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
	assertCode("connection refused", err, ErrCodeAgentServiceUnavailable)
}

func markAgentChatHinted(t *testing.T, db *gorm.DB, sessionId string) {
	t.Helper()
	if err := db.Model(&ticket.AgentChat{}).Where("session_id = ?", sessionId).Update("prototype_hint_sent", true).Error; err != nil {
		t.Fatalf("mark Agent Chat %s hinted: %v", sessionId, err)
	}
}

func uploadAgentChatSendImage(t *testing.T, rail miso.Rail, db *gorm.DB, filename string, data []byte) ticket.TicketImage {
	t.Helper()
	img, err := ticket.UploadImage(rail, db, ticket.UploadImageParam{Filename: filename, Data: data})
	if err != nil {
		t.Fatalf("UploadImage %q: %v", filename, err)
	}
	return img
}

func TestSendAgentChatMessageWithImagesPostsOrderedFilesDeletesStagedImagesAndReleasesLock(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	markAgentChatHinted(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	pngData := append([]byte("\x89PNG\r\n\x1a\n"), []byte("first-image")...)
	jpegData := append([]byte{0xff, 0xd8, 0xff, 0xe0}, []byte("second-image")...)
	a := uploadAgentChatSendImage(t, rail, db, "first.png", pngData)
	b := uploadAgentChatSendImage(t, rail, db, "second.jpg", jpegData)

	var lockBlocked atomic.Bool
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.hook = func() {
			acquired := make(chan struct{})
			go func() {
				unlock := ticket.LockImageLifecycle()
				unlock()
				close(acquired)
			}()
			select {
			case <-acquired:
			case <-time.After(200 * time.Millisecond):
				lockBlocked.Store(true)
			}
		}
	})

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "  Look here  ", "", []string{b.RecordId, a.RecordId})
	if err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
		t.Fatalf("result = %+v, want sessionId ses_chat messageId msg_admitted", res)
	}
	if lockBlocked.Load() {
		t.Fatal("Ticket Image lifecycle lock was held across the opencode prompt request")
	}
	oc.mu.Lock()
	requests := append([]fakeAgentChatSendRequest(nil), oc.requests...)
	oc.mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("requests = %+v, want session read then prompt request", requests)
	}
	if requests[0].Method != http.MethodGet || requests[0].Path != "/api/session/ses_chat" {
		t.Fatalf("session request = %s %s, want GET /api/session/ses_chat", requests[0].Method, requests[0].Path)
	}
	req := requests[1]
	if req.Method != http.MethodPost || req.Path != "/api/session/ses_chat/prompt" {
		t.Fatalf("request = %s %s, want POST /api/session/ses_chat/prompt", req.Method, req.Path)
	}
	var payload map[string]any
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(req.Body), err)
	}
	if payload["text"] != "Look here" || payload["delivery"] != "steer" || payload["resume"] != true {
		t.Fatalf("prompt payload = %#v, want trimmed text with delivery steer resume true", payload)
	}
	if len(payload) != 4 {
		t.Fatalf("prompt payload = %#v, want text, delivery, resume and files only", payload)
	}
	files, ok := payload["files"].([]any)
	if !ok || len(files) != 2 {
		t.Fatalf("prompt files = %#v, want two ordered files", payload["files"])
	}
	wantFiles := []struct {
		uri  string
		name string
	}{
		{"data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpegData), "second.jpg"},
		{"data:image/png;base64," + base64.StdEncoding.EncodeToString(pngData), "first.png"},
	}
	for i, want := range wantFiles {
		file, _ := files[i].(map[string]any)
		if file["uri"] != want.uri || file["name"] != want.name {
			t.Fatalf("prompt files[%d] = %#v, want uri %q name %q", i, file, want.uri, want.name)
		}
		if len(file) != 2 {
			t.Fatalf("prompt files[%d] = %#v, want only uri and name", i, file)
		}
	}
	for _, img := range []ticket.TicketImage{a, b} {
		if _, err := ticket.DownloadImage(rail, db, img.RecordId); spawnErrorCode(err) != ticket.ErrCodeTicketImageNotFound {
			t.Fatalf("staged image %s after successful send err = %v (code %q), want %q", img.RecordId, err, spawnErrorCode(err), ticket.ErrCodeTicketImageNotFound)
		}
	}
}

func TestSendAgentChatMessageImageOnlyAndSlashTextWithImagesSendNormalPrompt(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	markAgentChatHinted(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	cases := []struct {
		name     string
		text     string
		wantText string
	}{
		{name: "image only", text: "   \n ", wantText: ""},
		{name: "compact with image", text: "  /compact  ", wantText: "/compact"},
		{name: "command with image", text: " /review main...dev ", wantText: "/review main...dev"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := append([]byte("\x89PNG\r\n\x1a\n"), []byte(c.name)...)
			img := uploadAgentChatSendImage(t, rail, db, c.name+".png", data)
			oc.mu.Lock()
			oc.requests = nil
			oc.mu.Unlock()
			res, err := SendAgentChatMessage(rail, db, "ses_chat", c.text, "", []string{img.RecordId})
			if err != nil {
				t.Fatalf("SendAgentChatMessage %s: %v", c.name, err)
			}
			if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
				t.Fatalf("%s result = %+v, want sessionId ses_chat messageId msg_admitted", c.name, res)
			}
			oc.mu.Lock()
			requests := append([]fakeAgentChatSendRequest(nil), oc.requests...)
			oc.mu.Unlock()
			if len(requests) != 2 {
				t.Fatalf("%s requests = %+v, want session read then normal prompt request", c.name, requests)
			}
			req := requests[1]
			if req.Method != http.MethodPost || req.Path != "/api/session/ses_chat/prompt" {
				t.Fatalf("%s request = %s %s, want POST /api/session/ses_chat/prompt", c.name, req.Method, req.Path)
			}
			var payload map[string]any
			if err := json.Unmarshal(req.Body, &payload); err != nil {
				t.Fatalf("%s decode payload %q: %v", c.name, string(req.Body), err)
			}
			if payload["text"] != c.wantText || payload["delivery"] != "steer" || payload["resume"] != true {
				t.Fatalf("%s payload = %#v, want text %q delivery steer resume true", c.name, payload, c.wantText)
			}
			files, ok := payload["files"].([]any)
			if !ok || len(files) != 1 {
				t.Fatalf("%s payload files = %#v, want one file", c.name, payload["files"])
			}
			file, _ := files[0].(map[string]any)
			if file["uri"] != "data:image/png;base64,"+base64.StdEncoding.EncodeToString(data) || file["name"] != c.name+".png" {
				t.Fatalf("%s payload file = %#v, want data URL and filename", c.name, file)
			}
			if _, err := ticket.DownloadImage(rail, db, img.RecordId); spawnErrorCode(err) != ticket.ErrCodeTicketImageNotFound {
				t.Fatalf("%s staged image after send err = %v (code %q), want %q", c.name, err, spawnErrorCode(err), ticket.ErrCodeTicketImageNotFound)
			}
		})
	}
}

func TestSendAgentChatMessageImageValidationFailuresDoNotCallOpencode(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	fresh := uploadAgentChatSendImage(t, rail, db, "fresh.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("fresh")...))
	descImg := uploadAgentChatSendImage(t, rail, db, "desc.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("desc")...))
	commentImg := uploadAgentChatSendImage(t, rail, db, "comment.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("comment")...))
	owner, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "owner", Home: "h", Description: "d", Status: ticket.StatusDraft,
		ImageIds: []string{descImg.RecordId},
	})
	if err != nil {
		t.Fatalf("Create owner: %v", err)
	}
	if _, err := ticket.AppendCommentWithImages(rail, db, ticket.AppendCommentParam{
		RecordId: owner.RecordId, Content: "note", Source: ticket.CommentSourceUser,
		ImageIds: []string{commentImg.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}

	overLimit := make([]string, ticket.MaxTicketImages+1)
	for i := range overLimit {
		overLimit[i] = "20123456789ABCDEFGHJKMNPQR" + string(rune('A'+i))
	}
	cases := []struct {
		name string
		text string
		ids  []string
		code string
	}{
		{"blank image id", "hello", []string{"   "}, ErrCodeValidationFailed},
		{"duplicate image id", "hello", []string{fresh.RecordId, fresh.RecordId}, ErrCodeValidationFailed},
		{"over limit", "hello", overLimit, ErrCodeValidationFailed},
		{"unknown image id", "hello", []string{"20123456789ABCDEFGHJKMNPQR0"}, ticket.ErrCodeTicketImageNotFound},
		{"description image", "hello", []string{descImg.RecordId}, ErrCodeValidationFailed},
		{"comment image", "hello", []string{commentImg.RecordId}, ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := SendAgentChatMessage(rail, db, "ses_chat", c.text, "", c.ids)
			if got := spawnErrorCode(err); got != c.code {
				t.Fatalf("SendAgentChatMessage %s err = %v (code %q), want %q", c.name, err, got, c.code)
			}
		})
	}
	if len(oc.requests) != 0 {
		t.Fatalf("opencode requests after rejected sends = %d, want 0", len(oc.requests))
	}
	if got, err := ticket.DownloadImage(rail, db, fresh.RecordId); err != nil || !bytes.Equal(got.Data, append([]byte("\x89PNG\r\n\x1a\n"), []byte("fresh")...)) {
		t.Fatalf("fresh image after rejected sends = %+v, err %v; want unbound original bytes", got, err)
	}
}

func TestSendAgentChatMessagePromptFailureLeavesStagedImagesUnbound(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) { f.status = http.StatusInternalServerError })

	data := append([]byte("\x89PNG\r\n\x1a\n"), []byte("failed-send")...)
	img := uploadAgentChatSendImage(t, rail, db, "failed.png", data)

	_, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", []string{img.RecordId})
	if got := spawnErrorCode(err); got != ErrCodeAgentSendFailed {
		t.Fatalf("SendAgentChatMessage err = %v (code %q), want %q", err, got, ErrCodeAgentSendFailed)
	}
	got, err := ticket.DownloadImage(rail, db, img.RecordId)
	if err != nil || !bytes.Equal(got.Data, data) {
		t.Fatalf("staged image after failed prompt = %+v, err %v; want unbound original bytes", got, err)
	}
}

func TestSendAgentChatMessageDeletionFailureKeepsAcceptedSendSuccessful(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	if err := db.Exec(`CREATE TRIGGER fail_agent_chat_image_delete BEFORE DELETE ON ticket_image BEGIN SELECT RAISE(ABORT, 'fail delete'); END`).Error; err != nil {
		t.Fatalf("create delete trigger: %v", err)
	}
	data := append([]byte("\x89PNG\r\n\x1a\n"), []byte("keep-on-delete-failure")...)
	img := uploadAgentChatSendImage(t, rail, db, "keep.png", data)

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", []string{img.RecordId})
	if err != nil {
		t.Fatalf("SendAgentChatMessage with deletion failure: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
		t.Fatalf("result = %+v, want accepted send result", res)
	}
	got, err := ticket.DownloadImage(rail, db, img.RecordId)
	if err != nil || !bytes.Equal(got.Data, data) {
		t.Fatalf("staged image after deletion failure = %+v, err %v; want remaining unbound bytes", got, err)
	}
}
