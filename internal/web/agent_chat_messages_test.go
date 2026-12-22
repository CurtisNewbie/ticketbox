// Seam: web HTTP handlers — GET /ticket/agent-chats/messages through the miso gin router with a
// temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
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

type agentChatMessagesData struct {
	SessionId string `json:"sessionId"`
	MaxImages int    `json:"maxImages"`
	Messages  []struct {
		ID        string `json:"id"`
		Role      string `json:"role"`
		Text      string `json:"text"`
		CreatedAt int64  `json:"createdAt"`
	} `json:"messages"`
	NextCursor   *string `json:"nextCursor"`
	PendingForms []struct {
		ID        string           `json:"id"`
		SessionId string           `json:"sessionId"`
		Title     string           `json:"title"`
		Metadata  map[string]any   `json:"metadata"`
		Fields    []map[string]any `json:"fields"`
	} `json:"pendingForms"`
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
	if resp.Data.NextCursor == nil || *resp.Data.NextCursor != "older_page" {
		t.Fatalf("nextCursor = %v, want older_page", resp.Data.NextCursor)
	}
	if resp.Data.PendingForms == nil || len(resp.Data.PendingForms) != 0 {
		t.Fatalf("pendingForms = %#v, want empty array", resp.Data.PendingForms)
	}
	body := raw.Body.String()
	for _, excluded := range []string{"hidden reasoning", "thinking only", "secret tool", "call_1", "providerID", `"cost"`, `"tokens"`} {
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

func TestAgentChatMessagesEndpointExposesMaxImagesAndImageSentPlaceholder(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_img_history")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_img_history", Directory: "/dir-agent-chat"}}
		f.messagePages["ses_web_img_history"] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_text_files","time":{"created":2000},"type":"user","text":"Look at this","files":[{"uri":"data:image/jpeg;base64,BBBB","name":"look.jpg"}]},
					{"id":"msg_img_only","time":{"created":1000},"type":"user","text":"","files":[{"uri":"data:image/png;base64,AAAA","name":"shot.png"}]}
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
		t.Fatalf("messages = %+v, want image placeholder then text+filed message", resp.Data.Messages)
	}
	if resp.Data.Messages[0].ID != "msg_img_only" || resp.Data.Messages[0].Role != "user" || resp.Data.Messages[0].Text != "Images sent" {
		t.Fatalf("messages[0] = %+v, want msg_img_only user with Images sent", resp.Data.Messages[0])
	}
	if resp.Data.Messages[1].ID != "msg_text_files" || resp.Data.Messages[1].Role != "user" || resp.Data.Messages[1].Text != "Look at this" {
		t.Fatalf("messages[1] = %+v, want msg_text_files user with text only", resp.Data.Messages[1])
	}
	body := raw.Body.String()
	if !strings.Contains(body, `"maxImages":20`) {
		t.Fatalf("response body = %s, want maxImages 20", body)
	}
	for _, excluded := range []string{`"files"`, "data:image", "AAAA", "BBBB", "shot.png", "look.jpg"} {
		if strings.Contains(body, excluded) {
			t.Fatalf("response body = %s, must omit %q", body, excluded)
		}
	}
}
