// Seam: web HTTP handlers — POST /ticket/agent-chats/messages through the miso gin router with a
// temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

type agentChatSendData struct {
	SessionId   string `json:"sessionId"`
	MessageId   string `json:"messageId"`
	MessageText string `json:"messageText"`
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

func TestAgentChatSendEndpointForwardsClientMessageIdForPromptSends(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_send_id")

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"ses_web_send_id","text":"hi","messageId":"  msg_client_1  "}`)
	resp := decodeResp[agentChatSendData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/messages with messageId: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_send_id" || resp.Data.MessageId != "msg_web_admitted" {
		t.Fatalf("send result = %+v, want sessionId ses_web_send_id messageId msg_web_admitted", resp.Data)
	}
	oc.mu.Lock()
	requests := append([]webFakeOpenCodePromptRequest(nil), oc.promptRequests...)
	oc.mu.Unlock()
	if len(requests) != 1 {
		t.Fatalf("prompt requests = %+v, want one", requests)
	}
	var payload map[string]any
	if err := json.Unmarshal(requests[0].Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(requests[0].Body), err)
	}
	if payload["id"] != "msg_client_1" || len(payload) != 4 {
		t.Fatalf("prompt payload = %#v, want id msg_client_1 with text, delivery and resume", payload)
	}

	bad := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"ses_web_send_id","text":"hi","messageId":"client_1"}`))
	if !bad.Error || bad.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("invalid messageId response = %+v, want %s", bad, spawn.ErrCodeValidationFailed)
	}
	oc.mu.Lock()
	prompts := len(oc.promptRequests)
	oc.mu.Unlock()
	if prompts != 1 {
		t.Fatalf("prompt requests after invalid messageId = %d, want 1", prompts)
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

func TestAgentChatSendEndpointSendsImagesInOrderAndDeletesStagedImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_img")
	first := uploadTestImage(t, engine, "first.png", testPNG())
	second := uploadTestImage(t, engine, "second.jpg", testJPEG())

	body, err := json.Marshal(map[string]any{
		"sessionId": "ses_web_img",
		"text":      "   ",
		"imageIds":  []string{second.Id, first.Id},
	})
	if err != nil {
		t.Fatalf("marshal send body: %v", err)
	}
	resp := decodeResp[agentChatSendData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", string(body)))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/messages with images: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_img" || resp.Data.MessageId != "msg_web_admitted" {
		t.Fatalf("send result = %+v, want sessionId ses_web_img messageId msg_web_admitted", resp.Data)
	}

	oc.mu.Lock()
	requests := append([]webFakeOpenCodePromptRequest(nil), oc.promptRequests...)
	oc.mu.Unlock()
	if len(requests) != 1 {
		t.Fatalf("prompt requests = %+v, want one", requests)
	}
	req := requests[0]
	if req.SessionId != "ses_web_img" {
		t.Fatalf("prompt session = %q, want ses_web_img", req.SessionId)
	}
	var payload map[string]any
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(req.Body), err)
	}
	if payload["text"] != "" || payload["delivery"] != "steer" || payload["resume"] != true {
		t.Fatalf("prompt payload = %#v, want empty text with delivery steer resume true", payload)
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
		{"data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(testJPEG()), "second.jpg"},
		{"data:image/png;base64," + base64.StdEncoding.EncodeToString(testPNG()), "first.png"},
	}
	for i, want := range wantFiles {
		file, _ := files[i].(map[string]any)
		if file["uri"] != want.uri || file["name"] != want.name {
			t.Fatalf("prompt files[%d] = %#v, want uri %q name %q", i, file, want.uri, want.name)
		}
	}

	for _, id := range []string{first.Id, second.Id} {
		dl := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/image?id="+url.QueryEscape(id), ""))
		if !dl.Error || dl.ErrorCode != ticket.ErrCodeTicketImageNotFound {
			t.Fatalf("staged image %s after successful send = %+v, want %s", id, dl, ticket.ErrCodeTicketImageNotFound)
		}
	}
}

func TestAgentChatSendEndpointImageFailureCodesAndNoOpencodeCall(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_img_fail")
	fresh := uploadTestImage(t, engine, "fresh.png", testPNG())
	desc := uploadTestImage(t, engine, "desc.png", testPNG())
	comment := uploadTestImage(t, engine, "comment.png", testPNG())

	owner := createTicketWithImages(t, engine, "draft", []string{desc.Id})
	if owner.Error {
		t.Fatalf("create owner ticket: %+v", owner)
	}
	commentResp := postCommentWithImages(t, engine, map[string]any{
		"id":       owner.Data.Id,
		"content":  "note",
		"imageIds": []string{comment.Id},
	})
	if commentResp.Error {
		t.Fatalf("create comment with image: %+v", commentResp)
	}

	cases := []struct {
		name string
		text string
		ids  []string
		code string
	}{
		{"blank id", "hi", []string{" "}, spawn.ErrCodeValidationFailed},
		{"duplicate", "hi", []string{fresh.Id, fresh.Id}, spawn.ErrCodeValidationFailed},
		{"over limit", "hi", overLimitImageIds(), spawn.ErrCodeValidationFailed},
		{"unknown", "hi", []string{"20123456789ABCDEFGHJKMNPQR0"}, ticket.ErrCodeTicketImageNotFound},
		{"description image", "hi", []string{desc.Id}, spawn.ErrCodeValidationFailed},
		{"comment image", "hi", []string{comment.Id}, spawn.ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{
				"sessionId": "ses_web_img_fail",
				"text":      c.text,
				"imageIds":  c.ids,
			})
			if err != nil {
				t.Fatalf("marshal send body: %v", err)
			}
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", string(body)))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", resp, c.code)
			}
		})
	}

	oc.mu.Lock()
	prompts := len(oc.promptRequests)
	oc.mu.Unlock()
	if prompts != 0 {
		t.Fatalf("prompt requests after rejected image sends = %d, want 0", prompts)
	}
	if rec := serve(t, engine, http.MethodGet, "/ticket/image?id="+url.QueryEscape(fresh.Id), ""); rec.Code != http.StatusOK {
		t.Fatalf("fresh image status after rejected sends = %d, want 200", rec.Code)
	}
	if rec := serve(t, engine, http.MethodGet, "/ticket/image?id="+url.QueryEscape(desc.Id), ""); rec.Code != http.StatusOK {
		t.Fatalf("description image status after rejected sends = %d, want 200", rec.Code)
	}
	if rec := serve(t, engine, http.MethodGet, "/ticket/image?id="+url.QueryEscape(comment.Id), ""); rec.Code != http.StatusOK {
		t.Fatalf("comment image status after rejected sends = %d, want 200", rec.Code)
	}
}
