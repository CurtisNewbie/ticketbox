// Seam: opencode V2 HTTP boundary — agent chat message history against an httptest fake opencode
// server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

type fakeAgentChatOpenCodeRequest struct {
	Method    string
	Path      string
	Query     url.Values
	Username  string
	Password  string
	AuthOK    bool
	SessionID string
	Cursor    string
	Body      []byte
}

type fakeAgentChatOpenCode struct {
	mu          sync.Mutex
	server      *httptest.Server
	password    string
	requests    []fakeAgentChatOpenCodeRequest
	status      int
	body        string
	sessionDir  string
	pages       map[string]string
	messages    map[string]map[string]string
	inboxBodies map[string]string
	inboxStatus int
	inboxBody   string

	inboxDeleteStatus int
	inboxDeleteBody   string

	messageStatus int
	messageBody   string

	singleMessageStatus int
	singleMessageBody   string
	pageStatusByCursor  map[string]int
	pageBodyByCursor    map[string]string
	sessionListBody     string
	rootOutcomes        map[string]string
	rootReverts         map[string]string
	messageDelay        time.Duration
	messageInFlight     int32
	messageMaxInFlight  int32

	persistLocationFailureAfterMove bool
}

func newFakeAgentChatOpenCode(t *testing.T) *fakeAgentChatOpenCode {
	t.Helper()
	f := &fakeAgentChatOpenCode{
		password:           "chat-secret",
		pages:              map[string]string{},
		messages:           map[string]map[string]string{},
		inboxBodies:        map[string]string{},
		pageStatusByCursor: map[string]int{},
		pageBodyByCursor:   map[string]string{},
		rootOutcomes:       map[string]string{},
		rootReverts:        map[string]string{},
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAgentChatOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, authOK := r.BasicAuth()
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	isMove := strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/move")
	f.mu.Lock()
	f.requests = append(f.requests, fakeAgentChatOpenCodeRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		Query:    r.URL.Query(),
		Username: username,
		Password: password,
		AuthOK:   authOK,
		Cursor:   r.URL.Query().Get("cursor"),
		Body:     body,
	})
	if isMove {
		if !f.persistLocationFailureAfterMove {
			f.status = 0
			f.body = ""
			f.messageStatus = 0
			f.messageBody = ""
			f.inboxStatus = 0
			f.inboxBody = ""
			f.inboxDeleteStatus = 0
			f.inboxDeleteBody = ""
			f.singleMessageStatus = 0
			f.singleMessageBody = ""
			f.pageStatusByCursor = map[string]int{}
			f.pageBodyByCursor = map[string]string{}
		}
		f.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	status := f.status
	bodyText := f.body
	sessionListBody := f.sessionListBody
	page := ""
	messageDelay := time.Duration(0)
	singleMessage := ""
	singleMessagePath := false
	singleMessageSessionId := ""
	singleMessageId := ""
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/")
		if len(parts) == 3 && parts[1] == "message" {
			singleMessagePath = true
			singleMessageSessionId = parts[0]
			singleMessageId = parts[2]
		}
	}
	if singleMessagePath && status == 0 && bodyText == "" {
		if f.singleMessageStatus != 0 {
			status = f.singleMessageStatus
		}
		if f.singleMessageBody != "" {
			bodyText = f.singleMessageBody
		}
		if status == 0 && bodyText == "" {
			if messageBody := f.messages[singleMessageSessionId][singleMessageId]; messageBody != "" {
				singleMessage = `{"data":` + messageBody + `}`
			} else {
				status = http.StatusNotFound
				bodyText = `{"_tag":"MessageNotFoundError"}`
			}
		}
	}
	inboxBody := ""
	inboxPath := strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/inbox")
	inboxDeletePath := strings.HasPrefix(r.URL.Path, "/api/session/") && strings.Contains(r.URL.Path, "/inbox/")
	if inboxPath {
		if f.inboxStatus != 0 {
			status = f.inboxStatus
		}
		if f.inboxBody != "" {
			bodyText = f.inboxBody
		}
		sessionId := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/inbox")
		inboxBody = f.inboxBodies[sessionId]
		if inboxBody == "" {
			inboxBody = `{"data":[]}`
		}
	}
	if inboxDeletePath {
		if f.inboxDeleteStatus != 0 {
			status = f.inboxDeleteStatus
		}
		if f.inboxDeleteBody != "" {
			bodyText = f.inboxDeleteBody
		}
	}
	if strings.HasSuffix(r.URL.Path, "/message") {
		if f.messageStatus != 0 {
			status = f.messageStatus
		}
		if f.messageBody != "" {
			bodyText = f.messageBody
		}
		if cursorStatus := f.pageStatusByCursor[r.URL.Query().Get("cursor")]; cursorStatus != 0 {
			status = cursorStatus
		}
		if cursorBody := f.pageBodyByCursor[r.URL.Query().Get("cursor")]; cursorBody != "" {
			bodyText = cursorBody
		}
		page = f.pages[r.URL.Query().Get("cursor")]
		if page == "" && r.URL.Query().Get("cursor") == "" {
			page = f.pages[""]
		}
		messageDelay = f.messageDelay
	}
	f.mu.Unlock()
	if !strings.HasSuffix(r.URL.Path, "/message") {
		messageDelay = 0
	}
	if status != 0 && status != http.StatusOK {
		w.WriteHeader(status)
		if bodyText != "" {
			_, _ = w.Write([]byte(bodyText))
		}
		return
	}
	if inboxDeletePath {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if bodyText != "" {
		_, _ = w.Write([]byte(bodyText))
		return
	}
	if page != "" {
		current := atomic.AddInt32(&f.messageInFlight, 1)
		for {
			peak := atomic.LoadInt32(&f.messageMaxInFlight)
			if current <= peak || atomic.CompareAndSwapInt32(&f.messageMaxInFlight, peak, current) {
				break
			}
		}
		if messageDelay > 0 {
			time.Sleep(messageDelay)
		}
		atomic.AddInt32(&f.messageInFlight, -1)
		_, _ = w.Write([]byte(page))
		return
	}
	if singleMessage != "" {
		_, _ = w.Write([]byte(singleMessage))
		return
	}
	if inboxPath {
		_, _ = w.Write([]byte(inboxBody))
		return
	}
	switch {
	case r.URL.Path == "/api/session":
		if sessionListBody != "" {
			_, _ = w.Write([]byte(sessionListBody))
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"ses_chat","location":{"directory":"/work"}}]}`))
		return
	case r.URL.Path == "/api/command":
		_, _ = w.Write([]byte(`{"data":[{"name":"review","description":"Review changes"}]}`))
		return
	case r.URL.Path == "/api/form":
		_, _ = w.Write([]byte(`{"location":{"directory":"/work"},"data":[]}`))
		return
	case r.URL.Path == "/api/permission/request":
		_, _ = w.Write([]byte(`{"location":{"directory":"/work"},"data":[]}`))
		return
	case strings.HasPrefix(r.URL.Path, "/api/session/") && !strings.HasSuffix(r.URL.Path, "/message") && !singleMessagePath:
		id := strings.TrimPrefix(r.URL.Path, "/api/session/")
		dir := "/work"
		outcome := ""
		f.mu.Lock()
		if f.sessionDir != "" {
			dir = f.sessionDir
		}
		outcome = f.rootOutcomes[id]
		revert := f.rootReverts[id]
		f.mu.Unlock()
		revertField := ""
		if revert != "" {
			revertField = `,"revert":{"messageID":"` + revert + `"}`
		}
		_, _ = w.Write([]byte(`{"data":{"id":"` + id + `","location":{"directory":"` + dir + `"},"outcome":"` + outcome + `"` + revertField + `}}`))
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (f *fakeAgentChatOpenCode) set(fn func(*fakeAgentChatOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeAgentChatOpenCode) snapshotRequests() []fakeAgentChatOpenCodeRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeAgentChatOpenCodeRequest(nil), f.requests...)
}

func testAgentChatPNG(body string) []byte {
	return append([]byte("\x89PNG\r\n\x1a\n"), []byte(body)...)
}

func testAgentChatJPEG(body string) []byte {
	return append([]byte{0xff, 0xd8, 0xff, 0xe0}, []byte(body)...)
}

func testAgentChatGIF(body string) []byte {
	return append([]byte("GIF89a"), []byte(body)...)
}

func testAgentChatWebP(body string) []byte {
	return append([]byte("RIFF\x10\x00\x00\x00WEBPVP8 "), []byte(body)...)
}

func encodeAgentChatImageTestBytes(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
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
		{ID: "msg_1", Role: "assistant", Text: "Older answer", CreatedAt: 1000, Parts: []AgentChatPart{{Type: "text", Text: "Older answer"}}},
		{ID: "msg_2", Role: "user", Text: "Hello\nworld", CreatedAt: 2000},
		{ID: "msg_4", Role: "assistant", Text: "Latest answer\n\nPart two", CreatedAt: 4000, Parts: []AgentChatPart{
			{Type: "text", Text: "Latest answer"},
			{Type: "tool", ID: "call_1", Name: "shell", Status: "completed", StatusLabel: "Completed", Input: map[string]any{}},
			{Type: "text", Text: "Part two"},
		}},
	}
	if len(first.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", first.Messages, wantMessages)
	}
	for i := range wantMessages {
		if !reflect.DeepEqual(first.Messages[i], wantMessages[i]) {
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
		{ID: "msg_a0", Role: "assistant", Text: "Earlier answer", CreatedAt: 800, Parts: []AgentChatPart{{Type: "text", Text: "Earlier answer"}}},
		{ID: "msg_u0", Role: "user", Text: "Earlier question", CreatedAt: 900},
	}
	if len(second.Messages) != len(wantOlder) {
		t.Fatalf("older messages = %+v, want %+v", second.Messages, wantOlder)
	}
	for i := range wantOlder {
		if !reflect.DeepEqual(second.Messages[i], wantOlder[i]) {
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

func TestAgentChatMessagesReportsRootInterruptedOutcomeOnEveryPage(t *testing.T) {
	decodeInterrupted := func(t *testing.T, snapshot AgentChatMessages) bool {
		t.Helper()
		raw, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatalf("marshal snapshot: %v", err)
		}
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Fatalf("unmarshal snapshot %s: %v", raw, err)
		}
		value, ok := payload["interrupted"]
		if !ok {
			t.Fatalf("snapshot JSON = %s, missing interrupted field", raw)
		}
		if string(value) == "null" {
			t.Fatalf("snapshot JSON = %s, interrupted must be non-null boolean", raw)
		}
		var interrupted bool
		if err := json.Unmarshal(value, &interrupted); err != nil {
			t.Fatalf("interrupted %s: %v, want boolean", value, err)
		}
		return interrupted
	}
	cases := []struct {
		name            string
		outcome         string
		sessionListBody string
		want            bool
	}{
		{name: "root interrupted", outcome: "interrupted", want: true},
		{name: "empty outcome", outcome: "", want: false},
		{name: "succeeded outcome", outcome: "succeeded", want: false},
		{name: "failed outcome", outcome: "failed", want: false},
		{
			name:            "descendant interrupted only",
			outcome:         "succeeded",
			sessionListBody: `{"data":[{"id":"ses_chat","location":{"directory":"/work"},"outcome":"succeeded"},{"id":"ses_child","parentID":"ses_chat","location":{"directory":"/work"},"outcome":"interrupted"}]}`,
			want:            false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatRow(t, db, "ses_chat")
			oc := newFakeAgentChatOpenCode(t)
			oc.set(func(f *fakeAgentChatOpenCode) {
				f.rootOutcomes["ses_chat"] = c.outcome
				f.sessionListBody = c.sessionListBody
				f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"Answer"}]}],"cursor":{"previous":"","next":"older-token"}}`
				f.pages["older-token"] = `{"data":[{"id":"msg_0","time":{"created":500},"type":"user","text":"Question"}],"cursor":{"previous":"","next":""}}`
			})
			home := t.TempDir()
			t.Setenv("HOME", home)
			writeServiceFile(t, home, oc.server.URL, oc.password)

			first, err := GetAgentChatMessages(rail, db, "ses_chat", "")
			if err != nil {
				t.Fatalf("GetAgentChatMessages first page: %v", err)
			}
			if len(first.Messages) != 1 || first.Messages[0].ID != "msg_1" || first.NextCursor == nil || *first.NextCursor != "older-token" {
				t.Fatalf("first page = %+v, want msg_1 and older-token cursor", first)
			}
			if got := decodeInterrupted(t, first); got != c.want {
				t.Fatalf("first page interrupted = %v, want %v", got, c.want)
			}

			older, err := GetAgentChatMessages(rail, db, "ses_chat", "older-token")
			if err != nil {
				t.Fatalf("GetAgentChatMessages older page: %v", err)
			}
			if len(older.Messages) != 1 || older.Messages[0].ID != "msg_0" || older.NextCursor != nil {
				t.Fatalf("older page = %+v, want msg_0 and no cursor", older)
			}
			if got := decodeInterrupted(t, older); got != c.want {
				t.Fatalf("older page interrupted = %v, want %v", got, c.want)
			}
		})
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

func TestAgentChatMessagesDerivesDismissedQuestionFormAndIgnoresOtherQuestionParts(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_mixed","time":{"created":3000},"type":"assistant","content":[
					{"type":"text","text":"Some answer"},
					{"type":"tool","id":"call_error_other","name":"question","time":{"created":2100},"state":{"status":"error","input":{"questions":[{"header":"Other","question":"Failed?"}]},"error":{"type":"unknown","message":"boom"}}},
					{"type":"tool","id":"call_running","name":"question","time":{"created":2200},"state":{"status":"running","input":{"questions":[{"header":"Run","question":"Running?"}]}}},
					{"type":"tool","id":"call_pending","name":"question","time":{"created":2250},"state":{"status":"pending","input":""}},
					{"type":"tool","id":"call_malformed_missing","name":"question","time":{"created":2300},"state":{"status":"completed","input":{},"metadata":{"answers":[["x"]]}}},
					{"type":"tool","id":"call_malformed_type","name":"question","time":{"created":2350},"state":{"status":"completed","input":{"questions":"not an array"},"metadata":{"answers":[["x"]]}}},
					{"type":"tool","id":"call_malformed_empty","name":"question","time":{"created":2400},"state":{"status":"completed","input":{"questions":[]},"metadata":{"answers":[]}}},
					{"type":"tool","id":"call_non_question","name":"shell","time":{"created":2450},"state":{"status":"error","error":{"type":"aborted","message":"nope"}}}
				]},
				{"id":"msg_dismissed","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_dismissed","name":"question","time":{"created":2500},"state":{"status":"error","input":{"questions":[{"header":"Dismissed header","question":"Dismissed prompt?"},{"header":"","question":"Second prompt?"}]},"error":{"type":"aborted","message":"The user dismissed this question"}}}
				]}
			],
			"cursor": {"previous":"","next":""}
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

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	wantMessages := []AgentChatMessage{
		{ID: "msg_dismissed", Role: "assistant", Text: "", CreatedAt: 2000},
		{ID: "msg_mixed", Role: "assistant", Text: "Some answer", CreatedAt: 3000, Parts: []AgentChatPart{
			{Type: "text", Text: "Some answer"},
			{Type: "tool", ID: "call_non_question", Name: "shell", Status: "failed", StatusLabel: "Failed", Input: map[string]any{}, Error: "nope", CreatedAt: 2450},
		}},
	}
	if len(got.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want dismissed anchor and mixed assistant only", got.Messages)
	}
	for i := range wantMessages {
		if !reflect.DeepEqual(got.Messages[i], wantMessages[i]) {
			t.Fatalf("messages[%d] = %+v, want %+v", i, got.Messages[i], wantMessages[i])
		}
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	if !strings.Contains(string(raw), `"settledForms":[{`) {
		t.Fatalf("snapshot JSON = %s, want settledForms array with dismissed form", raw)
	}
	if strings.Contains(string(raw), "call_error_other") || strings.Contains(string(raw), "call_running") ||
		strings.Contains(string(raw), "call_pending") || strings.Contains(string(raw), "call_malformed") {
		t.Fatalf("snapshot JSON = %s, must omit ignored question parts", raw)
	}
	settled := decodeSettledFormsJSON(t, got)
	if len(settled) != 1 {
		t.Fatalf("settledForms = %+v, want only aborted question form", settled)
	}
	form := settled[0]
	if form.ID != "call_dismissed" || form.MessageId != "msg_dismissed" || form.CreatedAt != 2500 || form.Status != "dismissed" || form.StatusLabel != "Dismissed" {
		t.Fatalf("settled form = %+v, want call_dismissed dismissed on msg_dismissed", form)
	}
	if len(form.Questions) != 2 ||
		form.Questions[0].Title != "Dismissed header" || form.Questions[0].Prompt != "Dismissed prompt?" ||
		form.Questions[0].Answers == nil || len(form.Questions[0].Answers) != 0 ||
		form.Questions[1].Title != "" || form.Questions[1].Prompt != "Second prompt?" ||
		form.Questions[1].Answers == nil || len(form.Questions[1].Answers) != 0 {
		t.Fatalf("settled questions = %+v, want dismissed questions with empty non-null answer arrays", form.Questions)
	}
}

func TestAgentChatMessagesMapsCompactionMessagesAndDropsBlankSummaries(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_after","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"After compaction"}]},
				{"id":"msg_comp","time":{"created":3500},"type":"compaction","status":"completed","reason":"manual","summary":"<template>\n## Summary\n\nKept **details**\n</template>","model":{"id":"m","providerID":"p"},"tokens":{"input":10},"cost":1},
				{"id":"msg_comp_failed","time":{"created":3200},"type":"compaction","status":"failed","summary":"Failed summary"},
				{"id":"msg_comp_blank","time":{"created":3000},"type":"compaction","status":"completed","summary":"   "},
				{"id":"msg_comp_wrapper_only","time":{"created":2800},"type":"compaction","status":"completed","summary":"<template>   </template>"},
				{"id":"msg_comp_missing","time":{"created":2500},"type":"compaction","status":"completed"},
				{"id":"msg_user","time":{"created":2000},"type":"user","text":"Before compaction"}
			],
			"cursor": {"previous":"newer-token","next":"older-token"}
		}`
		f.pages["older-token"] = `{
			"data": [
				{"id":"msg_old_comp","time":{"created":900},"type":"compaction","status":"completed","summary":"Older summary"},
				{"id":"msg_old_user","time":{"created":800},"type":"user","text":"Older prompt"}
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
	wantMessages := []AgentChatMessage{
		{ID: "msg_user", Role: "user", Text: "Before compaction", CreatedAt: 2000},
		{ID: "msg_comp", Role: "compaction", Text: "## Summary\n\nKept **details**", CreatedAt: 3500},
		{ID: "msg_after", Role: "assistant", Text: "After compaction", CreatedAt: 4000, Parts: []AgentChatPart{{Type: "text", Text: "After compaction"}}},
	}
	if len(first.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", first.Messages, wantMessages)
	}
	for i := range wantMessages {
		if !reflect.DeepEqual(first.Messages[i], wantMessages[i]) {
			t.Fatalf("messages[%d] = %+v, want %+v", i, first.Messages[i], wantMessages[i])
		}
	}

	older, err := GetAgentChatMessages(rail, db, "ses_chat", "older-token")
	if err != nil {
		t.Fatalf("GetAgentChatMessages older page: %v", err)
	}
	wantOlder := []AgentChatMessage{
		{ID: "msg_old_user", Role: "user", Text: "Older prompt", CreatedAt: 800},
		{ID: "msg_old_comp", Role: "compaction", Text: "Older summary", CreatedAt: 900},
	}
	if len(older.Messages) != len(wantOlder) {
		t.Fatalf("older messages = %+v, want %+v", older.Messages, wantOlder)
	}
	for i := range wantOlder {
		if !reflect.DeepEqual(older.Messages[i], wantOlder[i]) {
			t.Fatalf("older messages[%d] = %+v, want %+v", i, older.Messages[i], wantOlder[i])
		}
	}
}

func TestAgentChatMessagesExtractsInlineImagesInOrderFiltersAndCarriesPageCursor(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	encode := func(value string) string {
		return base64.StdEncoding.EncodeToString([]byte(value))
	}
	pngOne := testAgentChatPNG("PNG-ONE")
	webPTwo := testAgentChatWebP("WEBP-TWO")
	gifThree := testAgentChatGIF("GIF-THREE")
	oldJPEG := testAgentChatJPEG("OLD-JPEG")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_latest","time":{"created":2000},"type":"user","text":"See [image1] [image2] [image3]","files":[
					{"data":"` + encodeAgentChatImageTestBytes(pngOne) + `","mime":"image/png","name":"one.png","mention":"file"},
					{"data":"` + encode("PDF") + `","mime":"application/pdf","name":"doc.pdf"},
					{"data":"` + encode("SVG") + `","mime":"image/svg+xml","name":"icon.svg"},
					{"data":"!!!not-base64","mime":"image/jpeg","name":"bad.jpg"},
					{"data":"` + encodeAgentChatImageTestBytes(webPTwo) + `","mime":"image/webp","filename":"two.webp"},
					{"data":"` + encodeAgentChatImageTestBytes(gifThree) + `","mime":"image/gif"}
				]}
			],
			"cursor": {"previous":"","next":"older-token"}
		}`
		f.pages["older-token"] = `{
			"data": [
				{"id":"msg_old","time":{"created":1000},"type":"user","text":"","files":[
					{"data":"` + encodeAgentChatImageTestBytes(oldJPEG) + `","mime":"image/jpeg","name":"old.jpg"}
				]}
			],
			"cursor": {"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	latest, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages latest: %v", err)
	}
	latestRaw, err := json.Marshal(latest)
	if err != nil {
		t.Fatalf("marshal latest: %v", err)
	}
	for _, excluded := range []string{`"files"`, "data:image", encodeAgentChatImageTestBytes(pngOne), encodeAgentChatImageTestBytes(webPTwo), encodeAgentChatImageTestBytes(gifThree), "doc.pdf", "icon.svg", "bad.jpg"} {
		if strings.Contains(string(latestRaw), excluded) {
			t.Fatalf("snapshot JSON = %s, must omit %q", latestRaw, excluded)
		}
	}
	latestMessages := decodeAgentChatMessagesJSON(t, latest).Messages
	if len(latestMessages) != 1 || latestMessages[0].ID != "msg_latest" || latestMessages[0].Text != "See [image1] [image2] [image3]" {
		t.Fatalf("latest messages = %+v, want msg_latest with unchanged placeholder text", latestMessages)
	}
	latestImages := decodeAgentChatImagesJSON(t, latestMessages[0].Images)
	if len(latestImages) != 3 {
		t.Fatalf("latest images = %+v, want 3 previewable images in file order", latestImages)
	}
	wantImages := []agentChatImageJSON{
		{ID: "msg_latest:0", Filename: "one.png", ContentType: ticket.ImageTypePNG, Size: int64(len(pngOne))},
		{ID: "msg_latest:1", Filename: "two.webp", ContentType: ticket.ImageTypeWebP, Size: int64(len(webPTwo))},
		{ID: "msg_latest:2", Filename: "image.gif", ContentType: ticket.ImageTypeGIF, Size: int64(len(gifThree))},
	}
	for i, want := range wantImages {
		got := latestImages[i]
		if got.ID != want.ID || got.Filename != want.Filename || got.ContentType != want.ContentType || got.Size != want.Size {
			t.Fatalf("latest images[%d] = %+v, want %+v", i, got, want)
		}
		assertAgentChatImageURL(t, got.Url, "ses_chat", "msg_latest", i, "", false)
	}

	older, err := GetAgentChatMessages(rail, db, "ses_chat", "older-token")
	if err != nil {
		t.Fatalf("GetAgentChatMessages older: %v", err)
	}
	olderMessages := decodeAgentChatMessagesJSON(t, older).Messages
	if len(olderMessages) != 1 || olderMessages[0].ID != "msg_old" || olderMessages[0].Text != "Images sent" {
		t.Fatalf("older messages = %+v, want msg_old with Images sent", olderMessages)
	}
	olderImages := decodeAgentChatImagesJSON(t, olderMessages[0].Images)
	if len(olderImages) != 1 {
		t.Fatalf("older images = %+v, want one image", olderImages)
	}
	wantOld := agentChatImageJSON{ID: "msg_old:0", Filename: "old.jpg", ContentType: ticket.ImageTypeJPEG, Size: int64(len(oldJPEG))}
	gotOld := olderImages[0]
	if gotOld.ID != wantOld.ID || gotOld.Filename != wantOld.Filename || gotOld.ContentType != wantOld.ContentType || gotOld.Size != wantOld.Size {
		t.Fatalf("older images[0] = %+v, want %+v", gotOld, wantOld)
	}
	assertAgentChatImageURL(t, gotOld.Url, "ses_chat", "msg_old", 0, "older-token", false)
}

func TestAgentChatMessagesDetectsImageTypeFromBytesAndIgnoresInvalidFiles(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	pngBytes := testAgentChatPNG("MISLABELLED-PNG")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_images","time":{"created":1000},"type":"user","text":"[image1]","files":[
					{"data":"` + encodeAgentChatImageTestBytes([]byte("not an image")) + `","mime":"image/png","name":"fake.png"},
					{"uri":"data:image/png;base64,","name":"empty.png"},
					{"data":"` + encodeAgentChatImageTestBytes(pngBytes) + `","name":"missing-mime.png"},
					{"mime":"image/png","name":"missing-data.png"},
					{"name":"bare.png"},
					{"uri":"https://example.com/remote.png","name":"remote.png"},
					{"data":"` + encodeAgentChatImageTestBytes(pngBytes) + `","mime":"image/jpeg"}
				]}
			],
			"cursor": {"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	messages := decodeAgentChatMessagesJSON(t, got).Messages
	if len(messages) != 1 || messages[0].ID != "msg_images" {
		t.Fatalf("messages = %+v, want msg_images", messages)
	}
	images := decodeAgentChatImagesJSON(t, messages[0].Images)
	if len(images) != 1 {
		t.Fatalf("images = %+v, want only the detected PNG", images)
	}
	image := images[0]
	if image.ID != "msg_images:0" || image.Filename != "image.png" || image.ContentType != ticket.ImageTypePNG || image.Size != int64(len(pngBytes)) {
		t.Fatalf("image = %+v, want msg_images:0 image.png image/png %d", image, len(pngBytes))
	}
	assertAgentChatImageURL(t, image.Url, "ses_chat", "msg_images", 0, "", false)
}

func TestAgentChatMessagesMapsQueuedMessageImagesWithQueuedUrl(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	queuedPNG := testAgentChatPNG("QUEUED-PNG")
	queuedGIF := testAgentChatGIF("QUEUED-GIF")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[],"cursor":{"previous":"","next":""}}`
		f.inboxBodies["ses_chat"] = `{
			"data": [
				{"id":"inq_img","type":"user","time":{"created":1000},"payload":{"text":"Queued [image1]","files":[
					{"data":"` + encodeAgentChatImageTestBytes(queuedPNG) + `","mime":"image/png","name":"queued.png"},
					{"data":"` + encodeAgentChatImageTestBytes([]byte("PDF")) + `","mime":"application/pdf","name":"doc.pdf"},
					{"uri":"data:image/gif;base64,` + encodeAgentChatImageTestBytes(queuedGIF) + `","filename":"queued.gif"}
				]}}
			]
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	queued := decodeAgentChatMessagesJSON(t, got).QueuedMessages
	if len(queued) != 1 || queued[0].ID != "inq_img" || queued[0].Text != "Queued [image1]" {
		t.Fatalf("queuedMessages = %+v, want inq_img with unchanged text", queued)
	}
	images := decodeAgentChatImagesJSON(t, queued[0].Images)
	if len(images) != 2 {
		t.Fatalf("queued images = %+v, want 2 previewable images in order", images)
	}
	want := []agentChatImageJSON{
		{ID: "inq_img:0", Filename: "queued.png", ContentType: ticket.ImageTypePNG, Size: int64(len(queuedPNG))},
		{ID: "inq_img:1", Filename: "queued.gif", ContentType: ticket.ImageTypeGIF, Size: int64(len(queuedGIF))},
	}
	for i, expected := range want {
		image := images[i]
		if image.ID != expected.ID || image.Filename != expected.Filename || image.ContentType != expected.ContentType || image.Size != expected.Size {
			t.Fatalf("queued images[%d] = %+v, want %+v", i, image, expected)
		}
		assertAgentChatImageURL(t, image.Url, "ses_chat", "inq_img", i, "", true)
	}
}

func TestGetAgentChatImageFetchesIndexedPreviewableImageFromSentMessage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	encode := func(value string) string {
		return base64.StdEncoding.EncodeToString([]byte(value))
	}
	firstPNG := testAgentChatPNG("FIRST-PNG")
	secondJPEG := testAgentChatJPEG("SECOND-JPEG")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.messages["ses_chat"] = map[string]string{
			"msg_user": `{"id":"msg_user","time":{"created":1000},"type":"user","text":"[image1] [image2]","files":[
					{"data":"` + encodeAgentChatImageTestBytes(firstPNG) + `","mime":"image/png","name":"first.png"},
					{"data":"!!!broken","mime":"image/png","name":"broken.png"},
					{"data":"` + encode("PDF") + `","mime":"application/pdf","name":"doc.pdf"},
					{"data":"` + encodeAgentChatImageTestBytes(secondJPEG) + `","mime":"image/jpeg","filename":"second.jpg"}
				]}`,
		}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	first, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_user", Index: "0"})
	if err != nil {
		t.Fatalf("GetAgentChatImage index 0: %v", err)
	}
	if first.Filename != "first.png" || first.ContentType != ticket.ImageTypePNG || string(first.Data) != string(firstPNG) {
		t.Fatalf("index 0 image = %+v, want first.png image/png %q", first, firstPNG)
	}
	second, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_user", Index: "1"})
	if err != nil {
		t.Fatalf("GetAgentChatImage index 1: %v", err)
	}
	if second.Filename != "second.jpg" || second.ContentType != ticket.ImageTypeJPEG || string(second.Data) != string(secondJPEG) {
		t.Fatalf("index 1 image = %+v, want second.jpg image/jpeg %q", second, secondJPEG)
	}
	oc.mu.Lock()
	requests := append([]fakeAgentChatOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	messageRequests := 0
	pageRequests := 0
	for _, req := range requests {
		if req.Path == "/api/session/ses_chat/message/msg_user" {
			messageRequests++
		}
		if req.Path == "/api/session/ses_chat/message" {
			pageRequests++
		}
	}
	if messageRequests != 2 {
		t.Fatalf("single message requests = %d, want one per image fetch", messageRequests)
	}
	if pageRequests != 0 {
		t.Fatalf("message page requests = %d, want 0", pageRequests)
	}
}

func TestGetAgentChatImageFetchesIndexedImageFromQueuedInboxItem(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	sentPNG := testAgentChatPNG("SENT-PNG")
	queuedPNG := testAgentChatPNG("QUEUED-PNG")
	queuedWebP := testAgentChatWebP("QUEUED-WEBP")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_other","time":{"created":1000},"type":"user","text":"x","files":[{"data":"` + encodeAgentChatImageTestBytes(sentPNG) + `","mime":"image/png","name":"sent.png"}]}],"cursor":{"previous":"","next":""}}`
		f.inboxBodies["ses_chat"] = `{
			"data": [
				{"id":"inq_img","type":"user","time":{"created":2000},"payload":{"text":"","files":[
					{"uri":"data:image/png;base64,` + encodeAgentChatImageTestBytes(queuedPNG) + `","name":"queued.png"},
					{"uri":"data:image/webp;base64,` + encodeAgentChatImageTestBytes(queuedWebP) + `","name":"queued.webp"}
				]}}
			]
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "inq_img", Index: "1", Queued: "true"})
	if err != nil {
		t.Fatalf("GetAgentChatImage queued: %v", err)
	}
	if got.Filename != "queued.webp" || got.ContentType != ticket.ImageTypeWebP || string(got.Data) != string(queuedWebP) {
		t.Fatalf("queued image = %+v, want queued.webp image/webp %q", got, queuedWebP)
	}
	oc.mu.Lock()
	requests := append([]fakeAgentChatOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	inboxRequests := 0
	for _, req := range requests {
		if req.Path == "/api/session/ses_chat/inbox" {
			inboxRequests++
		}
	}
	if inboxRequests != 1 {
		t.Fatalf("inbox requests = %d, want 1", inboxRequests)
	}
}

func TestGetAgentChatImageMapsValidationChatMessageAndOpencodeErrors(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	validPNG := testAgentChatPNG("PNG")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.messages["ses_chat"] = map[string]string{
			"msg_user": `{"id":"msg_user","time":{"created":1000},"type":"user","text":"[image1]","files":[
					{"data":"` + encodeAgentChatImageTestBytes(validPNG) + `","mime":"image/png","name":"shot.png"}
				]}`,
		}
		f.inboxBodies["ses_chat"] = `{
			"data": [
				{"id":"inq_img","type":"user","time":{"created":1000},"payload":{"text":"","files":[
					{"data":"` + encodeAgentChatImageTestBytes(validPNG) + `","mime":"image/png","name":"queued.png"}
				]}}
			]
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	assertCode := func(t *testing.T, label string, p AgentChatImageParam, want string) {
		t.Helper()
		_, err := GetAgentChatImage(rail, db, p)
		if spawnErrorCode(err) != want {
			t.Fatalf("%s err = %v (code %q), want %q", label, err, spawnErrorCode(err), want)
		}
	}
	assertCode(t, "blank session", AgentChatImageParam{SessionId: "  ", MessageId: "msg_user", Index: "0"}, ErrCodeValidationFailed)
	assertCode(t, "blank message", AgentChatImageParam{SessionId: "ses_chat", MessageId: "  ", Index: "0"}, ErrCodeValidationFailed)
	assertCode(t, "negative index", AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_user", Index: "-1"}, ErrCodeValidationFailed)
	assertCode(t, "signed index", AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_user", Index: "+0"}, ErrCodeValidationFailed)
	assertCode(t, "invalid queued", AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_user", Index: "0", Queued: "maybe"}, ErrCodeValidationFailed)
	assertCode(t, "unknown chat", AgentChatImageParam{SessionId: "ses_unknown", MessageId: "msg_user", Index: "0"}, ticket.ErrCodeAgentChatNotFound)
	assertCode(t, "missing sent message", AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_missing", Index: "0"}, ErrCodeAgentChatImageNotFound)
	assertCode(t, "out of range sent index", AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_user", Index: "1"}, ErrCodeAgentChatImageNotFound)
	assertCode(t, "missing queued message", AgentChatImageParam{SessionId: "ses_chat", MessageId: "inq_missing", Index: "0", Queued: "true"}, ErrCodeAgentChatImageNotFound)
	assertCode(t, "out of range queued index", AgentChatImageParam{SessionId: "ses_chat", MessageId: "inq_img", Index: "1", Queued: "true"}, ErrCodeAgentChatImageNotFound)

	sentCases := []struct {
		name  string
		setup func(*fakeAgentChatOpenCode)
		code  string
	}{
		{name: "auth rejected", setup: func(f *fakeAgentChatOpenCode) { f.status = http.StatusUnauthorized }, code: ErrCodeAgentServiceUnavailable},
		{name: "session not found", setup: func(f *fakeAgentChatOpenCode) { f.status = http.StatusNotFound }, code: ErrCodeAgentSessionNotFound},
		{name: "upstream error", setup: func(f *fakeAgentChatOpenCode) { f.status = http.StatusInternalServerError }, code: ErrCodeAgentChatFailed},
		{name: "malformed json", setup: func(f *fakeAgentChatOpenCode) { f.body = "{not json" }, code: ErrCodeAgentChatFailed},
	}
	for _, c := range sentCases {
		t.Run("sent "+c.name, func(t *testing.T) {
			oc.set(func(f *fakeAgentChatOpenCode) {
				f.status = 0
				f.body = ""
				c.setup(f)
			})
			assertCode(t, c.name, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_user", Index: "0"}, c.code)
		})
	}
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = 0
		f.body = ""
	})

	queuedCases := []struct {
		name  string
		setup func(*fakeAgentChatOpenCode)
		code  string
	}{
		{name: "auth rejected", setup: func(f *fakeAgentChatOpenCode) { f.inboxStatus = http.StatusUnauthorized }, code: ErrCodeAgentServiceUnavailable},
		{name: "session not found", setup: func(f *fakeAgentChatOpenCode) { f.inboxStatus = http.StatusNotFound }, code: ErrCodeAgentSessionNotFound},
		{name: "upstream error", setup: func(f *fakeAgentChatOpenCode) { f.inboxStatus = http.StatusInternalServerError }, code: ErrCodeAgentServiceUnavailable},
		{name: "malformed json", setup: func(f *fakeAgentChatOpenCode) { f.inboxBody = "{not json" }, code: ErrCodeAgentServiceUnavailable},
	}
	for _, c := range queuedCases {
		t.Run("queued "+c.name, func(t *testing.T) {
			oc.set(func(f *fakeAgentChatOpenCode) {
				f.inboxStatus = 0
				f.inboxBody = ""
				c.setup(f)
			})
			assertCode(t, c.name, AgentChatImageParam{SessionId: "ses_chat", MessageId: "inq_img", Index: "0", Queued: "true"}, c.code)
		})
	}

	if err := removeServiceFile(home); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	assertCode(t, "missing service file", AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_user", Index: "0"}, ErrCodeAgentServiceUnavailable)
}

func removeServiceFile(home string) error {
	return os.Remove(filepath.Join(home, ".local", "state", "opencode", "service.json"))
}

type agentChatSettledFormJSON struct {
	ID          string `json:"id"`
	MessageId   string `json:"messageId"`
	CreatedAt   int64  `json:"createdAt"`
	Status      string `json:"status"`
	StatusLabel string `json:"statusLabel"`
	Questions   []struct {
		Title   string   `json:"title"`
		Prompt  string   `json:"prompt"`
		Answers []string `json:"answers"`
	} `json:"questions"`
}

type agentChatImageJSON struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Url         string `json:"url"`
}

type agentChatMessageJSON struct {
	ID        string          `json:"id"`
	Role      string          `json:"role"`
	Text      string          `json:"text"`
	CreatedAt int64           `json:"createdAt"`
	Images    json.RawMessage `json:"images"`
}

type agentChatPartJSON struct {
	Type        string          `json:"type"`
	Text        string          `json:"text"`
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Status      string          `json:"status"`
	StatusLabel string          `json:"statusLabel"`
	Input       json.RawMessage `json:"input"`
	Output      string          `json:"output"`
	Error       string          `json:"error"`
	Truncated   bool            `json:"truncated"`
	CreatedAt   int64           `json:"createdAt"`
}

func decodeAgentChatMessagePartsJSON(t *testing.T, snapshot AgentChatMessages) map[string]json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	var payload struct {
		Messages []struct {
			ID    string          `json:"id"`
			Parts json.RawMessage `json:"parts"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal snapshot %s: %v", raw, err)
	}
	parts := make(map[string]json.RawMessage, len(payload.Messages))
	for _, message := range payload.Messages {
		parts[message.ID] = message.Parts
	}
	return parts
}

func decodeAgentChatPartsJSON(t *testing.T, raw json.RawMessage) []agentChatPartJSON {
	t.Helper()
	if len(raw) == 0 {
		t.Fatalf("parts field is missing, want JSON array")
	}
	var parts []agentChatPartJSON
	if err := json.Unmarshal(raw, &parts); err != nil {
		t.Fatalf("parts %s: %v, want JSON array", raw, err)
	}
	if parts == nil {
		t.Fatalf("parts = %s, want JSON array", raw)
	}
	return parts
}

type agentChatMessagesJSON struct {
	Messages       []agentChatMessageJSON `json:"messages"`
	QueuedMessages []agentChatMessageJSON `json:"queuedMessages"`
}

func decodeAgentChatMessagesJSON(t *testing.T, snapshot AgentChatMessages) agentChatMessagesJSON {
	t.Helper()
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	var payload agentChatMessagesJSON
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal snapshot %s: %v", raw, err)
	}
	return payload
}

func decodeAgentChatImagesJSON(t *testing.T, raw json.RawMessage) []agentChatImageJSON {
	t.Helper()
	if len(raw) == 0 {
		t.Fatalf("images field is missing, want JSON array")
	}
	var images []agentChatImageJSON
	if err := json.Unmarshal(raw, &images); err != nil {
		t.Fatalf("images %s: %v, want JSON array", raw, err)
	}
	if images == nil {
		t.Fatalf("images = %s, want JSON array", raw)
	}
	return images
}

func assertAgentChatImageURL(t *testing.T, raw, sessionId, messageId string, index int, cursor string, queued bool) {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse image url %q: %v", raw, err)
	}
	if u.Scheme != "" || u.Host != "" {
		t.Fatalf("image url %q = %q/%q, want relative ticket box url", raw, u.Scheme, u.Host)
	}
	if u.Path != "/ticket/agent-chats/image" {
		t.Fatalf("image url path = %q, want /ticket/agent-chats/image", u.Path)
	}
	q := u.Query()
	if q.Get("sessionId") != sessionId || q.Get("messageId") != messageId || q.Get("index") != strconv.Itoa(index) {
		t.Fatalf("image url query = %v, want sessionId=%s messageId=%s index=%d", q, sessionId, messageId, index)
	}
	if cursor == "" {
		if q.Has("cursor") {
			t.Fatalf("image url query = %v, want no cursor param", q)
		}
	} else if q.Get("cursor") != cursor {
		t.Fatalf("image url query = %v, want cursor=%s", q, cursor)
	}
	if queued {
		if q.Get("queued") != "true" {
			t.Fatalf("image url query = %v, want queued=true", q)
		}
	} else if q.Has("queued") {
		t.Fatalf("image url query = %v, want no queued param", q)
	}
}

func decodeSettledFormsJSON(t *testing.T, snapshot AgentChatMessages) []agentChatSettledFormJSON {
	t.Helper()
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	var payload struct {
		SettledForms []agentChatSettledFormJSON `json:"settledForms"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal snapshot %s: %v", raw, err)
	}
	return payload.SettledForms
}

func TestAgentChatMessagesDerivesAnsweredSettledFormsFromRootHistoryAndKeepsToolOnlyAnchor(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_4","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"After answer"}]},
				{"id":"msg_q3","time":{"created":3000},"type":"assistant","content":[
					{"type":"reasoning","text":"thinking"},
					{"type":"tool","id":"call_q_1","name":"question","time":{"created":2500},"state":{"status":"completed","input":{"questions":[{"header":"Target","question":"Which target?"},{"header":"Notes","question":"Why?"}]},"metadata":{"answers":[["Prod","Staging"],["custom text"]]}}},
					{"type":"tool","id":"call_tool","name":"shell","time":{"created":2600},"state":{"status":"completed","input":{"command":"ls"}}},
					{"type":"tool","id":"call_q_2","name":"question","state":{"status":"completed","input":{"questions":[{"header":"","question":"Single?"}]},"metadata":{"answers":[["Only"]]}}}
				]},
				{"id":"msg_3","time":{"created":2000},"type":"user","text":"Question prompt"},
				{"id":"msg_q1","time":{"created":1000},"type":"assistant","content":[
					{"type":"tool","id":"call_q_0","name":"question","time":{"created":1050},"state":{"status":"completed","input":{"questions":[{"header":"Empty","question":"Missing answer metadata?"}]},"metadata":{}}}
				]}
			],
			"cursor": {"previous":"newer-token","next":"older-token"}
		}`
		f.pages["older-token"] = `{
			"data": [
				{"id":"msg_old","time":{"created":400},"type":"assistant","content":[
					{"type":"tool","id":"call_q_old","name":"question","time":{"created":450},"state":{"status":"completed","input":{"questions":[{"header":"Old","question":"Older question?"}]},"metadata":{"answers":[["Earlier"]]}}}
				]}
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
	wantMessages := []AgentChatMessage{
		{ID: "msg_q1", Role: "assistant", Text: "", CreatedAt: 1000},
		{ID: "msg_3", Role: "user", Text: "Question prompt", CreatedAt: 2000},
		{ID: "msg_q3", Role: "assistant", Text: "", CreatedAt: 3000, Parts: []AgentChatPart{
			{Type: "tool", ID: "call_tool", Name: "shell", Status: "completed", StatusLabel: "Completed", Input: map[string]any{"command": "ls"}, CreatedAt: 2600},
		}},
		{ID: "msg_4", Role: "assistant", Text: "After answer", CreatedAt: 4000, Parts: []AgentChatPart{{Type: "text", Text: "After answer"}}},
	}
	if len(first.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", first.Messages, wantMessages)
	}
	for i := range wantMessages {
		if !reflect.DeepEqual(first.Messages[i], wantMessages[i]) {
			t.Fatalf("messages[%d] = %+v, want %+v", i, first.Messages[i], wantMessages[i])
		}
	}
	settled := decodeSettledFormsJSON(t, first)
	if len(settled) != 3 {
		t.Fatalf("settledForms = %+v, want 3 forms in transcript order", settled)
	}
	if settled[0].ID != "call_q_0" || settled[0].MessageId != "msg_q1" || settled[0].CreatedAt != 1050 || settled[0].Status != "answered" || settled[0].StatusLabel != "Answered" ||
		len(settled[0].Questions) != 1 || settled[0].Questions[0].Title != "Empty" || settled[0].Questions[0].Prompt != "Missing answer metadata?" ||
		len(settled[0].Questions[0].Answers) != 0 {
		t.Fatalf("settledForms[0] = %+v, want msg_q1 answered form with empty answers array", settled[0])
	}
	if settled[1].ID != "call_q_1" || settled[1].MessageId != "msg_q3" || settled[1].CreatedAt != 2500 || settled[1].Status != "answered" || settled[1].StatusLabel != "Answered" {
		t.Fatalf("settledForms[1] = %+v, want call_q_1 on msg_q3", settled[1])
	}
	if len(settled[1].Questions) != 2 ||
		settled[1].Questions[0].Title != "Target" || settled[1].Questions[0].Prompt != "Which target?" ||
		len(settled[1].Questions[0].Answers) != 2 || settled[1].Questions[0].Answers[0] != "Prod" || settled[1].Questions[0].Answers[1] != "Staging" ||
		settled[1].Questions[1].Title != "Notes" || settled[1].Questions[1].Prompt != "Why?" ||
		len(settled[1].Questions[1].Answers) != 1 || settled[1].Questions[1].Answers[0] != "custom text" {
		t.Fatalf("settledForms[1].questions = %+v, want ordered multiple and custom answers", settled[1].Questions)
	}
	if settled[2].ID != "call_q_2" || settled[2].MessageId != "msg_q3" || settled[2].CreatedAt != 0 || settled[2].Status != "answered" || settled[2].StatusLabel != "Answered" ||
		len(settled[2].Questions) != 1 || settled[2].Questions[0].Title != "" || settled[2].Questions[0].Prompt != "Single?" ||
		len(settled[2].Questions[0].Answers) != 1 || settled[2].Questions[0].Answers[0] != "Only" {
		t.Fatalf("settledForms[2] = %+v, want second part-order form with zero createdAt", settled[2])
	}

	older, err := GetAgentChatMessages(rail, db, "ses_chat", "older-token")
	if err != nil {
		t.Fatalf("GetAgentChatMessages older page: %v", err)
	}
	if len(older.Messages) != 1 || !reflect.DeepEqual(older.Messages[0], AgentChatMessage{ID: "msg_old", Role: "assistant", Text: "", CreatedAt: 400}) {
		t.Fatalf("older messages = %+v, want tool-only msg_old anchor with empty text", older.Messages)
	}
	olderSettled := decodeSettledFormsJSON(t, older)
	if len(olderSettled) != 1 || olderSettled[0].ID != "call_q_old" || olderSettled[0].MessageId != "msg_old" ||
		olderSettled[0].CreatedAt != 450 || olderSettled[0].Status != "answered" || olderSettled[0].StatusLabel != "Answered" {
		t.Fatalf("older settledForms = %+v, want call_q_old on msg_old", olderSettled)
	}
}

func TestAgentChatMessagesMapsAssistantPartsInContentOrderAndIncludesToolOnlyMessages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_interleaved","time":{"created":3000},"type":"assistant","content":[
					{"type":"reasoning","text":"hidden thinking"},
					{"type":"text","text":"First text"},
					{"type":"tool","id":"call_1","name":"shell","state":{"status":"completed","input":{"command":"ls"}}},
					{"type":"tool","id":"call_q","name":"question","state":{"status":"completed","input":{"questions":[{"header":"H","question":"Q?"}]},"metadata":{"answers":[["A"]]}}},
					{"type":"text","text":"Second text"}
				]},
				{"id":"msg_tool_only","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_2","name":"read","state":{"status":"running"}}
				]},
				{"id":"msg_reasoning_only","time":{"created":1000},"type":"assistant","content":[
					{"type":"reasoning","text":"only reasoning"}
				]},
				{"id":"msg_question_only","time":{"created":500},"type":"assistant","content":[
					{"type":"tool","id":"call_q_only","name":"question","state":{"status":"completed","input":{"questions":[{"header":"Only","question":"Only?"}]},"metadata":{"answers":[["Yes"]]}}}
				]}
			],
			"cursor":{"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	messages := decodeAgentChatMessagesJSON(t, got).Messages
	if len(messages) != 3 {
		t.Fatalf("messages = %+v, want question-only, tool-only and interleaved assistant messages", messages)
	}
	want := []struct {
		id        string
		text      string
		createdAt int64
	}{
		{id: "msg_question_only", text: "", createdAt: 500},
		{id: "msg_tool_only", text: "", createdAt: 2000},
		{id: "msg_interleaved", text: "First text\n\nSecond text", createdAt: 3000},
	}
	for i, expected := range want {
		gotMessage := messages[i]
		if gotMessage.ID != expected.id || gotMessage.Role != "assistant" || gotMessage.Text != expected.text || gotMessage.CreatedAt != expected.createdAt {
			t.Fatalf("messages[%d] = %+v, want %+v", i, gotMessage, expected)
		}
	}

	allParts := decodeAgentChatMessagePartsJSON(t, got)
	interleaved := decodeAgentChatPartsJSON(t, allParts["msg_interleaved"])
	if len(interleaved) != 3 {
		t.Fatalf("msg_interleaved parts = %+v, want text, tool and text", interleaved)
	}
	if interleaved[0].Type != "text" || interleaved[0].Text != "First text" {
		t.Fatalf("msg_interleaved parts[0] = %+v, want first text part", interleaved[0])
	}
	if interleaved[1].Type != "tool" || interleaved[1].ID != "call_1" || interleaved[1].Name != "shell" || interleaved[1].Status != "completed" {
		t.Fatalf("msg_interleaved parts[1] = %+v, want shell tool call_1", interleaved[1])
	}
	if interleaved[2].Type != "text" || interleaved[2].Text != "Second text" {
		t.Fatalf("msg_interleaved parts[2] = %+v, want second text part", interleaved[2])
	}

	toolOnly := decodeAgentChatPartsJSON(t, allParts["msg_tool_only"])
	if len(toolOnly) != 1 || toolOnly[0].Type != "tool" || toolOnly[0].ID != "call_2" || toolOnly[0].Name != "read" || toolOnly[0].Status != "running" {
		t.Fatalf("msg_tool_only parts = %+v, want read tool call_2", toolOnly)
	}
	if questionOnly := decodeAgentChatPartsJSON(t, allParts["msg_question_only"]); len(questionOnly) != 0 {
		t.Fatalf("msg_question_only parts = %+v, want empty array", questionOnly)
	}
	if serialized, err := json.Marshal(got); err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	} else if strings.Contains(string(serialized), "hidden thinking") {
		t.Fatalf("snapshot JSON = %s, must omit reasoning", serialized)
	}
	for id, rawParts := range allParts {
		if strings.Contains(string(rawParts), "call_q") {
			t.Fatalf("%s parts = %s, must omit question tool", id, rawParts)
		}
	}
	settled := decodeSettledFormsJSON(t, got)
	if len(settled) != 2 || settled[0].ID != "call_q_only" || settled[1].ID != "call_q" {
		t.Fatalf("settledForms = %+v, want question forms from both messages", settled)
	}
}

func TestAgentChatMessagesSkipsDuplicateToolPartIdsWithinMessage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_dupes","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_dup","name":"shell","state":{"status":"completed","input":{"command":"first"}}},
					{"type":"tool","id":"call_dup","name":"read","state":{"status":"running","input":{"path":"second"}}},
					{"type":"tool","id":"call_other","name":"glob","state":{"status":"error","error":{"message":"boom"}}}
				]},
				{"id":"msg_other","time":{"created":1000},"type":"assistant","content":[
					{"type":"tool","id":"call_dup","name":"read","state":{"status":"running","input":{"path":"other message"}}}
				]}
			],
			"cursor":{"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	allParts := decodeAgentChatMessagePartsJSON(t, got)
	dupes := decodeAgentChatPartsJSON(t, allParts["msg_dupes"])
	if len(dupes) != 2 {
		t.Fatalf("msg_dupes parts = %+v, want first call_dup and call_other", dupes)
	}
	if dupes[0].ID != "call_dup" || dupes[0].Name != "shell" || dupes[0].Status != "completed" {
		t.Fatalf("msg_dupes parts[0] = %+v, want first call_dup shell completed", dupes[0])
	}
	var firstInput map[string]any
	if err := json.Unmarshal(dupes[0].Input, &firstInput); err != nil || firstInput["command"] != "first" {
		t.Fatalf("msg_dupes parts[0] input = %s, want command first", dupes[0].Input)
	}
	if dupes[1].ID != "call_other" || dupes[1].Name != "glob" || dupes[1].Status != "failed" {
		t.Fatalf("msg_dupes parts[1] = %+v, want call_other glob failed", dupes[1])
	}
	other := decodeAgentChatPartsJSON(t, allParts["msg_other"])
	if len(other) != 1 || other[0].ID != "call_dup" || other[0].Name != "read" {
		t.Fatalf("msg_other parts = %+v, want its own call_dup read", other)
	}
}

func TestAgentChatMessagesNormalizesToolPartStatuses(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_statuses","time":{"created":1000},"type":"assistant","content":[
					{"type":"tool","id":"call_pending","name":"shell","state":{"status":"pending"}},
					{"type":"tool","id":"call_running","name":"shell","state":{"status":"running"}},
					{"type":"tool","id":"call_completed","name":"shell","state":{"status":"completed"}},
					{"type":"tool","id":"call_error","name":"shell","state":{"status":"error"}},
					{"type":"tool","id":"call_unknown","name":"shell","state":{"status":"weird"}},
					{"type":"tool","id":"call_absent","name":"shell","state":{}}
				]}
			],
			"cursor":{"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	parts := decodeAgentChatPartsJSON(t, decodeAgentChatMessagePartsJSON(t, got)["msg_statuses"])
	want := []struct {
		id          string
		status      string
		statusLabel string
	}{
		{id: "call_pending", status: "running", statusLabel: "Running"},
		{id: "call_running", status: "running", statusLabel: "Running"},
		{id: "call_completed", status: "completed", statusLabel: "Completed"},
		{id: "call_error", status: "failed", statusLabel: "Failed"},
		{id: "call_unknown", status: "running", statusLabel: "Running"},
		{id: "call_absent", status: "running", statusLabel: "Running"},
	}
	if len(parts) != len(want) {
		t.Fatalf("parts = %+v, want %d tool parts", parts, len(want))
	}
	for i, expected := range want {
		if parts[i].ID != expected.id || parts[i].Status != expected.status || parts[i].StatusLabel != expected.statusLabel {
			t.Fatalf("parts[%d] = %+v, want %s status %s label %s", i, parts[i], expected.id, expected.status, expected.statusLabel)
		}
	}
}

func TestAgentChatMessagesMapsToolPartCreatedAt(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_created","time":{"created":5000},"type":"assistant","content":[
					{"type":"tool","id":"call_timed","name":"shell","time":{"created":1234},"state":{"status":"completed"}},
					{"type":"tool","id":"call_untimed","name":"read","state":{"status":"completed"}}
				]}
			],
			"cursor":{"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	parts := decodeAgentChatPartsJSON(t, decodeAgentChatMessagePartsJSON(t, got)["msg_created"])
	if len(parts) != 2 {
		t.Fatalf("parts = %+v, want two tool parts", parts)
	}
	if parts[0].ID != "call_timed" || parts[0].CreatedAt != 1234 {
		t.Fatalf("parts[0] = %+v, want call_timed createdAt 1234", parts[0])
	}
	if parts[1].ID != "call_untimed" || parts[1].CreatedAt != 0 {
		t.Fatalf("parts[1] = %+v, want call_untimed createdAt 0", parts[1])
	}
}

func TestAgentChatMessagesNormalizesToolPartInput(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_inputs","time":{"created":1000},"type":"assistant","content":[
					{"type":"tool","id":"call_object","name":"shell","state":{"status":"completed","input":{"command":"ls","timeout":3}}},
					{"type":"tool","id":"call_absent","name":"shell","state":{"status":"completed"}},
					{"type":"tool","id":"call_null","name":"shell","state":{"status":"completed","input":null}},
					{"type":"tool","id":"call_string","name":"shell","state":{"status":"completed","input":"ls"}},
					{"type":"tool","id":"call_array","name":"shell","state":{"status":"completed","input":[1,2]}},
					{"type":"tool","id":"call_bool","name":"shell","state":{"status":"completed","input":true}}
				]}
			],
			"cursor":{"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	parts := decodeAgentChatPartsJSON(t, decodeAgentChatMessagePartsJSON(t, got)["msg_inputs"])
	if len(parts) != 6 {
		t.Fatalf("parts = %+v, want six tool parts", parts)
	}
	wantObject := map[string]any{"command": "ls", "timeout": float64(3)}
	for i, id := range []string{"call_object", "call_absent", "call_null", "call_string", "call_array", "call_bool"} {
		if parts[i].ID != id {
			t.Fatalf("parts[%d] = %+v, want id %s", i, parts[i], id)
		}
		var input map[string]any
		if err := json.Unmarshal(parts[i].Input, &input); err != nil {
			t.Fatalf("parts[%d] input = %s: %v", i, parts[i].Input, err)
		}
		if id == "call_object" {
			if !reflect.DeepEqual(input, wantObject) {
				t.Fatalf("parts[%d] input = %+v, want %+v", i, input, wantObject)
			}
			continue
		}
		if input == nil || len(input) != 0 {
			t.Fatalf("parts[%d] input = %s, want empty object", i, parts[i].Input)
		}
	}
}

func TestAgentChatMessagesMapsToolPartOutputTextContent(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_outputs","time":{"created":1000},"type":"assistant","content":[
					{"type":"tool","id":"call_content","name":"shell","state":{"status":"completed","content":[
						{"type":"text","text":"line one"},
						{"type":"file","text":"ignored file"},
						{"type":"text","text":"line two"},
						{"type":"image","text":"ignored image"}
					]}},
					{"type":"tool","id":"call_no_content","name":"shell","state":{"status":"completed"}},
					{"type":"tool","id":"call_non_text","name":"shell","state":{"status":"completed","content":[{"type":"file","text":"ignored"}]}},
					{"type":"tool","id":"call_bad_content","name":"shell","state":{"status":"completed","content":"not an array"}}
				]}
			],
			"cursor":{"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	parts := decodeAgentChatPartsJSON(t, decodeAgentChatMessagePartsJSON(t, got)["msg_outputs"])
	want := []struct {
		id     string
		output string
	}{
		{id: "call_content", output: "line one\n\nline two"},
		{id: "call_no_content", output: ""},
		{id: "call_non_text", output: ""},
		{id: "call_bad_content", output: ""},
	}
	if len(parts) != len(want) {
		t.Fatalf("parts = %+v, want %d tool parts", parts, len(want))
	}
	for i, expected := range want {
		if parts[i].ID != expected.id || parts[i].Output != expected.output {
			t.Fatalf("parts[%d] = %+v, want %s output %q", i, parts[i], expected.id, expected.output)
		}
	}
}

func TestAgentChatMessagesMapsToolPartError(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_errors","time":{"created":1000},"type":"assistant","content":[
					{"type":"tool","id":"call_error_obj","name":"shell","state":{"status":"error","error":{"type":"unknown","message":"boom"}}},
					{"type":"tool","id":"call_error_absent","name":"shell","state":{"status":"error"}},
					{"type":"tool","id":"call_error_empty","name":"shell","state":{"status":"error","error":{"type":"aborted"}}},
					{"type":"tool","id":"call_error_bad","name":"shell","state":{"status":"error","error":"not an object"}}
				]}
			],
			"cursor":{"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	parts := decodeAgentChatPartsJSON(t, decodeAgentChatMessagePartsJSON(t, got)["msg_errors"])
	want := []struct {
		id    string
		err   string
		state string
	}{
		{id: "call_error_obj", err: "boom", state: "failed"},
		{id: "call_error_absent", err: "", state: "failed"},
		{id: "call_error_empty", err: "", state: "failed"},
		{id: "call_error_bad", err: "", state: "failed"},
	}
	if len(parts) != len(want) {
		t.Fatalf("parts = %+v, want %d tool parts", parts, len(want))
	}
	for i, expected := range want {
		if parts[i].ID != expected.id || parts[i].Error != expected.err || parts[i].Status != expected.state {
			t.Fatalf("parts[%d] = %+v, want %s error %q status %s", i, parts[i], expected.id, expected.err, expected.state)
		}
	}
}

func TestAgentChatMessagesMapsToolPartTruncatedMetadata(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_truncated","time":{"created":1000},"type":"assistant","content":[
					{"type":"tool","id":"call_truncated","name":"shell","state":{"status":"completed","metadata":{"truncated":true,"other":"x"}}},
					{"type":"tool","id":"call_false","name":"shell","state":{"status":"completed","metadata":{"truncated":false}}},
					{"type":"tool","id":"call_absent","name":"shell","state":{"status":"completed"}},
					{"type":"tool","id":"call_string","name":"shell","state":{"status":"completed","metadata":{"truncated":"true"}}},
					{"type":"tool","id":"call_bad_metadata","name":"shell","state":{"status":"completed","metadata":"not an object"}},
					{"type":"tool","id":"call_null_metadata","name":"shell","state":{"status":"completed","metadata":null}}
				]}
			],
			"cursor":{"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	parts := decodeAgentChatPartsJSON(t, decodeAgentChatMessagePartsJSON(t, got)["msg_truncated"])
	want := []struct {
		id        string
		truncated bool
	}{
		{id: "call_truncated", truncated: true},
		{id: "call_false", truncated: false},
		{id: "call_absent", truncated: false},
		{id: "call_string", truncated: false},
		{id: "call_bad_metadata", truncated: false},
		{id: "call_null_metadata", truncated: false},
	}
	if len(parts) != len(want) {
		t.Fatalf("parts = %+v, want %d tool parts", parts, len(want))
	}
	for i, expected := range want {
		if parts[i].ID != expected.id || parts[i].Truncated != expected.truncated {
			t.Fatalf("parts[%d] = %+v, want %s truncated %v", i, parts[i], expected.id, expected.truncated)
		}
	}
}

func TestAgentChatMessagesIgnoresBlankToolPartsAndDegradesMalformedState(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_malformed","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_bad_state","name":"shell","time":{"created":777},"state":"garbage"},
					{"type":"tool","id":"call_missing_state","name":"read"},
					{"type":"tool","id":"call_wrong_types","name":"grep","state":{"status":123,"input":"ls","content":"bad","metadata":"bad","error":"bad"}}
				]},
				{"id":"msg_ignored","time":{"created":1000},"type":"assistant","content":[
					{"type":"tool","id":"","name":"shell","state":{"status":"completed"}},
					{"type":"tool","id":"  ","name":"shell","state":{"status":"completed"}},
					{"type":"tool","id":"call_blank_name","name":"","state":{"status":"completed"}},
					{"type":"tool","id":"call_space_name","name":"  ","state":{"status":"completed"}}
				]}
			],
			"cursor":{"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	messages := decodeAgentChatMessagesJSON(t, got).Messages
	if len(messages) != 1 || messages[0].ID != "msg_malformed" || messages[0].Text != "" {
		t.Fatalf("messages = %+v, want only msg_malformed", messages)
	}
	parts := decodeAgentChatPartsJSON(t, decodeAgentChatMessagePartsJSON(t, got)["msg_malformed"])
	want := []struct {
		id        string
		createdAt int64
	}{
		{id: "call_bad_state", createdAt: 777},
		{id: "call_missing_state", createdAt: 0},
		{id: "call_wrong_types", createdAt: 0},
	}
	if len(parts) != len(want) {
		t.Fatalf("parts = %+v, want %d degraded tool parts", parts, len(want))
	}
	for i, expected := range want {
		part := parts[i]
		if part.Type != "tool" || part.ID != expected.id || part.Status != "running" || part.Output != "" || part.Error != "" || part.Truncated || part.CreatedAt != expected.createdAt {
			t.Fatalf("parts[%d] = %+v, want %s degraded to safe defaults", i, part, expected.id)
		}
		var input map[string]any
		if err := json.Unmarshal(part.Input, &input); err != nil || input == nil || len(input) != 0 {
			t.Fatalf("parts[%d] input = %s, want empty object", i, part.Input)
		}
	}
}

func TestAgentChatMessagesMapsImagePlaceholderHidesFilesAndExposesMaxImages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	pngBytes := testAgentChatPNG("AAA")
	jpegBytes := testAgentChatJPEG("BBB")
	webpBytes := testAgentChatWebP("DDD")
	gifBytes := testAgentChatGIF("CCC")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_img_only","time":{"created":4000},"type":"user","text":"","files":[{"uri":"data:image/png;base64,` + encodeAgentChatImageTestBytes(pngBytes) + `","name":"shot.png"}]},
				{"id":"msg_img_missing_text","time":{"created":3000},"type":"user","files":[{"uri":"data:image/jpeg;base64,` + encodeAgentChatImageTestBytes(jpegBytes) + `","name":"missing.png"}]},
				{"id":"msg_whitespace_files","time":{"created":2500},"type":"user","text":"   ","files":[{"uri":"data:image/webp;base64,` + encodeAgentChatImageTestBytes(webpBytes) + `","name":"space.webp"}]},
				{"id":"msg_text_files","time":{"created":2000},"type":"user","text":"Look at this","files":[{"uri":"data:image/gif;base64,` + encodeAgentChatImageTestBytes(gifBytes) + `","name":"look.gif"}]},
				{"id":"msg_text_only","time":{"created":1000},"type":"user","text":"plain"}
			],
			"cursor": {"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if got.MaxImages != ticket.MaxTicketImages {
		t.Fatalf("maxImages = %d, want %d", got.MaxImages, ticket.MaxTicketImages)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	body := string(raw)
	if !strings.Contains(body, `"maxImages":20`) {
		t.Fatalf("snapshot JSON = %s, want maxImages 20", body)
	}
	for _, excluded := range []string{`"files"`, "data:image", encodeAgentChatImageTestBytes(pngBytes), encodeAgentChatImageTestBytes(jpegBytes), encodeAgentChatImageTestBytes(webpBytes), encodeAgentChatImageTestBytes(gifBytes)} {
		if strings.Contains(body, excluded) {
			t.Fatalf("snapshot JSON = %s, must omit %q", body, excluded)
		}
	}
	messages := decodeAgentChatMessagesJSON(t, got).Messages
	wantMessages := []agentChatMessageJSON{
		{ID: "msg_text_only", Role: "user", Text: "plain", CreatedAt: 1000},
		{ID: "msg_text_files", Role: "user", Text: "Look at this", CreatedAt: 2000},
		{ID: "msg_whitespace_files", Role: "user", Text: "   ", CreatedAt: 2500},
		{ID: "msg_img_missing_text", Role: "user", Text: "Images sent", CreatedAt: 3000},
		{ID: "msg_img_only", Role: "user", Text: "Images sent", CreatedAt: 4000},
	}
	if len(messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", messages, wantMessages)
	}
	for i, want := range wantMessages {
		gotMessage := messages[i]
		if gotMessage.ID != want.ID || gotMessage.Role != want.Role || gotMessage.Text != want.Text || gotMessage.CreatedAt != want.CreatedAt {
			t.Fatalf("messages[%d] = %+v, want %+v", i, gotMessage, want)
		}
		images := decodeAgentChatImagesJSON(t, gotMessage.Images)
		if want.ID == "msg_text_only" {
			if len(images) != 0 {
				t.Fatalf("messages[%d] images = %+v, want []", i, images)
			}
			continue
		}
		if len(images) != 1 {
			t.Fatalf("messages[%d] images = %+v, want one image", i, images)
		}
		wantImages := map[string]struct {
			filename    string
			contentType string
			size        int
		}{
			"msg_text_files":       {"look.gif", ticket.ImageTypeGIF, len(gifBytes)},
			"msg_whitespace_files": {"space.webp", ticket.ImageTypeWebP, len(webpBytes)},
			"msg_img_missing_text": {"missing.png", ticket.ImageTypeJPEG, len(jpegBytes)},
			"msg_img_only":         {"shot.png", ticket.ImageTypePNG, len(pngBytes)},
		}
		wantImage := wantImages[want.ID]
		if images[0].Filename != wantImage.filename || images[0].ContentType != wantImage.contentType || images[0].Size != int64(wantImage.size) {
			t.Fatalf("messages[%d] image = %+v, want %s %s %d", i, images[0], wantImage.filename, wantImage.contentType, wantImage.size)
		}
		assertAgentChatImageURL(t, images[0].Url, "ses_chat", want.ID, 0, "", false)
	}
}

func TestAgentChatMessagesMapsAssistantFailuresAndIgnoresIdleFailureMessages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_idle","time":{"created":1900},"type":"idle","outcome":"failed","error":{"type":"provider.free-limit","message":"Idle duplicate failure"}},
				{"id":"msg_ok","time":{"created":1800},"type":"assistant","content":[{"type":"text","text":"Normal answer"}],"error":null},
				{"id":"msg_type_only","time":{"created":1700},"type":"assistant","content":[],"finish":"error","error":{"type":"provider.free-limit","message":"   "}},
				{"id":"msg_string","time":{"created":1600},"type":"assistant","content":[],"finish":"error","error":"Plain failure"},
				{"id":"msg_partial","time":{"created":1500},"type":"assistant","content":[{"type":"text","text":"Before failure"}],"finish":"error","error":{"type":"provider.server","message":"Upstream failed","status":500}},
				{"id":"msg_error_only","time":{"created":1400},"type":"assistant","agent":"build","content":[],"finish":"error","error":{"type":"provider.free-limit","message":"  Free usage limit reached.  ","status":429,"retryAfterMs":3764000}}
			],
			"cursor": {"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	wantMessages := []AgentChatMessage{
		{ID: "msg_error_only", Role: "assistant", Text: "", CreatedAt: 1400, Error: "Free usage limit reached."},
		{ID: "msg_partial", Role: "assistant", Text: "Before failure", CreatedAt: 1500, Error: "Upstream failed", Parts: []AgentChatPart{{Type: "text", Text: "Before failure"}}},
		{ID: "msg_string", Role: "assistant", Text: "", CreatedAt: 1600, Error: "Plain failure"},
		{ID: "msg_type_only", Role: "assistant", Text: "", CreatedAt: 1700, Error: "provider.free-limit"},
		{ID: "msg_ok", Role: "assistant", Text: "Normal answer", CreatedAt: 1800, Parts: []AgentChatPart{{Type: "text", Text: "Normal answer"}}},
	}
	if len(got.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", got.Messages, wantMessages)
	}
	for i := range wantMessages {
		if !reflect.DeepEqual(got.Messages[i], wantMessages[i]) {
			t.Fatalf("messages[%d] = %+v, want %+v", i, got.Messages[i], wantMessages[i])
		}
	}

	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	var payload struct {
		Messages []map[string]json.RawMessage `json:"messages"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal snapshot %s: %v", raw, err)
	}
	byID := map[string]map[string]json.RawMessage{}
	for _, message := range payload.Messages {
		var id string
		if err := json.Unmarshal(message["id"], &id); err != nil {
			t.Fatalf("message id %s: %v", message["id"], err)
		}
		byID[id] = message
	}
	if string(byID["msg_error_only"]["error"]) != `"Free usage limit reached."` {
		t.Fatalf("msg_error_only error JSON = %s, want present message", byID["msg_error_only"]["error"])
	}
	if _, ok := byID["msg_ok"]["error"]; ok {
		t.Fatalf("msg_ok JSON = %s, must omit empty error", raw)
	}
	if _, ok := byID["msg_idle"]; ok {
		t.Fatalf("messages JSON = %s, must omit idle failure message", raw)
	}
}

func TestAgentChatMessagesSuppressesStepInterruptedAssistantError(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_aborted_only","time":{"created":3000},"type":"assistant","content":[],"finish":"error","error":{"type":"aborted","message":"Step interrupted"}},
				{"id":"msg_aborted_text","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"Partial answer"}],"finish":"error","error":{"type":"aborted","message":"Step interrupted"}},
				{"id":"msg_other_error","time":{"created":1000},"type":"assistant","content":[],"finish":"error","error":{"type":"provider.server","message":"Keep this failure"}}
			],
			"cursor": {"previous":"","next":""}
		}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	wantMessages := []AgentChatMessage{
		{ID: "msg_other_error", Role: "assistant", Text: "", CreatedAt: 1000, Error: "Keep this failure"},
		{ID: "msg_aborted_text", Role: "assistant", Text: "Partial answer", CreatedAt: 2000, Parts: []AgentChatPart{{Type: "text", Text: "Partial answer"}}},
	}
	if len(got.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", got.Messages, wantMessages)
	}
	for i := range wantMessages {
		if !reflect.DeepEqual(got.Messages[i], wantMessages[i]) {
			t.Fatalf("messages[%d] = %+v, want %+v", i, got.Messages[i], wantMessages[i])
		}
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	if strings.Contains(string(raw), "Step interrupted") {
		t.Fatalf("snapshot JSON = %s, must not contain Step interrupted error", raw)
	}
	if !strings.Contains(string(raw), `"error":"Keep this failure"`) {
		t.Fatalf("snapshot JSON = %s, want other assistant error retained", raw)
	}
}
