// Seam: web HTTP handlers — POST /ticket/agent-chats/messages through the miso gin router with a
// temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

type agentChatSendData struct {
	SessionId string `json:"sessionId"`
	MessageId string `json:"messageId"`
}

func TestAgentChatSendEndpointPostsSteerPromptAndReturnsAdmittedId(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_send")

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":" ses_web_send ","text":"  Hello\nworld  "}`)
	resp := decodeResp[agentChatSendData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/messages: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_send" || resp.Data.MessageId != "msg_web_admitted" {
		t.Fatalf("send result = %+v, want sessionId ses_web_send messageId msg_web_admitted", resp.Data)
	}

	oc.mu.Lock()
	requests := append([]webFakeOpenCodePromptRequest(nil), oc.promptRequests...)
	oc.mu.Unlock()
	if len(requests) != 1 {
		t.Fatalf("prompt requests = %+v, want one", requests)
	}
	req := requests[0]
	if req.SessionId != "ses_web_send" {
		t.Fatalf("prompt session = %q, want ses_web_send", req.SessionId)
	}
	if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
		t.Fatalf("prompt auth = %q/%q ok=%v, want opencode/%q", req.Username, req.Password, req.AuthOK, oc.password)
	}
	var payload map[string]any
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(req.Body), err)
	}
	if payload["text"] != "Hello\nworld" || payload["delivery"] != "steer" || payload["resume"] != true || len(payload) != 3 {
		t.Fatalf("prompt payload = %#v, want trimmed text with delivery steer and resume true only", payload)
	}
}

func TestAgentChatSendEndpointFailureCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_send_fail")

	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", `{"text":"hi"}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("missing sessionId = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", `{"sessionId":"  ","text":"hi"}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("blank sessionId = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", `{"sessionId":"ses_web_send_fail","text":"   "}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("blank text = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", `{"sessionId":"ses_missing","text":"hi"}`)); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("missing chat = %+v, want AGENT_CHAT_NOT_FOUND", resp)
	}

	cases := []struct {
		name  string
		setup func(*webFakeOpenCode)
		code  string
	}{
		{name: "session not found", setup: func(f *webFakeOpenCode) { f.promptStatus = http.StatusNotFound }, code: spawn.ErrCodeAgentSessionNotFound},
		{name: "upstream error", setup: func(f *webFakeOpenCode) { f.promptStatus = http.StatusInternalServerError }, code: spawn.ErrCodeAgentSendFailed},
		{name: "malformed response", setup: func(f *webFakeOpenCode) { f.promptBody = "{not json" }, code: spawn.ErrCodeAgentSendFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.promptStatus = 0
				f.promptBody = ""
				c.setup(f)
			})
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
				`{"sessionId":"ses_web_send_fail","text":"hi"}`))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
		})
	}

	oc.set(func(f *webFakeOpenCode) {
		f.promptStatus = 0
		f.promptBody = ""
	})
	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", `{"sessionId":"ses_web_send_fail","text":"hi"}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service file = %+v, want %s", resp, spawn.ErrCodeAgentServiceUnavailable)
	}
}
