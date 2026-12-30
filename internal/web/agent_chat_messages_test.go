// Seam: web HTTP handlers — GET /ticket/agent-chats/messages through the miso gin router with a
// temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
)

type agentChatImageData struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Url         string `json:"url"`
}

type agentChatLocalFileData struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Url         string `json:"url"`
	Href        string `json:"href"`
}

type agentChatMessagesData struct {
	SessionId string `json:"sessionId"`
	MaxImages int    `json:"maxImages"`
	Messages  []struct {
		ID         string                   `json:"id"`
		Role       string                   `json:"role"`
		Text       string                   `json:"text"`
		CreatedAt  int64                    `json:"createdAt"`
		Images     []agentChatImageData     `json:"images"`
		LocalFiles []agentChatLocalFileData `json:"localFiles"`
		Error      string                   `json:"error"`
		Parts      json.RawMessage          `json:"parts"`
	} `json:"messages"`
	QueuedMessages []struct {
		ID         string                   `json:"id"`
		Role       string                   `json:"role"`
		Text       string                   `json:"text"`
		CreatedAt  int64                    `json:"createdAt"`
		Images     []agentChatImageData     `json:"images"`
		LocalFiles []agentChatLocalFileData `json:"localFiles"`
	} `json:"queuedMessages"`
	NextCursor   *string `json:"nextCursor"`
	PendingForms []struct {
		ID        string           `json:"id"`
		SessionId string           `json:"sessionId"`
		Title     string           `json:"title"`
		Metadata  map[string]any   `json:"metadata"`
		Fields    []map[string]any `json:"fields"`
	} `json:"pendingForms"`
	PendingPermissions []struct {
		ID        string         `json:"id"`
		SessionId string         `json:"sessionId"`
		Action    string         `json:"action"`
		Resources []string       `json:"resources"`
		Save      []string       `json:"save"`
		Metadata  map[string]any `json:"metadata"`
		Source    map[string]any `json:"source"`
		Message   string         `json:"message"`
	} `json:"pendingPermissions"`
	SettledForms []struct {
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
	} `json:"settledForms"`
}

func removeWebServiceFile() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(home, ".local", "state", "opencode", "service.json"))
}

func seedWebAgentChat(t *testing.T, sessionId string) {
	t.Helper()
	if err := testDB.Create(&ticket.AgentChat{
		RecordId:  idutil.New(),
		SessionId: sessionId,
		Agent:     spawn.AgentOpencode,
		CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed Agent Chat %s: %v", sessionId, err)
	}
}

func TestAgentChatMessagesEndpointReturnsChronologicalHistoryAndValidatesRequest(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_chat")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_chat", Directory: "/dir-agent-chat"}}
		f.messagePages["ses_web_chat"] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_3","time":{"created":3000},"type":"assistant","content":[
						{"type":"text","text":"Newest **answer**"},
						{"type":"reasoning","text":"hidden reasoning"},
						{"type":"tool","id":"call_1","name":"shell","state":{"status":"completed","input":{"command":"secret tool"}}},
						{"type":"tool","id":"call_q1","name":"question","time":{"created":2500},"state":{"status":"completed","input":{"questions":[{"header":"Deploy","question":"Which target?"},{"header":"Notes","question":"Anything else?"}]},"metadata":{"answers":[["Prod","Staging"],["none"]]}}}
					]},
					{"id":"msg_2","time":{"created":2000},"type":"assistant","content":[
						{"type":"reasoning","text":"thinking only"}
					]},
					{"id":"msg_compact","time":{"created":1500},"type":"compaction","status":"completed","reason":"manual","summary":"<template>\n## Summary\n\nKept **details**\n</template>","tokens":{"input":10},"cost":1},
					{"id":"msg_1","time":{"created":1000},"type":"user","text":"First line\nSecond line"}
				],
				"cursor": {"previous":"prev","next":"older_page"}
			}`,
			"older_page": `{
				"data": [
					{"id":"msg_0","time":{"created":500},"type":"user","text":"Original prompt"}
				],
				"cursor": {"previous":"prev","next":""}
			}`,
		}
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_chat", "")
	resp := decodeResp[agentChatMessagesData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/messages: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_chat" {
		t.Fatalf("sessionId = %q, want ses_web_chat", resp.Data.SessionId)
	}
	if len(resp.Data.Messages) != 3 {
		t.Fatalf("messages = %+v, want user, compaction and assistant", resp.Data.Messages)
	}
	if resp.Data.Messages[0].ID != "msg_1" || resp.Data.Messages[0].Role != "user" ||
		resp.Data.Messages[0].Text != "First line\nSecond line" || resp.Data.Messages[0].CreatedAt != 1000 {
		t.Fatalf("messages[0] = %+v, want chronological user message", resp.Data.Messages[0])
	}
	if resp.Data.Messages[1].ID != "msg_compact" || resp.Data.Messages[1].Role != "compaction" ||
		resp.Data.Messages[1].Text != "## Summary\n\nKept **details**" || resp.Data.Messages[1].CreatedAt != 1500 {
		t.Fatalf("messages[1] = %+v, want chronological compaction message", resp.Data.Messages[1])
	}
	if resp.Data.Messages[2].ID != "msg_3" || resp.Data.Messages[2].Role != "assistant" ||
		resp.Data.Messages[2].Text != "Newest **answer**" || resp.Data.Messages[2].CreatedAt != 3000 {
		t.Fatalf("messages[2] = %+v, want chronological assistant message", resp.Data.Messages[2])
	}
	if len(resp.Data.Messages[0].Parts) != 0 || len(resp.Data.Messages[1].Parts) != 0 {
		t.Fatalf("non-assistant parts = %s/%s, want omitted", resp.Data.Messages[0].Parts, resp.Data.Messages[1].Parts)
	}
	if len(resp.Data.Messages[2].Parts) == 0 {
		t.Fatalf("assistant parts field is missing, want parts array")
	}
	var parts []map[string]json.RawMessage
	if err := json.Unmarshal(resp.Data.Messages[2].Parts, &parts); err != nil {
		t.Fatalf("assistant parts %s: %v", resp.Data.Messages[2].Parts, err)
	}
	if len(parts) != 2 {
		t.Fatalf("assistant parts = %+v, want text and tool parts", parts)
	}
	if len(parts[0]) != 2 {
		t.Fatalf("text part = %+v, want only type and text fields", parts[0])
	}
	var partType, partText string
	if err := json.Unmarshal(parts[0]["type"], &partType); err != nil || partType != "text" {
		t.Fatalf("text part type = %s, want text", parts[0]["type"])
	}
	if err := json.Unmarshal(parts[0]["text"], &partText); err != nil || partText != "Newest **answer**" {
		t.Fatalf("text part text = %s, want Newest **answer**", parts[0]["text"])
	}
	for _, key := range []string{"type", "id", "name", "status", "statusLabel", "input", "output", "error", "truncated", "createdAt"} {
		if _, ok := parts[1][key]; !ok {
			t.Fatalf("tool part = %+v, missing %q", parts[1], key)
		}
	}
	var toolID, toolName, toolStatus, toolStatusLabel, toolOutput, toolError string
	var toolTruncated bool
	var toolCreatedAt int64
	var toolInput map[string]any
	if err := json.Unmarshal(parts[1]["id"], &toolID); err != nil || toolID != "call_1" {
		t.Fatalf("tool id = %s, want call_1", parts[1]["id"])
	}
	if err := json.Unmarshal(parts[1]["name"], &toolName); err != nil || toolName != "shell" {
		t.Fatalf("tool name = %s, want shell", parts[1]["name"])
	}
	if err := json.Unmarshal(parts[1]["status"], &toolStatus); err != nil || toolStatus != "completed" {
		t.Fatalf("tool status = %s, want completed", parts[1]["status"])
	}
	if err := json.Unmarshal(parts[1]["statusLabel"], &toolStatusLabel); err != nil || toolStatusLabel != "Completed" {
		t.Fatalf("tool statusLabel = %s, want Completed", parts[1]["statusLabel"])
	}
	if err := json.Unmarshal(parts[1]["input"], &toolInput); err != nil || len(toolInput) != 1 || toolInput["command"] != "secret tool" {
		t.Fatalf("tool input = %s, want command secret tool", parts[1]["input"])
	}
	if err := json.Unmarshal(parts[1]["output"], &toolOutput); err != nil || toolOutput != "" {
		t.Fatalf("tool output = %s, want empty string", parts[1]["output"])
	}
	if err := json.Unmarshal(parts[1]["error"], &toolError); err != nil || toolError != "" {
		t.Fatalf("tool error = %s, want empty string", parts[1]["error"])
	}
	if err := json.Unmarshal(parts[1]["truncated"], &toolTruncated); err != nil || toolTruncated {
		t.Fatalf("tool truncated = %s, want false", parts[1]["truncated"])
	}
	if err := json.Unmarshal(parts[1]["createdAt"], &toolCreatedAt); err != nil || toolCreatedAt != 0 {
		t.Fatalf("tool createdAt = %s, want 0", parts[1]["createdAt"])
	}
	if resp.Data.NextCursor == nil || *resp.Data.NextCursor != "older_page" {
		t.Fatalf("nextCursor = %v, want older_page", resp.Data.NextCursor)
	}
	if resp.Data.PendingForms == nil || len(resp.Data.PendingForms) != 0 {
		t.Fatalf("pendingForms = %#v, want empty array", resp.Data.PendingForms)
	}
	body := raw.Body.String()
	for _, excluded := range []string{"hidden reasoning", "thinking only", "providerID", `"cost"`, `"tokens"`} {
		if strings.Contains(body, excluded) {
			t.Fatalf("response body = %s, must omit %q", body, excluded)
		}
	}
	if !strings.Contains(body, `"pendingForms":[]`) {
		t.Fatalf("response body = %s, want pendingForms empty array", body)
	}
	if !strings.Contains(body, `"settledForms":[`) {
		t.Fatalf("response body = %s, want settledForms array", body)
	}
	if len(resp.Data.SettledForms) != 1 {
		t.Fatalf("settledForms = %+v, want one answered form", resp.Data.SettledForms)
	}
	settled := resp.Data.SettledForms[0]
	if settled.ID != "call_q1" || settled.MessageId != "msg_3" || settled.CreatedAt != 2500 || settled.Status != "answered" || settled.StatusLabel != "Answered" {
		t.Fatalf("settled form = %+v, want call_q1/msg_3/2500/answered/Answered", settled)
	}
	if len(settled.Questions) != 2 ||
		settled.Questions[0].Title != "Deploy" || settled.Questions[0].Prompt != "Which target?" ||
		len(settled.Questions[0].Answers) != 2 || settled.Questions[0].Answers[0] != "Prod" || settled.Questions[0].Answers[1] != "Staging" ||
		settled.Questions[1].Title != "Notes" || settled.Questions[1].Prompt != "Anything else?" ||
		len(settled.Questions[1].Answers) != 1 || settled.Questions[1].Answers[0] != "none" {
		t.Fatalf("settled questions = %+v, want ordered questions and answers", settled.Questions)
	}

	rawOlder := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_chat&cursor="+url.QueryEscape("older_page"), "")
	if !strings.Contains(rawOlder.Body.String(), `"nextCursor":null`) {
		t.Fatalf("older body = %s, want null nextCursor", rawOlder.Body.String())
	}
	older := decodeResp[agentChatMessagesData](t, rawOlder)
	if older.Error || len(older.Data.Messages) != 1 || older.Data.Messages[0].ID != "msg_0" || older.Data.NextCursor != nil {
		t.Fatalf("older page = %+v, want msg_0 and no nextCursor", older)
	}

	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("missing sessionId = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=%20%20", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank sessionId = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_unknown", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}

	oc.mu.Lock()
	requests := append([]webFakeOpenCodeMessageRequest(nil), oc.messageRequests...)
	oc.mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("message requests = %+v, want 2", requests)
	}
	for i, req := range requests {
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request %d auth = %+v, want opencode basic auth", i, req)
		}
	}
	if requests[0].Cursor != "" || requests[1].Cursor != "older_page" {
		t.Fatalf("request cursors = %q/%q, want empty then older_page", requests[0].Cursor, requests[1].Cursor)
	}
}

func TestAgentChatMessagesEndpointExposesNonNullInterruptedBoolean(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_interrupt")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_web_interrupt", Outcome: "interrupted", Directory: "/dir-interrupt"},
			{ID: "ses_web_child", ParentID: "ses_web_interrupt", HasParent: true, Directory: "/dir-interrupt"},
		}
		f.messagePages["ses_web_interrupt"] = map[string]string{
			"":           `{"data":[{"id":"msg_1","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"Partial answer"}]}],"cursor":{"previous":"","next":"older_page"}}`,
			"older_page": `{"data":[{"id":"msg_0","time":{"created":500},"type":"user","text":"Prompt"}],"cursor":{"previous":"","next":""}}`,
		}
	})

	firstRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_interrupt", "")
	if !stringsContainsAll(firstRaw.Body.String(), `"interrupted":true`) {
		t.Fatalf("first response body = %s, want interrupted true", firstRaw.Body.String())
	}
	if strings.Contains(firstRaw.Body.String(), `"interrupted":null`) {
		t.Fatalf("first response body = %s, interrupted must be non-null", firstRaw.Body.String())
	}
	olderRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_interrupt&cursor=older_page", "")
	if !stringsContainsAll(olderRaw.Body.String(), `"interrupted":true`) {
		t.Fatalf("older response body = %s, want interrupted true on cursor page", olderRaw.Body.String())
	}

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_web_interrupt", Outcome: "succeeded", Directory: "/dir-interrupt"},
			{ID: "ses_web_child", ParentID: "ses_web_interrupt", HasParent: true, Outcome: "interrupted", Directory: "/dir-interrupt"},
		}
	})
	refreshedRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_interrupt", "")
	if !stringsContainsAll(refreshedRaw.Body.String(), `"interrupted":false`) {
		t.Fatalf("refreshed response body = %s, want interrupted false for non-interrupted root and interrupted descendant", refreshedRaw.Body.String())
	}
}

func TestAgentChatMessagesEndpointMapsQueuedUserMessagesAndExcludesDelivered(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_queued")
	pngB64 := base64.StdEncoding.EncodeToString(testPNG())
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_queued", Directory: "/dir-queued"}}
		f.messagePages["ses_web_queued"] = map[string]string{
			"": `{
				"data": [
					{"id":"inq_delivered","time":{"created":3000},"type":"user","text":"Already delivered"},
					{"id":"msg_answer","time":{"created":2500},"type":"assistant","content":[{"type":"text","text":"Working"}]}
				],
				"cursor": {"previous":"","next":"older_page"}
			}`,
			"older_page": `{
				"data": [
					{"id":"msg_old","time":{"created":100},"type":"user","text":"Old page"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
		f.inboxBodies["ses_web_queued"] = `{
			"data": [
				{"id":"inq_second","sessionID":"ses_web_queued","type":"user","delivery":"queue","time":{"created":2000},"payload":{"text":"Second queued","files":[]}},
				{"id":"inq_synthetic","sessionID":"ses_web_queued","type":"synthetic","delivery":"queue","time":{"created":500},"payload":{"text":"Synthetic item"}},
				{"id":"inq_files","sessionID":"ses_web_queued","type":"user","delivery":"steer","time":{"created":1000},"payload":{"text":"","files":[{"uri":"data:image/png;base64,` + pngB64 + `","name":"shot.png"}]}},
				{"id":"inq_compaction","sessionID":"ses_web_queued","type":"compaction","delivery":"queue","time":{"created":600},"payload":{"text":"Compaction item"}},
				{"id":"inq_delivered","sessionID":"ses_web_queued","type":"user","delivery":"queue","time":{"created":3000},"payload":{"text":"Already delivered"}},
				{"id":"inq_first","sessionID":"ses_web_queued","type":"user","delivery":"steer","time":{"created":1500},"payload":{"text":"First queued"}},
				{"id":"inq_first","sessionID":"ses_web_queued","type":"user","delivery":"steer","time":{"created":1500},"payload":{"text":"First queued duplicate"}},
				{"id":"inq_move","sessionID":"ses_web_queued","type":"move","delivery":"queue","time":{"created":700},"payload":{"text":"Move item"}}
			]
		}`
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_queued", "")
	resp := decodeResp[agentChatMessagesData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/messages: %+v", resp)
	}
	if len(resp.Data.Messages) != 2 || len(resp.Data.QueuedMessages) != 3 {
		t.Fatalf("messages/queuedMessages = %+v/%+v, want 2 messages and 3 queued", resp.Data.Messages, resp.Data.QueuedMessages)
	}
	wantQueued := []struct {
		id        string
		role      string
		text      string
		createdAt int64
	}{
		{id: "inq_files", role: "user", text: "Images sent", createdAt: 1000},
		{id: "inq_first", role: "user", text: "First queued", createdAt: 1500},
		{id: "inq_second", role: "user", text: "Second queued", createdAt: 2000},
	}
	for i, want := range wantQueued {
		got := resp.Data.QueuedMessages[i]
		if got.ID != want.id || got.Role != want.role || got.Text != want.text || got.CreatedAt != want.createdAt {
			t.Fatalf("queuedMessages[%d] = %+v, want %+v", i, got, want)
		}
	}
	queuedImageMessages := resp.Data.QueuedMessages[0]
	if queuedImageMessages.Images == nil || len(queuedImageMessages.Images) != 1 {
		t.Fatalf("queuedMessages[0] images = %#v, want one image", queuedImageMessages.Images)
	}
	queuedImage := queuedImageMessages.Images[0]
	if queuedImage.ID != "inq_files:0" || queuedImage.Filename != "shot.png" || queuedImage.ContentType != ticket.ImageTypePNG || queuedImage.Size != int64(len(testPNG())) {
		t.Fatalf("queuedMessages[0] image = %+v, want inq_files:0 shot.png image/png %d", queuedImage, len(testPNG()))
	}
	assertWebAgentChatImageURL(t, queuedImage.Url, "ses_web_queued", "inq_files", 0, "", true)
	for i := 1; i < len(resp.Data.QueuedMessages); i++ {
		if len(resp.Data.QueuedMessages[i].Images) != 0 {
			t.Fatalf("queuedMessages[%d] images = %+v, want empty array", i, resp.Data.QueuedMessages[i].Images)
		}
	}
	body := raw.Body.String()
	if !strings.Contains(body, `"queuedMessages":[`) {
		t.Fatalf("response body = %s, want queuedMessages array", body)
	}
	for _, excluded := range []string{"data:image", pngB64, "Synthetic item", "Compaction item", "Move item", "First queued duplicate"} {
		if strings.Contains(body, excluded) {
			t.Fatalf("response body = %s, must omit %q", body, excluded)
		}
	}

	oc.mu.Lock()
	inboxRequests := append([]webFakeOpenCodeReadRequest(nil), oc.inboxRequests...)
	oc.mu.Unlock()
	if len(inboxRequests) == 0 {
		t.Fatal("inbox requests = none, want GET /api/session/ses_web_queued/inbox")
	}
	for i, req := range inboxRequests {
		if req.Method != http.MethodGet || req.Path != "/api/session/ses_web_queued/inbox" ||
			!req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("inbox request %d = %+v, want authenticated GET inbox", i, req)
		}
	}

	olderRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_queued&cursor=older_page", "")
	older := decodeResp[agentChatMessagesData](t, olderRaw)
	if older.Error || len(older.Data.Messages) != 1 || older.Data.Messages[0].ID != "msg_old" {
		t.Fatalf("older page = %+v, want msg_old only", older)
	}
	if older.Data.QueuedMessages == nil || len(older.Data.QueuedMessages) != 0 {
		t.Fatalf("older queuedMessages = %#v, want empty array", older.Data.QueuedMessages)
	}
	if !strings.Contains(olderRaw.Body.String(), `"queuedMessages":[]`) {
		t.Fatalf("older body = %s, want queuedMessages empty array", olderRaw.Body.String())
	}
}

func TestAgentChatMessagesEndpointDegradesInboxFailureAndKeepsHistoryAndForms(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_inbox_fail")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_inbox_fail", Directory: "/dir-inbox-fail"}}
		f.messagePages["ses_web_inbox_fail"] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_kept","time":{"created":1000},"type":"user","text":"Kept history"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
		f.formsByDir["/dir-inbox-fail"] = []map[string]any{
			{"id": "frm_kept", "sessionID": "ses_web_inbox_fail", "title": "Keep me", "fields": []any{}},
		}
	})

	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "unauthorized", status: http.StatusUnauthorized},
		{name: "not found", status: http.StatusNotFound},
		{name: "server error", status: http.StatusInternalServerError},
		{name: "malformed json", status: http.StatusOK, body: `{"data":[`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.inboxStatus = c.status
				if c.body == "" {
					delete(f.inboxBodies, "ses_web_inbox_fail")
				} else {
					f.inboxBodies["ses_web_inbox_fail"] = c.body
				}
			})
			raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_inbox_fail", "")
			resp := decodeResp[agentChatMessagesData](t, raw)
			if resp.Error {
				t.Fatalf("GET messages with inbox failure: %+v", resp)
			}
			if len(resp.Data.Messages) != 1 || resp.Data.Messages[0].ID != "msg_kept" {
				t.Fatalf("messages = %+v, want kept history", resp.Data.Messages)
			}
			if len(resp.Data.PendingForms) != 1 || resp.Data.PendingForms[0].ID != "frm_kept" {
				t.Fatalf("pendingForms = %+v, want frm_kept", resp.Data.PendingForms)
			}
			if resp.Data.QueuedMessages == nil || len(resp.Data.QueuedMessages) != 0 {
				t.Fatalf("queuedMessages = %#v, want empty array", resp.Data.QueuedMessages)
			}
			if !strings.Contains(raw.Body.String(), `"queuedMessages":[]`) {
				t.Fatalf("response body = %s, want queuedMessages empty array", raw.Body.String())
			}
		})
	}
}

func TestAgentChatMessagesEndpointMapsUpstreamFailures(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_fail")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_fail", Directory: "/dir-agent-chat"}}
		f.messagePages["ses_web_fail"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
	})

	cases := []struct {
		name  string
		setup func(*webFakeOpenCode)
		code  string
	}{
		{name: "auth rejected", setup: func(f *webFakeOpenCode) { f.messageStatus = http.StatusUnauthorized }, code: spawn.ErrCodeAgentServiceUnavailable},
		{name: "session missing", setup: func(f *webFakeOpenCode) { f.messageStatus = http.StatusNotFound }, code: spawn.ErrCodeAgentSessionNotFound},
		{name: "unexpected upstream", setup: func(f *webFakeOpenCode) { f.messageStatus = http.StatusInternalServerError }, code: spawn.ErrCodeAgentChatFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(c.setup)
			resp := decodeResp[any](t, serve(t, engine, http.MethodGet, fmt.Sprintf("/ticket/agent-chats/messages?sessionId=%s", "ses_web_fail"), ""))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
		})
	}

	oc.set(func(f *webFakeOpenCode) { f.messageStatus = 0 })
	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_fail", ""))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service file = %+v, want %s", resp, spawn.ErrCodeAgentServiceUnavailable)
	}
}

func TestAgentChatMessagesEndpointExposesImagePreviewMetadataAndImagesSentPlaceholder(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_img_history")
	pngB64 := base64.StdEncoding.EncodeToString(testPNG())
	jpegB64 := base64.StdEncoding.EncodeToString(testJPEG())
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_img_history", Directory: "/dir-agent-chat"}}
		f.messagePages["ses_web_img_history"] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_text_files","time":{"created":2000},"type":"user","text":"Look at this","files":[{"uri":"data:image/jpeg;base64,` + jpegB64 + `","name":"look.jpg"}]},
					{"id":"msg_img_only","time":{"created":1000},"type":"user","text":"","files":[{"uri":"data:image/png;base64,` + pngB64 + `","name":"shot.png"}]}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_img_history", "")
	resp := decodeResp[agentChatMessagesData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/messages: %+v", resp)
	}
	if resp.Data.MaxImages != ticket.MaxTicketImages {
		t.Fatalf("maxImages = %d, want %d", resp.Data.MaxImages, ticket.MaxTicketImages)
	}
	if len(resp.Data.Messages) != 2 {
		t.Fatalf("messages = %+v, want image placeholder then text+file message", resp.Data.Messages)
	}
	if resp.Data.Messages[0].ID != "msg_img_only" || resp.Data.Messages[0].Role != "user" || resp.Data.Messages[0].Text != "Images sent" {
		t.Fatalf("messages[0] = %+v, want msg_img_only user with Images sent", resp.Data.Messages[0])
	}
	if resp.Data.Messages[1].ID != "msg_text_files" || resp.Data.Messages[1].Role != "user" || resp.Data.Messages[1].Text != "Look at this" {
		t.Fatalf("messages[1] = %+v, want msg_text_files user with text only", resp.Data.Messages[1])
	}
	firstImages := resp.Data.Messages[0].Images
	if len(firstImages) != 1 {
		t.Fatalf("messages[0] images = %+v, want one preview image", firstImages)
	}
	if firstImages[0].ID != "msg_img_only:0" || firstImages[0].Filename != "shot.png" || firstImages[0].ContentType != ticket.ImageTypePNG || firstImages[0].Size != int64(len(testPNG())) {
		t.Fatalf("messages[0] image = %+v, want msg_img_only:0 shot.png image/png %d", firstImages[0], len(testPNG()))
	}
	assertWebAgentChatImageURL(t, firstImages[0].Url, "ses_web_img_history", "msg_img_only", 0, "", false)
	secondImages := resp.Data.Messages[1].Images
	if len(secondImages) != 1 {
		t.Fatalf("messages[1] images = %+v, want one preview image", secondImages)
	}
	if secondImages[0].ID != "msg_text_files:0" || secondImages[0].Filename != "look.jpg" || secondImages[0].ContentType != ticket.ImageTypeJPEG || secondImages[0].Size != int64(len(testJPEG())) {
		t.Fatalf("messages[1] image = %+v, want msg_text_files:0 look.jpg image/jpeg %d", secondImages[0], len(testJPEG()))
	}
	assertWebAgentChatImageURL(t, secondImages[0].Url, "ses_web_img_history", "msg_text_files", 0, "", false)
	body := raw.Body.String()
	if !strings.Contains(body, `"maxImages":20`) {
		t.Fatalf("response body = %s, want maxImages 20", body)
	}
	for _, excluded := range []string{`"files"`, "data:image", pngB64, jpegB64} {
		if strings.Contains(body, excluded) {
			t.Fatalf("response body = %s, must omit %q", body, excluded)
		}
	}
}

func assertWebAgentChatImageURL(t *testing.T, raw, sessionId, messageId string, index int, cursor string, queued bool) {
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
	if q.Get("sessionId") != sessionId || q.Get("messageId") != messageId || q.Get("index") != fmt.Sprintf("%d", index) {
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

func TestAgentChatMessagesEndpointSuppressesStepInterruptedError(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_aborted")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_aborted", Directory: "/dir-aborted"}}
		f.messagePages["ses_web_aborted"] = map[string]string{
			"": `{"data":[
				{"id":"msg_aborted_only","time":{"created":2000},"type":"assistant","content":[],"error":{"type":"aborted","message":"Step interrupted"}},
				{"id":"msg_aborted_text","time":{"created":1500},"type":"assistant","content":[{"type":"text","text":"Partial answer"}],"error":{"type":"aborted","message":"Step interrupted"}},
				{"id":"msg_other","time":{"created":1000},"type":"assistant","content":[],"error":{"type":"provider.server","message":"Keep this failure"}}
			],"cursor":{"previous":"","next":""}}`,
		}
	})
	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_aborted", "")
	resp := decodeResp[agentChatMessagesData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/messages: %+v", resp)
	}
	if len(resp.Data.Messages) != 2 {
		t.Fatalf("messages = %+v, want aborted-only message hidden, aborted text and other error kept", resp.Data.Messages)
	}
	if resp.Data.Messages[0].ID != "msg_other" || resp.Data.Messages[0].Error != "Keep this failure" {
		t.Fatalf("messages[0] = %+v, want msg_other with its error", resp.Data.Messages[0])
	}
	if resp.Data.Messages[1].ID != "msg_aborted_text" || resp.Data.Messages[1].Text != "Partial answer" || resp.Data.Messages[1].Error != "" {
		t.Fatalf("messages[1] = %+v, want msg_aborted_text without error", resp.Data.Messages[1])
	}
	if strings.Contains(raw.Body.String(), "Step interrupted") {
		t.Fatalf("messages body = %s, must not contain Step interrupted error", raw.Body.String())
	}
}
