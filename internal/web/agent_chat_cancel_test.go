// Seam: web HTTP handler — POST /ticket/agent-chats/messages/cancel through the miso gin router
// with a temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/gin-gonic/gin"
)

type agentChatCancelData struct {
	SessionId string `json:"sessionId"`
	MessageId string `json:"messageId"`
	Cancelled bool   `json:"cancelled"`
	Text      string `json:"text"`
}

func postAgentChatCancel(t *testing.T, engine *gin.Engine, sessionId, messageId string) agentChatCancelData {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"sessionId": sessionId, "messageId": messageId})
	if err != nil {
		t.Fatalf("marshal cancel request: %v", err)
	}
	resp := decodeResp[agentChatCancelData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages/cancel", string(payload)))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/messages/cancel: %+v", resp)
	}
	return resp.Data
}

func TestAgentChatCancelEndpointCancelsQueuedMessageAndValidatesRequest(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_cancel")
	oc.set(func(f *webFakeOpenCode) {
		f.messagePages["ses_cancel"] = map[string]string{
			"": `{"data":[{"id":"msg_other","time":{"created":1000},"type":"user","text":"Other"}],"cursor":{"previous":"","next":""}}`,
		}
		f.inboxBodies["ses_cancel"] = `{
			"data": [
				{"id":"msg_queued","type":"user","delivery":"queue","time":{"created":2000},"payload":{"text":"  restore me [image1]  ","files":[]}},
				{"id":"msg_synthetic","type":"synthetic","delivery":"queue","time":{"created":1500},"payload":{"text":"Synthetic"}}
			]
		}`
	})

	body, err := json.Marshal(map[string]string{"sessionId": " ses_cancel ", "messageId": " msg_queued "})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages/cancel", string(body))
	resp := decodeResp[agentChatCancelData](t, raw)
	if resp.Error {
		t.Fatalf("cancel queued message: %+v", resp)
	}
	if resp.Data.SessionId != "ses_cancel" || resp.Data.MessageId != "msg_queued" || !resp.Data.Cancelled || resp.Data.Text != "  restore me [image1]  " {
		t.Fatalf("cancel result = %+v, want cancelled true with raw payload text", resp.Data)
	}

	oc.mu.Lock()
	deletes := append([]webFakeOpenCodeInboxDeleteRequest(nil), oc.inboxDeleteRequests...)
	inboxGets := append([]webFakeOpenCodeReadRequest(nil), oc.inboxRequests...)
	messageGets := append([]webFakeOpenCodeMessageRequest(nil), oc.messageRequests...)
	oc.mu.Unlock()
	if len(deletes) != 1 {
		t.Fatalf("inbox delete requests = %+v, want 1", deletes)
	}
	if deletes[0].SessionId != "ses_cancel" || deletes[0].MessageId != "msg_queued" ||
		deletes[0].Path != "/api/session/ses_cancel/inbox/msg_queued" ||
		!deletes[0].AuthOK || deletes[0].Username != "opencode" || deletes[0].Password != oc.password {
		t.Fatalf("delete request = %+v, want authenticated DELETE inbox item", deletes[0])
	}
	if len(inboxGets) != 1 || inboxGets[0].Method != http.MethodGet || inboxGets[0].Path != "/api/session/ses_cancel/inbox" || !inboxGets[0].AuthOK {
		t.Fatalf("inbox read requests = %+v, want one authenticated GET inbox", inboxGets)
	}
	if len(messageGets) != 1 || messageGets[0].SessionId != "ses_cancel" || messageGets[0].Cursor != "" || !messageGets[0].AuthOK {
		t.Fatalf("message requests = %+v, want one latest-page GET message", messageGets)
	}

	validation := []struct {
		name      string
		sessionId string
		messageId string
		code      string
	}{
		{name: "blank session", sessionId: "  ", messageId: "msg_queued", code: ticket.ErrCodeValidationFailed},
		{name: "blank message", sessionId: "ses_cancel", messageId: "  ", code: ticket.ErrCodeValidationFailed},
		{name: "non msg prefix", sessionId: "ses_cancel", messageId: "queued_1", code: ticket.ErrCodeValidationFailed},
		{name: "unknown chat", sessionId: "ses_unknown", messageId: "msg_queued", code: ticket.ErrCodeAgentChatNotFound},
	}
	for _, c := range validation {
		t.Run(c.name, func(t *testing.T) {
			b, err := json.Marshal(map[string]string{"sessionId": c.sessionId, "messageId": c.messageId})
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			got := decodeResp[agentChatCancelData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages/cancel", string(b)))
			if !got.Error || got.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", got, c.code)
			}
		})
	}

	oc.mu.Lock()
	afterValidationDeletes := len(oc.inboxDeleteRequests)
	oc.mu.Unlock()
	if afterValidationDeletes != 1 {
		t.Fatalf("inbox delete requests after validation failures = %d, want 1", afterValidationDeletes)
	}
}

func TestAgentChatCancelEndpointSkipsAbsentAndHandlesDeliveryRace(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_absent")
	seedWebAgentChat(t, "ses_race")
	oc.set(func(f *webFakeOpenCode) {
		f.inboxBodies["ses_absent"] = `{"data":[{"id":"msg_other","type":"user","payload":{"text":"Other"}},{"id":"msg_synthetic","type":"synthetic","payload":{"text":"Synthetic"}}]}`
		f.messagePages["ses_absent"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
		f.inboxBodies["ses_race"] = `{"data":[{"id":"msg_race","type":"user","payload":{"text":"Race text"}}]}`
		f.messagePages["ses_race"] = map[string]string{
			"": `{"data":[{"id":"msg_race","time":{"created":3000},"type":"user","text":"Race text"}],"cursor":{"previous":"","next":""}}`,
		}
	})

	absent := postAgentChatCancel(t, engine, "ses_absent", "msg_gone")
	if absent.Cancelled || absent.Text != "" {
		t.Fatalf("absent result = %+v, want cancelled false with empty text", absent)
	}
	synthetic := postAgentChatCancel(t, engine, "ses_absent", "msg_synthetic")
	if synthetic.Cancelled || synthetic.Text != "" {
		t.Fatalf("synthetic result = %+v, want cancelled false with empty text", synthetic)
	}
	race := postAgentChatCancel(t, engine, "ses_race", "msg_race")
	if race.Cancelled || race.Text != "" {
		t.Fatalf("race result = %+v, want cancelled false with empty text", race)
	}

	oc.mu.Lock()
	deletes := append([]webFakeOpenCodeInboxDeleteRequest(nil), oc.inboxDeleteRequests...)
	oc.mu.Unlock()
	if len(deletes) != 1 || deletes[0].SessionId != "ses_race" || deletes[0].MessageId != "msg_race" {
		t.Fatalf("delete requests = %+v, want delete only for the racing item", deletes)
	}
}

func TestAgentChatCancelEndpointImageOnlyQueuedMessageReturnsEmptyText(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_image")
	oc.set(func(f *webFakeOpenCode) {
		f.inboxBodies["ses_image"] = `{"data":[{"id":"msg_img","type":"user","payload":{"text":"","files":[{"uri":"data:image/png;base64,AAAA","name":"shot.png"}]}}]}`
		f.messagePages["ses_image"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
	})
	result := postAgentChatCancel(t, engine, "ses_image", "msg_img")
	if !result.Cancelled || result.Text != "" {
		t.Fatalf("image-only result = %+v, want cancelled true with empty text", result)
	}
	oc.mu.Lock()
	deletes := append([]webFakeOpenCodeInboxDeleteRequest(nil), oc.inboxDeleteRequests...)
	oc.mu.Unlock()
	if len(deletes) != 1 || deletes[0].MessageId != "msg_img" {
		t.Fatalf("delete requests = %+v, want msg_img delete", deletes)
	}
}

func TestAgentChatCancelEndpointMapsOpencodeTransportFailure(t *testing.T) {
	prepare(t)
	engine := newRouter()
	seedWebAgentChat(t, "ses_unreachable")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	url := "http://" + listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".local", "state", "opencode", "service.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir service dir: %v", err)
	}
	payload, err := json.Marshal(map[string]any{"url": url, "password": "unreachable-secret", "pid": 4321})
	if err != nil {
		t.Fatalf("marshal service file: %v", err)
	}
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatalf("write service file: %v", err)
	}
	b, err := json.Marshal(map[string]string{"sessionId": "ses_unreachable", "messageId": "msg_any"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp := decodeResp[agentChatCancelData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages/cancel", string(b)))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("response = %+v, want %s", resp, spawn.ErrCodeAgentServiceUnavailable)
	}
}

func TestAgentChatCancelEndpointMapsOpencodeFailures(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_fail")
	oc.set(func(f *webFakeOpenCode) {
		f.inboxBodies["ses_fail"] = `{"data":[{"id":"msg_fail","type":"user","payload":{"text":"Cancel me"}}]}`
		f.messagePages["ses_fail"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
	})

	cases := []struct {
		name     string
		setup    func(f *webFakeOpenCode)
		wantCode string
	}{
		{name: "inbox unauthorized", setup: func(f *webFakeOpenCode) { f.inboxStatus = http.StatusUnauthorized }, wantCode: spawn.ErrCodeAgentServiceUnavailable},
		{name: "inbox session missing", setup: func(f *webFakeOpenCode) { f.inboxStatus = http.StatusNotFound }, wantCode: spawn.ErrCodeAgentSessionNotFound},
		{name: "inbox malformed", setup: func(f *webFakeOpenCode) { f.inboxBodies["ses_fail"] = `{"data":[` }, wantCode: spawn.ErrCodeAgentServiceUnavailable},
		{name: "delete invalid", setup: func(f *webFakeOpenCode) { f.inboxDeleteStatus = http.StatusBadRequest }, wantCode: spawn.ErrCodeAgentChatFailed},
		{name: "delete unauthorized", setup: func(f *webFakeOpenCode) { f.inboxDeleteStatus = http.StatusUnauthorized }, wantCode: spawn.ErrCodeAgentServiceUnavailable},
		{name: "delete session missing", setup: func(f *webFakeOpenCode) { f.inboxDeleteStatus = http.StatusNotFound }, wantCode: spawn.ErrCodeAgentSessionNotFound},
		{name: "delete server error", setup: func(f *webFakeOpenCode) { f.inboxDeleteStatus = http.StatusInternalServerError }, wantCode: spawn.ErrCodeAgentChatFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.inboxStatus = 0
				f.inboxDeleteStatus = 0
				f.inboxBodies["ses_fail"] = `{"data":[{"id":"msg_fail","type":"user","payload":{"text":"Cancel me"}}]}`
				c.setup(f)
			})
			b, err := json.Marshal(map[string]string{"sessionId": "ses_fail", "messageId": "msg_fail"})
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			got := decodeResp[agentChatCancelData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages/cancel", string(b)))
			if !got.Error || got.ErrorCode != c.wantCode {
				t.Fatalf("response = %+v, want %s", got, c.wantCode)
			}
		})
	}

	oc.set(func(f *webFakeOpenCode) {
		f.inboxStatus = 0
		f.inboxDeleteStatus = 0
		f.messageStatus = http.StatusInternalServerError
		f.inboxBodies["ses_fail"] = `{"data":[{"id":"msg_fail","type":"user","payload":{"text":"Keep text"}}]}`
	})
	b, err := json.Marshal(map[string]string{"sessionId": "ses_fail", "messageId": "msg_fail"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	degraded := decodeResp[agentChatCancelData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages/cancel", string(b)))
	if degraded.Error {
		t.Fatalf("history check failure response = %+v, want degraded success", degraded)
	}
	if !degraded.Data.Cancelled || degraded.Data.Text != "Keep text" {
		t.Fatalf("history check failure data = %+v, want cancelled true with captured text", degraded.Data)
	}
	oc.set(func(f *webFakeOpenCode) { f.messageStatus = 0 })

	oc.mu.Lock()
	defer oc.mu.Unlock()
	for _, req := range oc.inboxDeleteRequests {
		if strings.Contains(req.Path, "/inbox/") && !req.AuthOK {
			t.Fatalf("delete request missing auth: %+v", req)
		}
	}
}
