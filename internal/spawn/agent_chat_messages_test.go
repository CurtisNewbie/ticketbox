// Seam: opencode V2 HTTP boundary — agent chat message history against an httptest fake opencode
// server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"encoding/json"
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
		{ID: "msg_mixed", Role: "assistant", Text: "Some answer", CreatedAt: 3000},
	}
	if len(got.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want dismissed anchor and mixed assistant only", got.Messages)
	}
	for i := range wantMessages {
		if got.Messages[i] != wantMessages[i] {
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
		strings.Contains(string(raw), "call_pending") || strings.Contains(string(raw), "call_malformed") ||
		strings.Contains(string(raw), "call_non_question") {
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
		{ID: "msg_after", Role: "assistant", Text: "After compaction", CreatedAt: 4000},
	}
	if len(first.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", first.Messages, wantMessages)
	}
	for i := range wantMessages {
		if first.Messages[i] != wantMessages[i] {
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
		if older.Messages[i] != wantOlder[i] {
			t.Fatalf("older messages[%d] = %+v, want %+v", i, older.Messages[i], wantOlder[i])
		}
	}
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
		{ID: "msg_q3", Role: "assistant", Text: "", CreatedAt: 3000},
		{ID: "msg_4", Role: "assistant", Text: "After answer", CreatedAt: 4000},
	}
	if len(first.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", first.Messages, wantMessages)
	}
	for i := range wantMessages {
		if first.Messages[i] != wantMessages[i] {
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
	if len(older.Messages) != 1 || older.Messages[0] != (AgentChatMessage{ID: "msg_old", Role: "assistant", Text: "", CreatedAt: 400}) {
		t.Fatalf("older messages = %+v, want tool-only msg_old anchor with empty text", older.Messages)
	}
	olderSettled := decodeSettledFormsJSON(t, older)
	if len(olderSettled) != 1 || olderSettled[0].ID != "call_q_old" || olderSettled[0].MessageId != "msg_old" ||
		olderSettled[0].CreatedAt != 450 || olderSettled[0].Status != "answered" || olderSettled[0].StatusLabel != "Answered" {
		t.Fatalf("older settledForms = %+v, want call_q_old on msg_old", olderSettled)
	}
}

func TestAgentChatMessagesMapsImagePlaceholderHidesFilesAndExposesMaxImages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_img_only","time":{"created":4000},"type":"user","text":"","files":[{"uri":"data:image/png;base64,AAAA","name":"shot.png"}]},
				{"id":"msg_img_missing_text","time":{"created":3000},"type":"user","files":[{"uri":"data:image/jpeg;base64,BBBB","name":"missing.png"}]},
				{"id":"msg_whitespace_files","time":{"created":2500},"type":"user","text":"   ","files":[{"uri":"data:image/webp;base64,DDDD","name":"space.webp"}]},
				{"id":"msg_text_files","time":{"created":2000},"type":"user","text":"Look at this","files":[{"uri":"data:image/gif;base64,CCCC","name":"look.gif"}]},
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
	wantMessages := []AgentChatMessage{
		{ID: "msg_text_only", Role: "user", Text: "plain", CreatedAt: 1000},
		{ID: "msg_text_files", Role: "user", Text: "Look at this", CreatedAt: 2000},
		{ID: "msg_whitespace_files", Role: "user", Text: "   ", CreatedAt: 2500},
		{ID: "msg_img_missing_text", Role: "user", Text: "Images sent", CreatedAt: 3000},
		{ID: "msg_img_only", Role: "user", Text: "Images sent", CreatedAt: 4000},
	}
	if len(got.Messages) != len(wantMessages) {
		t.Fatalf("messages = %+v, want %+v", got.Messages, wantMessages)
	}
	for i := range wantMessages {
		if got.Messages[i] != wantMessages[i] {
			t.Fatalf("messages[%d] = %+v, want %+v", i, got.Messages[i], wantMessages[i])
		}
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	body := string(raw)
	if !strings.Contains(body, `"maxImages":20`) {
		t.Fatalf("snapshot JSON = %s, want maxImages 20", body)
	}
	for _, excluded := range []string{`"files"`, "data:image", "AAAA", "BBBB", "CCCC", "DDDD", "shot.png", "missing.png", "space.webp", "look.gif"} {
		if strings.Contains(body, excluded) {
			t.Fatalf("snapshot JSON = %s, must omit %q", body, excluded)
		}
	}
}
