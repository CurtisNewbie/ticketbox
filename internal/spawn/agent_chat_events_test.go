// Seam: opencode V2 HTTP/SSE boundary — background event subscriber against an httptest fake
// opencode server discovered through HOME's service.json, also serving Agent Chat entry footer
// HTTP endpoints for footer cache staleness tests, with a temporary SQLite database.
package spawn

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type fakeOpenCodeEventRequest struct {
	Path     string
	Username string
	Password string
	AuthOK   bool
}

type fakeOpenCodeEventSession struct {
	ParentID  string
	Directory string
}

type fakeOpenCodeEventStream struct {
	mu               sync.Mutex
	server           *httptest.Server
	password         string
	statuses         []int
	frames           [][]string
	hold             []bool
	sessions         map[string]fakeOpenCodeEventSession
	contextUsageBody string
	messagePages     map[string]string
	connectCount     int
	requests         []fakeOpenCodeEventRequest
	connected        chan int
}

func newFakeOpenCodeEventStream(t *testing.T) *fakeOpenCodeEventStream {
	t.Helper()
	f := &fakeOpenCodeEventStream{
		password:  "event-secret",
		sessions:  map[string]fakeOpenCodeEventSession{},
		connected: make(chan int, 16),
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeOpenCodeEventStream) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, authOK := r.BasicAuth()
	f.mu.Lock()
	isEvent := r.URL.Path == "/api/event"
	index := 0
	if isEvent {
		index = f.connectCount
		f.connectCount++
	}
	f.requests = append(f.requests, fakeOpenCodeEventRequest{
		Path:     r.URL.Path,
		Username: username,
		Password: password,
		AuthOK:   authOK,
	})
	status := http.StatusOK
	var frames []string
	hold := false
	if isEvent {
		if index < len(f.statuses) {
			status = f.statuses[index]
		}
		if index < len(f.frames) {
			frames = append([]string(nil), f.frames[index]...)
		}
		if index < len(f.hold) {
			hold = f.hold[index]
		}
	}
	sessions := make(map[string]fakeOpenCodeEventSession, len(f.sessions))
	for k, v := range f.sessions {
		sessions[k] = v
	}
	contextUsageBody := f.contextUsageBody
	messagePages := make(map[string]string, len(f.messagePages))
	for k, v := range f.messagePages {
		messagePages[k] = v
	}
	f.mu.Unlock()
	if !authOK || username != "opencode" || password != f.password {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/experimental/session/") && strings.HasSuffix(r.URL.Path, "/context/usage") {
		if contextUsageBody == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(contextUsageBody))
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/message") {
		page := messagePages[r.URL.Query().Get("cursor")]
		if page == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(page))
		return
	}
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") {
		id := strings.TrimPrefix(r.URL.Path, "/api/session/")
		session, ok := sessions[id]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		item := map[string]any{
			"id":       id,
			"location": map[string]any{"directory": session.Directory},
		}
		if session.ParentID != "" {
			item["parentID"] = session.ParentID
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": item})
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/session" {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[]}`))
		return
	}
	if status != http.StatusOK {
		w.WriteHeader(status)
		return
	}
	if r.URL.Path != "/api/event" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	for _, frame := range frames {
		if _, err := fmt.Fprint(w, frame); err != nil {
			return
		}
		if flusher != nil {
			flusher.Flush()
		}
	}
	if isEvent {
		select {
		case f.connected <- index:
		default:
		}
	}
	if hold {
		<-r.Context().Done()
	}
}

func (f *fakeOpenCodeEventStream) set(fn func(*fakeOpenCodeEventStream)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func openCodeSSEFrame(t *testing.T, eventType string, data any) string {
	t.Helper()
	payload, err := json.Marshal(map[string]any{"type": eventType, "data": data})
	if err != nil {
		t.Fatalf("marshal event %s: %v", eventType, err)
	}
	return "data: " + string(payload) + "\n\n"
}

func nextAgentChatEvent(t *testing.T, events <-chan ticket.AgentChatEvent) ticket.AgentChatEvent {
	t.Helper()
	select {
	case event, ok := <-events:
		if !ok {
			t.Fatal("agent chat event channel closed")
		}
		return event
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for agent chat event")
	}
	return ticket.AgentChatEvent{}
}

func assertNoAgentChatEvent(t *testing.T, events <-chan ticket.AgentChatEvent, wait time.Duration) {
	t.Helper()
	select {
	case event := <-events:
		t.Fatalf("unexpected agent chat event: %+v", event)
	case <-time.After(wait):
	}
}

func TestAgentChatEventSubscriberRelaysRootSessionTextAndRefreshSignals(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.text.delta", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "ordinal": 0, "delta": "Hel"}),
			openCodeSSEFrame(t, "session.text.delta", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "ordinal": 0, "delta": "lo"}),
			openCodeSSEFrame(t, "session.text.delta", map[string]any{"sessionID": "ses_child", "assistantMessageID": "msg_child", "ordinal": 0, "delta": "hidden"}),
			openCodeSSEFrame(t, "session.text.ended", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "ordinal": 0, "text": "Hello"}),
			openCodeSSEFrame(t, "session.execution.started", map[string]any{"sessionID": "ses_root"}),
			openCodeSSEFrame(t, "session.execution.succeeded", map[string]any{"sessionID": "ses_root"}),
			openCodeSSEFrame(t, "session.execution.failed", map[string]any{"sessionID": "ses_root", "error": map[string]any{}}),
			openCodeSSEFrame(t, "session.execution.interrupted", map[string]any{"sessionID": "ses_root", "reason": "user"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	first := nextAgentChatEvent(t, events)
	if first.SessionId != "ses_root" || first.Type != ticket.AgentChatEventDelta ||
		first.AssistantMessageId != "msg_1" || first.Ordinal != 0 || first.Delta != "Hel" {
		t.Fatalf("first event = %+v, want root delta Hel", first)
	}
	second := nextAgentChatEvent(t, events)
	if second.SessionId != "ses_root" || second.Type != ticket.AgentChatEventDelta ||
		second.AssistantMessageId != "msg_1" || second.Ordinal != 0 || second.Delta != "lo" {
		t.Fatalf("second event = %+v, want root delta lo", second)
	}
	for _, name := range []string{"text ended", "execution started", "execution succeeded", "execution failed", "execution interrupted"} {
		event := nextAgentChatEvent(t, events)
		if event.SessionId != "ses_root" || event.Type != ticket.AgentChatEventRefresh {
			t.Fatalf("%s event = %+v, want ses_root refresh", name, event)
		}
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)

	oc.mu.Lock()
	requests := append([]fakeOpenCodeEventRequest(nil), oc.requests...)
	oc.mu.Unlock()
	if len(requests) != 6 {
		t.Fatalf("event requests = %+v, want one stream connection and five skill tail session reads", requests)
	}
	if requests[0].Path != "/api/event" || !requests[0].AuthOK || requests[0].Username != "opencode" || requests[0].Password != oc.password {
		t.Fatalf("event request = %+v, want authenticated GET /api/event", requests[0])
	}
	for _, req := range requests[1:] {
		if req.Path != "/api/session/ses_root" || !req.AuthOK {
			t.Fatalf("tail request = %+v, want authenticated GET /api/session/ses_root before each refresh", req)
		}
	}
}

func TestAgentChatEventSubscriberRefreshesRootAgentChatOnStepAndUsageEvents(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.step.started", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1"}),
			openCodeSSEFrame(t, "session.step.first-token", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1"}),
			openCodeSSEFrame(t, "session.step.streamed", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1"}),
			openCodeSSEFrame(t, "session.step.ended", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1"}),
			openCodeSSEFrame(t, "session.step.failed", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1"}),
			openCodeSSEFrame(t, "session.usage.updated", map[string]any{"sessionID": "ses_root", "cost": 0.01}),
			openCodeSSEFrame(t, "session.usage.recorded", map[string]any{"sessionID": "ses_root", "cost": 0.02}),
			openCodeSSEFrame(t, "session.step.ended", map[string]any{"sessionID": "ses_child", "assistantMessageID": "msg_child"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	for _, name := range []string{
		"step started", "step first token", "step streamed", "step ended", "step failed",
		"usage updated", "usage recorded",
	} {
		event := nextAgentChatEvent(t, events)
		if event.SessionId != "ses_root" || event.Type != ticket.AgentChatEventRefresh {
			t.Fatalf("%s event = %+v, want ses_root refresh", name, event)
		}
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)
}

func TestAgentChatEventSubscriberRefreshesRootAgentChatOnToolLifecycleEvents(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.sessions["ses_root"] = fakeOpenCodeEventSession{Directory: "/work"}
		f.sessions["ses_child"] = fakeOpenCodeEventSession{ParentID: "ses_root", Directory: "/work"}
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.tool.called", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_1", "input": map[string]any{}}),
			openCodeSSEFrame(t, "session.tool.success", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_1", "content": []any{}, "executed": true}),
			openCodeSSEFrame(t, "session.tool.failed", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_2", "error": map[string]any{}, "content": []any{}, "executed": false}),
			openCodeSSEFrame(t, "session.tool.durable", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_3"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	for _, name := range []string{"tool called", "tool success", "tool failed", "tool durable"} {
		event := nextAgentChatEvent(t, events)
		if event.SessionId != "ses_root" || event.Type != ticket.AgentChatEventRefresh {
			t.Fatalf("%s event = %+v, want ses_root refresh", name, event)
		}
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)
}

func TestAgentChatEventSubscriberIgnoresProgressInputDeltaAndChildToolEvents(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.sessions["ses_root"] = fakeOpenCodeEventSession{Directory: "/work"}
		f.sessions["ses_child"] = fakeOpenCodeEventSession{ParentID: "ses_root", Directory: "/work"}
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.tool.input.started", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_1", "name": "shell"}),
			openCodeSSEFrame(t, "session.tool.input.delta", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_1", "delta": "{"}),
			openCodeSSEFrame(t, "session.tool.input.ended", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_1", "text": "{}"}),
			openCodeSSEFrame(t, "session.tool.progress", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_1", "metadata": map[string]any{}}),
			openCodeSSEFrame(t, "session.tool.called", map[string]any{"sessionID": "ses_child", "assistantMessageID": "msg_child", "id": "call_child_1", "input": map[string]any{}}),
			openCodeSSEFrame(t, "session.tool.success", map[string]any{"sessionID": "ses_child", "assistantMessageID": "msg_child", "id": "call_child_1", "content": []any{}, "executed": true}),
			openCodeSSEFrame(t, "session.tool.failed", map[string]any{"sessionID": "ses_child", "assistantMessageID": "msg_child", "id": "call_child_2", "error": map[string]any{}, "content": []any{}, "executed": false}),
			openCodeSSEFrame(t, "session.tool.durable", map[string]any{"sessionID": "ses_child", "assistantMessageID": "msg_child", "id": "call_child_3"}),
			openCodeSSEFrame(t, "session.execution.started", map[string]any{"sessionID": "ses_root"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	sentinel := nextAgentChatEvent(t, events)
	if sentinel.SessionId != "ses_root" || sentinel.Type != ticket.AgentChatEventRefresh {
		t.Fatalf("sentinel event = %+v, want ses_root refresh", sentinel)
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)
}

func TestAgentChatEventSubscriberToolLifecycleEventsDoNotMarkAgentChatUnread(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.tool.called", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_1", "input": map[string]any{}}),
			openCodeSSEFrame(t, "session.tool.success", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_1", "content": []any{}, "executed": true}),
			openCodeSSEFrame(t, "session.tool.failed", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_2", "error": map[string]any{}, "content": []any{}, "executed": false}),
			openCodeSSEFrame(t, "session.tool.durable", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_3"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribeEvents := ticket.SubscribeAgentChatEvents()
	defer unsubscribeEvents()
	changes, unsubscribeChanges := ticket.SubscribeAgentChatChanges()
	defer unsubscribeChanges()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	for _, name := range []string{"tool called", "tool success", "tool failed", "tool durable"} {
		event := nextAgentChatEvent(t, events)
		if event.SessionId != "ses_root" || event.Type != ticket.AgentChatEventRefresh {
			t.Fatalf("%s event = %+v, want ses_root refresh", name, event)
		}
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)
	select {
	case ids := <-changes:
		t.Fatalf("unexpected agent-chats-changed for tool lifecycle events: %v", ids)
	case <-time.After(100 * time.Millisecond):
	}
	chats, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	for _, chat := range chats {
		if chat.Unread {
			t.Fatalf("chat %s unread = true after tool lifecycle events, want false", chat.SessionId)
		}
	}
}

func TestAgentChatEventSubscriberRefreshesAgentChatOnSessionInboxEvents(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.inbox.enqueued", map[string]any{"sessionID": "ses_root"}),
			openCodeSSEFrame(t, "session.inbox.delivered", map[string]any{"sessionID": "ses_root"}),
			openCodeSSEFrame(t, "session.inbox.cancelled", map[string]any{"sessionID": "ses_root"}),
			openCodeSSEFrame(t, "session.inbox.delivery.changed", map[string]any{"sessionID": "ses_root"}),
			openCodeSSEFrame(t, "session.inbox.enqueued", map[string]any{"sessionID": "ses_unknown"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	changes, unsubscribeChanges := ticket.SubscribeAgentChatChanges()
	defer unsubscribeChanges()
	events, unsubscribeEvents := ticket.SubscribeAgentChatEvents()
	defer unsubscribeEvents()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	for _, name := range []string{"inbox enqueued", "inbox delivered", "inbox cancelled", "inbox delivery changed"} {
		event := nextAgentChatEvent(t, events)
		if event.SessionId != "ses_root" || event.Type != ticket.AgentChatEventRefresh {
			t.Fatalf("%s event = %+v, want ses_root refresh", name, event)
		}
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)
	select {
	case ids := <-changes:
		t.Fatalf("unexpected agent-chats-changed for inbox events: %v", ids)
	case <-time.After(100 * time.Millisecond):
	}
	chats, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	for _, chat := range chats {
		if chat.Unread {
			t.Fatalf("chat %s unread = true after inbox events, want false", chat.SessionId)
		}
	}
}

func TestAgentChatEventSubscriberReconnectsWithRefreshAfterStreamEnds(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.frames = [][]string{
			{
				openCodeSSEFrame(t, "session.text.delta", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "ordinal": 0, "delta": "one"}),
			},
			{
				openCodeSSEFrame(t, "session.text.delta", map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_2", "ordinal": 0, "delta": "two"}),
			},
		}
		f.hold = []bool{false, true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 20 * time.Millisecond
	sub.maxBackoff = 100 * time.Millisecond
	stop := sub.start()
	defer stop()

	first := nextAgentChatEvent(t, events)
	if first.Type != ticket.AgentChatEventDelta || first.SessionId != "ses_root" || first.Delta != "one" {
		t.Fatalf("first event = %+v, want first delta one", first)
	}
	refresh := nextAgentChatEvent(t, events)
	if refresh.SessionId != "ses_root" || refresh.Type != ticket.AgentChatEventRefresh {
		t.Fatalf("reconnect event = %+v, want ses_root refresh", refresh)
	}
	second := nextAgentChatEvent(t, events)
	if second.Type != ticket.AgentChatEventDelta || second.SessionId != "ses_root" || second.Delta != "two" {
		t.Fatalf("second event = %+v, want delta two after reconnect", second)
	}
	oc.mu.Lock()
	requests := append([]fakeOpenCodeEventRequest(nil), oc.requests...)
	oc.mu.Unlock()
	if len(requests) < 2 {
		t.Fatalf("event requests = %d, want at least 2 connections after disconnect", len(requests))
	}
	for i, req := range requests[:2] {
		if req.Path != "/api/event" || !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request %d = %+v, want authenticated GET /api/event", i, req)
		}
	}
}

func TestAgentChatEventSubscriberRetriesNonOKAndToleratesUnavailableStartup(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.statuses = []int{http.StatusServiceUnavailable, http.StatusOK}
		f.frames = [][]string{
			nil,
			{
				openCodeSSEFrame(t, "session.execution.succeeded", map[string]any{"sessionID": "ses_root"}),
			},
		}
		f.hold = []bool{false, true}
	})

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 20 * time.Millisecond
	sub.maxBackoff = 100 * time.Millisecond
	home := t.TempDir()
	t.Setenv("HOME", home)
	stop := sub.start()
	defer stop()

	time.Sleep(70 * time.Millisecond)
	if len(oc.requests) != 0 {
		t.Fatalf("requests before service file exists = %d, want 0", len(oc.requests))
	}
	writeServiceFile(t, home, oc.server.URL, oc.password)

	refresh := nextAgentChatEvent(t, events)
	if refresh.SessionId != "ses_root" || refresh.Type != ticket.AgentChatEventRefresh {
		t.Fatalf("event = %+v, want ses_root refresh after failed attempt then connect", refresh)
	}
	refresh = nextAgentChatEvent(t, events)
	if refresh.SessionId != "ses_root" || refresh.Type != ticket.AgentChatEventRefresh {
		t.Fatalf("second event = %+v, want ses_root refresh from execution succeeded", refresh)
	}
	oc.mu.Lock()
	requests := append([]fakeOpenCodeEventRequest(nil), oc.requests...)
	oc.mu.Unlock()
	if len(requests) < 2 {
		t.Fatalf("event requests = %+v, want retry after 503", requests)
	}
	if !requests[0].AuthOK || !requests[1].AuthOK {
		t.Fatalf("event requests = %+v, want authenticated attempts", requests)
	}
}

func TestAgentChatEventSubscriberBackoffIsBounded(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.statuses = []int{http.StatusInternalServerError, http.StatusInternalServerError, http.StatusInternalServerError, http.StatusInternalServerError, http.StatusInternalServerError, http.StatusInternalServerError}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 20 * time.Millisecond
	sub.maxBackoff = 60 * time.Millisecond
	stop := sub.start()
	time.Sleep(260 * time.Millisecond)
	stop()
	oc.mu.Lock()
	count := len(oc.requests)
	oc.mu.Unlock()
	if count < 3 {
		t.Fatalf("attempts in 260ms = %d, want retries with backoff", count)
	}
	if count > 8 {
		t.Fatalf("attempts in 260ms = %d, want bounded backoff rather than a tight loop", count)
	}
}
