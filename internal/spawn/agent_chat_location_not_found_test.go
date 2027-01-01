// Seam: opencode V2 HTTP boundary — Agent Chat operations against an httptest fake opencode
// server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	agentChatLocationNotFoundBodyWithDirectory    = `{"_tag":"LocationNotFoundError","location":{"directory":"/work/gone"},"message":"Location not found: /work/gone"}`
	agentChatLocationNotFoundBodyWithoutDirectory = `{"_tag":"LocationNotFoundError","message":"Location not found"}`
	agentChatSessionNotFoundBody                  = `{"_tag":"SessionNotFoundError","sessionID":"ses_chat","message":"Session not found"}`
	agentChatUnknownNotFoundBody                  = `{"_tag":"SomethingElseError","message":"upstream secret detail"}`
)

func assertAgentChatCodedError(t *testing.T, err error, code, message string) {
	t.Helper()
	if got := spawnErrorCode(err); got != code {
		t.Fatalf("err = %v (code %q), want code %q", err, got, code)
	}
	if got := spawnErrorMessage(t, err); got != message {
		t.Fatalf("err message = %q, want %q", got, message)
	}
}

func seedAgentChatWithHome(t *testing.T, db *gorm.DB, sessionId, home string) {
	t.Helper()
	seedAgentChatRow(t, db, sessionId)
	if err := db.Model(&ticket.AgentChat{}).Where("session_id = ?", sessionId).Update("home", home).Error; err != nil {
		t.Fatalf("set Agent Chat %s home: %v", sessionId, err)
	}
	markAgentChatHinted(t, db, sessionId)
}

func attachTicketHomeToSession(t *testing.T, rail miso.Rail, db *gorm.DB, sessionId, home string) {
	t.Helper()
	created, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Attached ticket", Home: home, Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create attached ticket: %v", err)
	}
	if _, err := ticket.Transition(rail, db, created.RecordId, ticket.StatusFollowed, "session="+sessionId); err != nil {
		t.Fatalf("follow attached ticket: %v", err)
	}
}

func assertAgentChatMovePayload(t *testing.T, body []byte, directory string) {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode move payload %q: %v", string(body), err)
	}
	if payload["directory"] != directory || payload["delivery"] != "steer" || len(payload) != 2 {
		t.Fatalf("move payload = %#v, want directory %q delivery steer", payload, directory)
	}
}

func assertAgentChatSendMove(t *testing.T, requests []fakeAgentChatSendRequest, path, directory string) {
	t.Helper()
	idx := -1
	for i, req := range requests {
		if req.Method == http.MethodPost && req.Path == path {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatalf("requests = %+v, want POST %s", requests, path)
	}
	req := requests[idx]
	if !req.AuthOK || req.Username != "opencode" || req.Password != "send-secret" {
		t.Fatalf("move request auth = %q/%q ok=%v, want opencode/send-secret", req.Username, req.Password, req.AuthOK)
	}
	assertAgentChatMovePayload(t, req.Body, directory)
}

func TestAgentChatPromptLocationNotFoundMovesSessionToAgentChatHomeAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	attachTicketHomeToSession(t, rail, db, "ses_chat", "ticket-home")
	chatDir := t.TempDir()
	ticketDir := t.TempDir()
	for name, dir := range map[string]string{"chat-home": chatDir, "ticket-home": ticketDir} {
		if _, err := createFixtureHomeOption(t, rail, db, name, dir); err != nil {
			t.Fatalf("create home option %s: %v", name, err)
		}
	}
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) { f.failLocationUntilMoved = true })

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
		t.Fatalf("result = %+v, want normal admitted message result", res)
	}
	requests := oc.snapshot()
	if len(requests) != 4 {
		t.Fatalf("requests = %+v, want failed session read, move, retried session read and prompt", requests)
	}
	for i, wantPath := range []string{"/api/session/ses_chat", "/api/session/ses_chat/move", "/api/session/ses_chat", "/api/session/ses_chat/prompt"} {
		method := http.MethodGet
		if i == 1 || i == 3 {
			method = http.MethodPost
		}
		if requests[i].Method != method || requests[i].Path != wantPath {
			t.Fatalf("request %d = %s %s, want %s %s", i, requests[i].Method, requests[i].Path, method, wantPath)
		}
	}
	assertAgentChatSendMove(t, requests, "/api/session/ses_chat/move", chatDir)
}

func TestAgentChatCompactLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) { f.failLocationUntilMoved = true })

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "/compact", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage /compact: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
		t.Fatalf("result = %+v, want normal compact result", res)
	}
	requests := oc.snapshot()
	want := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/session/ses_chat"},
		{http.MethodPost, "/api/session/ses_chat/move"},
		{http.MethodGet, "/api/session/ses_chat"},
		{http.MethodGet, "/api/session/ses_chat/message"},
		{http.MethodPost, "/api/session/ses_chat/compact"},
	}
	if len(requests) != len(want) {
		t.Fatalf("requests = %+v, want failed session read, move, retried session read, compact anchor and compact", requests)
	}
	for i, w := range want {
		if requests[i].Method != w.method || requests[i].Path != w.path {
			t.Fatalf("request %d = %s %s, want %s %s", i, requests[i].Method, requests[i].Path, w.method, w.path)
		}
	}
	assertAgentChatSendMove(t, requests, "/api/session/ses_chat/move", chatDir)
}

func TestAgentChatCommandSendLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.failLocationUntilMoved = true
		f.afterMoveStatus = http.StatusNoContent
	})

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "/review main...dev", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage /review: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "" {
		t.Fatalf("result = %+v, want normal command result", res)
	}
	requests := oc.snapshot()
	want := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/session/ses_chat"},
		{http.MethodPost, "/api/session/ses_chat/move"},
		{http.MethodGet, "/api/session/ses_chat"},
		{http.MethodPost, "/api/session/ses_chat/command"},
	}
	if len(requests) != len(want) {
		t.Fatalf("requests = %+v, want failed session read, move, retried session read and command", requests)
	}
	for i, w := range want {
		if requests[i].Method != w.method || requests[i].Path != w.path {
			t.Fatalf("request %d = %s %s, want %s %s", i, requests[i].Method, requests[i].Path, w.method, w.path)
		}
	}
	assertAgentChatSendMove(t, requests, "/api/session/ses_chat/move", chatDir)
}

func TestAgentChatPromptLocationNotFoundFallsBackToAttachedTicketHome(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	markAgentChatHinted(t, db, "ses_chat")
	attachTicketHomeToSession(t, rail, db, "ses_chat", "ticket-home")
	ticketDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "ticket-home", ticketDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) { f.failLocationUntilMoved = true })

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
		t.Fatalf("result = %+v, want normal admitted message result", res)
	}
	requests := oc.snapshot()
	if len(requests) != 4 {
		t.Fatalf("requests = %+v, want failed session read, move, retried session read and prompt", requests)
	}
	assertAgentChatSendMove(t, requests, "/api/session/ses_chat/move", ticketDir)
}

func assertAgentChatOpenCodeMove(t *testing.T, requests []fakeAgentChatOpenCodeRequest, path, directory, password string) {
	t.Helper()
	idx := -1
	for i, req := range requests {
		if req.Method == http.MethodPost && req.Path == path {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatalf("requests = %+v, want POST %s", requests, path)
	}
	req := requests[idx]
	if !req.AuthOK || req.Username != "opencode" || req.Password != password {
		t.Fatalf("move request auth = %q/%q ok=%v, want opencode/%s", req.Username, req.Password, req.AuthOK, password)
	}
	assertAgentChatMovePayload(t, req.Body, directory)
}

func TestAgentChatCommandListLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})

	got, err := ListAgentChatCommands(rail, db, "ses_chat")
	if err != nil {
		t.Fatalf("ListAgentChatCommands: %v", err)
	}
	if got.SessionId != "ses_chat" || len(got.Commands) != 5 {
		t.Fatalf("commands = %+v, want normal command list with local and upstream commands", got)
	}
	requests := oc.snapshotRequests()
	want := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/session/ses_chat"},
		{http.MethodPost, "/api/session/ses_chat/move"},
		{http.MethodGet, "/api/session/ses_chat"},
		{http.MethodGet, "/api/command"},
	}
	if len(requests) != len(want) {
		t.Fatalf("requests = %+v, want failed session read, move and retried command list", requests)
	}
	for i, w := range want {
		if requests[i].Method != w.method || requests[i].Path != w.path {
			t.Fatalf("request %d = %s %s, want %s %s", i, requests[i].Method, requests[i].Path, w.method, w.path)
		}
	}
	assertAgentChatOpenCodeMove(t, requests, "/api/session/ses_chat/move", chatDir, oc.password)
}

func TestAgentChatMessagePageLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.messageStatus = http.StatusNotFound
		f.messageBody = agentChatLocationNotFoundBodyWithDirectory
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"recovered"}]}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if got.SessionId != "ses_chat" || len(got.Messages) != 1 || got.Messages[0].Text != "recovered" {
		t.Fatalf("messages = %+v, want normal message page result", got)
	}
	requests := oc.snapshotRequests()
	moveIdx := -1
	messageIdxs := make([]int, 0)
	for i, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move" {
			moveIdx = i
		}
		if req.Method == http.MethodGet && req.Path == "/api/session/ses_chat/message" {
			messageIdxs = append(messageIdxs, i)
		}
	}
	if moveIdx < 0 || len(messageIdxs) != 2 || messageIdxs[0] > moveIdx || messageIdxs[1] < moveIdx {
		t.Fatalf("requests = %+v, want failed message page, move and retried message page", requests)
	}
	assertAgentChatOpenCodeMove(t, requests, "/api/session/ses_chat/move", chatDir, oc.password)
}

func TestAgentChatInboxFetchLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxStatus = http.StatusNotFound
		f.inboxBody = agentChatLocationNotFoundBodyWithDirectory
		f.inboxBodies["ses_chat"] = `{"data":[{"id":"msg_queued","type":"user","time":{"created":1000},"payload":{"text":"restore","files":[]}}]}`
		f.messageStatus = http.StatusNotFound
		f.messageBody = agentChatLocationNotFoundBodyWithDirectory
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"recovered"}]}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 || got.Messages[0].Text != "recovered" {
		t.Fatalf("messages = %+v, want normal message page after recovery", got.Messages)
	}
	if len(got.QueuedMessages) != 1 || got.QueuedMessages[0].ID != "msg_queued" || got.QueuedMessages[0].Text != "restore" {
		t.Fatalf("queued messages = %+v, want inbox read after recovery", got.QueuedMessages)
	}
	requests := oc.snapshotRequests()
	moveIdxs := make([]int, 0)
	inboxIdxs := make([]int, 0)
	messageIdxs := make([]int, 0)
	for i, req := range requests {
		switch {
		case req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move":
			moveIdxs = append(moveIdxs, i)
		case req.Method == http.MethodGet && req.Path == "/api/session/ses_chat/inbox":
			inboxIdxs = append(inboxIdxs, i)
		case req.Method == http.MethodGet && req.Path == "/api/session/ses_chat/message":
			messageIdxs = append(messageIdxs, i)
		}
	}
	if len(moveIdxs) != 1 {
		t.Fatalf("move requests = %d (%+v), want exactly one move", len(moveIdxs), requests)
	}
	moveIdx := moveIdxs[0]
	if len(inboxIdxs) != 2 || inboxIdxs[0] > moveIdx || inboxIdxs[1] < moveIdx {
		t.Fatalf("inbox request indexes = %v with move %d, want failed fetch then retried fetch", inboxIdxs, moveIdx)
	}
	if len(messageIdxs) != 1 || messageIdxs[0] < moveIdx {
		t.Fatalf("message request indexes = %v with move %d, want message page after recovery", messageIdxs, moveIdx)
	}
	assertAgentChatOpenCodeMove(t, requests, "/api/session/ses_chat/move", chatDir, oc.password)
}

func TestAgentChatInboxOnlyLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxStatus = http.StatusNotFound
		f.inboxBody = agentChatLocationNotFoundBodyWithDirectory
		f.inboxBodies["ses_chat"] = `{"data":[{"id":"msg_queued","type":"user","time":{"created":1000},"payload":{"text":"restore","files":[]}}]}`
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"recovered"}]}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.QueuedMessages) != 1 || got.QueuedMessages[0].ID != "msg_queued" || got.QueuedMessages[0].Text != "restore" {
		t.Fatalf("queued messages = %+v, want queued message after inbox location recovery", got.QueuedMessages)
	}
	if len(got.Messages) != 1 || got.Messages[0].Text != "recovered" {
		t.Fatalf("messages = %+v, want normal message page after recovery", got.Messages)
	}
	requests := oc.snapshotRequests()
	moveIdxs := make([]int, 0)
	inboxIdxs := make([]int, 0)
	messageIdxs := make([]int, 0)
	for i, req := range requests {
		switch {
		case req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move":
			moveIdxs = append(moveIdxs, i)
		case req.Method == http.MethodGet && req.Path == "/api/session/ses_chat/inbox":
			inboxIdxs = append(inboxIdxs, i)
		case req.Method == http.MethodGet && req.Path == "/api/session/ses_chat/message":
			messageIdxs = append(messageIdxs, i)
		}
	}
	if len(moveIdxs) != 1 {
		t.Fatalf("move requests = %d (%+v), want exactly one move", len(moveIdxs), requests)
	}
	moveIdx := moveIdxs[0]
	if len(inboxIdxs) != 2 || inboxIdxs[0] > moveIdx || inboxIdxs[1] < moveIdx {
		t.Fatalf("inbox request indexes = %v with move %d, want failed fetch then retried fetch", inboxIdxs, moveIdx)
	}
	if len(messageIdxs) != 1 || messageIdxs[0] < moveIdx {
		t.Fatalf("message request indexes = %v with move %d, want message page after recovery", messageIdxs, moveIdx)
	}
	assertAgentChatOpenCodeMove(t, requests, "/api/session/ses_chat/move", chatDir, oc.password)
}

func TestAgentChatMessageLoadInboxLocationNotFoundRetriesOnceWithoutSecondRecovery(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxStatus = http.StatusNotFound
		f.inboxBody = agentChatLocationNotFoundBodyWithDirectory
		f.persistLocationFailureAfterMove = true
		f.pages[""] = `{"data":[],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	_, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")
	requests := oc.snapshotRequests()
	moveCount := 0
	inboxCount := 0
	for _, req := range requests {
		switch {
		case req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move":
			moveCount++
		case req.Method == http.MethodGet && req.Path == "/api/session/ses_chat/inbox":
			inboxCount++
		}
	}
	if moveCount != 1 {
		t.Fatalf("move requests = %d (%+v), want exactly one move without recursive recovery", moveCount, requests)
	}
	if inboxCount != 2 {
		t.Fatalf("inbox requests = %d (%+v), want one failed attempt and one retry without further recovery", inboxCount, requests)
	}
}

func TestAgentChatCancelInboxFetchLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxStatus = http.StatusNotFound
		f.inboxBody = agentChatLocationNotFoundBodyWithDirectory
		f.inboxBodies["ses_chat"] = `{"data":[{"id":"msg_queued","type":"user","time":{"created":1000},"payload":{"text":"restore","files":[]}}]}`
		f.pages[""] = `{"data":[],"cursor":{"previous":"","next":""}}`
	})

	res, err := CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	if err != nil {
		t.Fatalf("CancelAgentChatMessage: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_queued" || !res.Cancelled || res.Text != "restore" {
		t.Fatalf("result = %+v, want normal cancelled queued message result", res)
	}
	requests := oc.snapshotRequests()
	moveIdx := -1
	inboxIdxs := make([]int, 0)
	for i, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move" {
			moveIdx = i
		}
		if req.Method == http.MethodGet && req.Path == "/api/session/ses_chat/inbox" {
			inboxIdxs = append(inboxIdxs, i)
		}
	}
	if moveIdx < 0 || len(inboxIdxs) != 2 || inboxIdxs[0] > moveIdx || inboxIdxs[1] < moveIdx {
		t.Fatalf("requests = %+v, want failed inbox fetch, move and retried cancel flow", requests)
	}
	assertAgentChatOpenCodeMove(t, requests, "/api/session/ses_chat/move", chatDir, oc.password)
}

func TestAgentChatCancelInboxDeleteLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxBodies["ses_chat"] = `{"data":[{"id":"msg_queued","type":"user","time":{"created":1000},"payload":{"text":"restore","files":[]}}]}`
		f.inboxDeleteStatus = http.StatusNotFound
		f.inboxDeleteBody = agentChatLocationNotFoundBodyWithDirectory
		f.pages[""] = `{"data":[],"cursor":{"previous":"","next":""}}`
	})

	res, err := CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	if err != nil {
		t.Fatalf("CancelAgentChatMessage: %v", err)
	}
	if res.SessionId != "ses_chat" || res.MessageId != "msg_queued" || !res.Cancelled || res.Text != "restore" {
		t.Fatalf("result = %+v, want normal cancelled queued message result", res)
	}
	requests := oc.snapshotRequests()
	moveIdx := -1
	deleteIdxs := make([]int, 0)
	for i, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move" {
			moveIdx = i
		}
		if req.Method == http.MethodDelete && req.Path == "/api/session/ses_chat/inbox/msg_queued" {
			deleteIdxs = append(deleteIdxs, i)
		}
	}
	if moveIdx < 0 || len(deleteIdxs) != 2 || deleteIdxs[0] > moveIdx || deleteIdxs[1] < moveIdx {
		t.Fatalf("requests = %+v, want failed inbox delete, move and retried cancel flow", requests)
	}
	assertAgentChatOpenCodeMove(t, requests, "/api/session/ses_chat/move", chatDir, oc.password)
}

func TestAgentChatDiffLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`
		f.diffStatus = http.StatusNotFound
		f.diffBody = agentChatLocationNotFoundBodyWithDirectory
		f.diffBodyAfterMove = `{"data":[{"file":"a.go","patch":"diff --git a/a.go b/a.go\n","additions":1,"deletions":0,"status":"added"}]}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatDiff(rail, db, "ses_chat")
	if err != nil {
		t.Fatalf("GetAgentChatDiff: %v", err)
	}
	if len(got.Files) != 1 || got.Files[0].File != "a.go" || got.Files[0].StatusLabel != "Added" {
		t.Fatalf("files = %+v, want normal diff result after recovery", got.Files)
	}
	requests, diffRequests := oc.snapshot()
	if len(diffRequests) != 2 {
		t.Fatalf("diff requests = %+v, want failed diff and retried diff", diffRequests)
	}
	moveIdx := -1
	for i, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move" {
			moveIdx = i
			if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
				t.Fatalf("move request auth = %q/%q ok=%v, want opencode/%s", req.Username, req.Password, req.AuthOK, oc.password)
			}
			assertAgentChatMovePayload(t, req.Body, chatDir)
			break
		}
	}
	if moveIdx < 0 {
		t.Fatalf("requests = %+v, want POST /api/session/ses_chat/move", requests)
	}
}

func TestAgentChatDiffUpstreamErrorMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`
		f.diffStatus = http.StatusInternalServerError
		f.diffBody = `{"error":"location gone"}`
		f.diffBodyAfterMove = `{"data":[{"file":"a.go","patch":"diff --git a/a.go b/a.go\n","additions":1,"deletions":0,"status":"added"}]}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatDiff(rail, db, "ses_chat")
	if err != nil {
		t.Fatalf("GetAgentChatDiff: %v", err)
	}
	if len(got.Files) != 1 || got.Files[0].File != "a.go" || got.Files[0].StatusLabel != "Added" {
		t.Fatalf("files = %+v, want normal diff result after recovery", got.Files)
	}
	requests, diffRequests := oc.snapshot()
	if len(diffRequests) != 2 {
		t.Fatalf("diff requests = %+v, want failed diff and retried diff", diffRequests)
	}
	moveIdx := -1
	for i, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move" {
			moveIdx = i
			assertAgentChatMovePayload(t, req.Body, chatDir)
			break
		}
	}
	if moveIdx < 0 {
		t.Fatalf("requests = %+v, want POST /api/session/ses_chat/move", requests)
	}
}

func TestAgentChatDiffUpstreamErrorAfterMoveRetriesOnceAndKeepsError(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`
		f.diffStatus = http.StatusInternalServerError
		f.diffStatusAfterMove = http.StatusInternalServerError
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	_, err := GetAgentChatDiff(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentChatFailed, "OpenCode diff request returned status 500")
	requests, diffRequests := oc.snapshot()
	if len(diffRequests) != 2 {
		t.Fatalf("diff requests = %+v, want failed diff and one retry", diffRequests)
	}
	moves := 0
	for _, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move" {
			moves++
		}
	}
	if moves != 1 {
		t.Fatalf("move requests = %d, want 1", moves)
	}
}

func TestAgentChatLocationRecoveryPreservesLocationErrorForUnusableHome(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, rail miso.Rail, db *gorm.DB)
	}{
		{
			name:  "missing Home Option",
			setup: func(t *testing.T, rail miso.Rail, db *gorm.DB) {},
		},
		{
			name: "inactive Home Option",
			setup: func(t *testing.T, rail miso.Rail, db *gorm.DB) {
				entry, err := createFixtureHomeOption(t, rail, db, "chat-home", t.TempDir())
				if err != nil {
					t.Fatalf("create home option: %v", err)
				}
				if _, err := homeoption.Delete(rail, db, entry.RecordId); err != nil {
					t.Fatalf("delete home option: %v", err)
				}
			},
		},
		{
			name: "missing path",
			setup: func(t *testing.T, rail miso.Rail, db *gorm.DB) {
				if _, err := createFixtureHomeOption(t, rail, db, "chat-home", filepath.Join(t.TempDir(), "missing")); err != nil {
					t.Fatalf("create home option: %v", err)
				}
			},
		},
		{
			name: "non-directory path",
			setup: func(t *testing.T, rail miso.Rail, db *gorm.DB) {
				file := filepath.Join(t.TempDir(), "file.txt")
				if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
					t.Fatalf("write file: %v", err)
				}
				if _, err := createFixtureHomeOption(t, rail, db, "chat-home", file); err != nil {
					t.Fatalf("create home option: %v", err)
				}
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
			c.setup(t, rail, db)
			oc := newFakeAgentChatSendOpenCode(t)
			home := t.TempDir()
			t.Setenv("HOME", home)
			writeServiceFile(t, home, oc.server.URL, oc.password)
			oc.set(func(f *fakeAgentChatSendOpenCode) { f.failLocationUntilMoved = true })

			_, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
			assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")
			requests := oc.snapshot()
			if len(requests) != 1 || requests[0].Path != "/api/session/ses_chat" {
				t.Fatalf("requests = %+v, want one session read and no move", requests)
			}
		})
	}
}

func TestAgentChatLocationRecoveryPreservesLocationErrorWhenMoveFails(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.failLocationUntilMoved = true
		f.moveStatus = http.StatusInternalServerError
	})

	_, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")
	requests := oc.snapshot()
	paths := make([]string, 0, len(requests))
	for _, req := range requests {
		paths = append(paths, req.Path)
	}
	want := []string{"/api/session/ses_chat", "/api/session/ses_chat/move"}
	if len(paths) != len(want) || paths[0] != want[0] || paths[1] != want[1] {
		t.Fatalf("request paths = %v, want %v with no retry after move failure", paths, want)
	}
}

func TestAgentChatLocationRecoveryReturnsRetryFailureWithoutLooping(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})

	_, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")
	requests := oc.snapshot()
	paths := make([]string, 0, len(requests))
	for _, req := range requests {
		paths = append(paths, req.Path)
	}
	want := []string{
		"/api/session/ses_chat",
		"/api/session/ses_chat/move",
		"/api/session/ses_chat",
	}
	if len(paths) != len(want) {
		t.Fatalf("request paths = %v, want %v without a second recovery", paths, want)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("request paths = %v, want %v", paths, want)
		}
	}
}

func agentChatSendPaths(requests []fakeAgentChatSendRequest) []string {
	paths := make([]string, 0, len(requests))
	for _, req := range requests {
		paths = append(paths, req.Path)
	}
	return paths
}

func TestAgentChatNonLocationNotFoundPromptFailuresDoNotMoveSession(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	cases := []struct {
		name    string
		text    string
		body    string
		code    string
		message string
		path    string
	}{
		{
			name:    "command not found",
			text:    "/missing",
			body:    `{"_tag":"CommandNotFoundError","command":"missing","message":"Command not found"}`,
			code:    ErrCodeAgentCommandNotFound,
			message: `OpenCode command "missing" was not found`,
			path:    "/api/session/ses_chat/command",
		},
		{
			name:    "session not found",
			text:    "hello",
			body:    agentChatSessionNotFoundBody,
			code:    ErrCodeAgentSessionNotFound,
			message: "OpenCode session ses_chat not found",
			path:    "/api/session/ses_chat/prompt",
		},
		{
			name:    "unknown 404 body",
			text:    "hello",
			body:    agentChatUnknownNotFoundBody,
			code:    ErrCodeAgentSessionNotFound,
			message: "OpenCode session ses_chat not found",
			path:    "/api/session/ses_chat/prompt",
		},
	}
	for _, c := range cases {
		oc.set(func(f *fakeAgentChatSendOpenCode) {
			f.status = http.StatusNotFound
			f.body = c.body
			f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
			f.requests = nil
		})
		_, err := SendAgentChatMessage(rail, db, "ses_chat", c.text, "", nil)
		assertAgentChatCodedError(t, err, c.code, c.message)
		paths := agentChatSendPaths(oc.snapshot())
		if len(paths) != 2 || paths[0] != "/api/session/ses_chat" || paths[1] != c.path {
			t.Fatalf("%s paths = %v, want session read then %s with no move", c.name, paths, c.path)
		}
	}
}

func TestAgentChatNonLocationNotFoundListAndMessageFailuresDoNotMoveSession(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	cases := []struct {
		name string
		call func() error
		body string
	}{
		{
			name: "command list session not found",
			call: func() error {
				_, err := ListAgentChatCommands(rail, db, "ses_chat")
				return err
			},
			body: agentChatSessionNotFoundBody,
		},
		{
			name: "command list unknown 404",
			call: func() error {
				_, err := ListAgentChatCommands(rail, db, "ses_chat")
				return err
			},
			body: agentChatUnknownNotFoundBody,
		},
		{
			name: "message page session not found",
			call: func() error {
				_, err := GetAgentChatMessages(rail, db, "ses_chat", "")
				return err
			},
			body: agentChatSessionNotFoundBody,
		},
		{
			name: "message page unknown 404",
			call: func() error {
				_, err := GetAgentChatMessages(rail, db, "ses_chat", "")
				return err
			},
			body: agentChatUnknownNotFoundBody,
		},
	}
	for _, c := range cases {
		oc.set(func(f *fakeAgentChatOpenCode) {
			f.status = http.StatusNotFound
			f.body = c.body
			f.requests = nil
		})
		err := c.call()
		assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
		for _, req := range oc.snapshotRequests() {
			if req.Path == "/api/session/ses_chat/move" {
				t.Fatalf("%s requests = %+v, must not move session", c.name, oc.snapshotRequests())
			}
		}
	}
}

func TestAgentChatDiffNonLocationNotFoundFailuresDoNotMoveSession(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	for _, body := range []string{agentChatSessionNotFoundBody, agentChatUnknownNotFoundBody} {
		oc.set(func(f *fakeAgentChatDiffOpenCode) {
			f.diffStatus = http.StatusNotFound
			f.diffBody = body
		})
		_, err := GetAgentChatDiff(rail, db, "ses_chat")
		assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
		requests, _ := oc.snapshot()
		for _, req := range requests {
			if req.Path == "/api/session/ses_chat/move" {
				t.Fatalf("diff requests = %+v, must not move session for %s", requests, body)
			}
		}
	}
}

func TestAgentChatPromptLocationNotFoundFallsBackToAttachedTicketHomeWhenChatHomePathIsUnusable(t *testing.T) {
	cases := []struct {
		name string
		path func(t *testing.T) string
	}{
		{
			name: "missing path",
			path: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "missing")
			},
		},
		{
			name: "non-directory path",
			path: func(t *testing.T) string {
				file := filepath.Join(t.TempDir(), "file.txt")
				if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
					t.Fatalf("write file: %v", err)
				}
				return file
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatWithHome(t, db, "ses_chat", "bad-home")
			attachTicketHomeToSession(t, rail, db, "ses_chat", "ticket-home")
			if _, err := createFixtureHomeOption(t, rail, db, "bad-home", c.path(t)); err != nil {
				t.Fatalf("create invalid home option: %v", err)
			}
			ticketDir := t.TempDir()
			if _, err := createFixtureHomeOption(t, rail, db, "ticket-home", ticketDir); err != nil {
				t.Fatalf("create ticket home option: %v", err)
			}
			oc := newFakeAgentChatSendOpenCode(t)
			home := t.TempDir()
			t.Setenv("HOME", home)
			writeServiceFile(t, home, oc.server.URL, oc.password)
			oc.set(func(f *fakeAgentChatSendOpenCode) { f.failLocationUntilMoved = true })

			res, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
			if err != nil {
				t.Fatalf("SendAgentChatMessage: %v", err)
			}
			if res.SessionId != "ses_chat" || res.MessageId != "msg_admitted" {
				t.Fatalf("result = %+v, want normal admitted message result", res)
			}
			requests := oc.snapshot()
			if len(requests) != 4 {
				t.Fatalf("requests = %+v, want failed session read, move, retried session read and prompt", requests)
			}
			assertAgentChatSendMove(t, requests, "/api/session/ses_chat/move", ticketDir)
		})
	}
}

func TestAgentChatPromptLocationNotFoundMapsToLocationNotFoundCodeAndMessage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})

	_, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")
}

func TestAgentChatCompactLocationNotFoundMapsToLocationNotFoundCodeAndMessage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithoutDirectory
	})

	_, err := SendAgentChatMessage(rail, db, "ses_chat", "/compact", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location not found")
}

func TestAgentChatCommandSendLocationNotFoundMapsAndKeepsOtherNotFoundCodes(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})
	_, err := SendAgentChatMessage(rail, db, "ses_chat", "/review", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = `{"_tag":"CommandNotFoundError","command":"missing","message":"Command not found"}`
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
	})
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "/missing", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentCommandNotFound, `OpenCode command "missing" was not found`)

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatSessionNotFoundBody
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
	})
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "/review", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatUnknownNotFoundBody
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
	})
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "/review", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
}

func TestAgentChatCommandListLocationNotFoundMapsAndKeepsSessionNotFoundCode(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})
	_, err := ListAgentChatCommands(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatSessionNotFoundBody
	})
	_, err = ListAgentChatCommands(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatUnknownNotFoundBody
	})
	_, err = ListAgentChatCommands(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
}

func TestAgentChatMessagePageLocationNotFoundMapsAndKeepsSessionNotFoundCode(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})
	_, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatSessionNotFoundBody
	})
	_, err = GetAgentChatMessages(rail, db, "ses_chat", "")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatUnknownNotFoundBody
	})
	_, err = GetAgentChatMessages(rail, db, "ses_chat", "")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
}

func TestAgentChatCancelInboxNotFoundMapsLocationAndKeepsSessionNotFoundCodes(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxBodies["ses_chat"] = `{"data":[{"id":"msg_queued","type":"user","time":{"created":1000},"payload":{"text":"restore","files":[]}}]}`
		f.inboxDeleteStatus = http.StatusNotFound
		f.inboxDeleteBody = agentChatLocationNotFoundBodyWithDirectory
	})

	_, err := CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxDeleteStatus = http.StatusNotFound
		f.inboxDeleteBody = agentChatSessionNotFoundBody
	})
	_, err = CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxDeleteStatus = http.StatusNotFound
		f.inboxDeleteBody = agentChatUnknownNotFoundBody
	})
	_, err = CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxDeleteStatus = 0
		f.inboxDeleteBody = ""
		f.inboxStatus = http.StatusNotFound
		f.inboxBody = agentChatLocationNotFoundBodyWithDirectory
	})
	_, err = CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")
}

func TestAgentChatDiffLocationNotFoundMapsAndKeepsSessionNotFoundCode(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`
		f.diffStatus = http.StatusNotFound
		f.diffBody = agentChatLocationNotFoundBodyWithDirectory
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	_, err := GetAgentChatDiff(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.diffStatus = http.StatusNotFound
		f.diffBody = agentChatSessionNotFoundBody
	})
	_, err = GetAgentChatDiff(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.diffStatus = http.StatusNotFound
		f.diffBody = agentChatUnknownNotFoundBody
	})
	_, err = GetAgentChatDiff(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
}
