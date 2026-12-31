// Seam: web HTTP handlers — Prototype Hint lines and follow-up prompts delivered to the fake
// opencode service through the miso gin router with a temporary SQLite database.
package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func markWebAgentChatHinted(t *testing.T, sessionId string) {
	t.Helper()
	if err := testDB.Model(&ticket.AgentChat{}).Where("session_id = ?", sessionId).Update("prototype_hint_sent", true).Error; err != nil {
		t.Fatalf("mark Agent Chat %s hinted: %v", sessionId, err)
	}
}

func TestAgentChatSendEndpointCarriesPrototypeHintAndKeepsResponseShape(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_hint")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_hint", Directory: "/dir-hint"}}
		f.messagePages["ses_web_hint"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
	})

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"ses_web_hint","text":"make a prototype"}`)
	resp := decodeResp[agentChatSendData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/messages: %+v", resp)
	}
	wantText := "make a prototype\n\n> Hint: use the ticketbox skill for prototyping."
	if resp.Data.SessionId != "ses_web_hint" || resp.Data.MessageId != "msg_web_admitted" || resp.Data.MessageText != wantText {
		t.Fatalf("send result = %+v, want sessionId ses_web_hint messageId msg_web_admitted messageText %q", resp.Data, wantText)
	}
	prompts := promptRequestsForSession(oc, "ses_web_hint")
	if len(prompts) != 1 {
		t.Fatalf("prompt requests = %+v, want one", prompts)
	}
	var payload map[string]any
	if err := json.Unmarshal(prompts[0].Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(prompts[0].Body), err)
	}
	if payload["text"] != wantText || len(payload) != 3 {
		t.Fatalf("prompt payload = %#v, want trimmed text with Hint line and no extra fields", payload)
	}
	row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, "ses_web_hint")
	if err != nil || !found || !row.PrototypeHintSent {
		t.Fatalf("Agent Chat row = %+v found=%v err=%v, want hinted", row, found, err)
	}
}

func TestAgentChatSendEndpointReturnsSuggestionMessageTextThenExactTextWhenHinted(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_suggestion")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_suggestion", Directory: "/dir-suggestion"}}
		f.messagePages["ses_web_suggestion"] = map[string]string{
			"": `{"data":[
				{"id":"msg_a2","type":"assistant","content":[{"type":"text","text":"Shall I build a prototype?"}]},
				{"id":"msg_u1","type":"user","text":"help me"}
			],"cursor":{"previous":"","next":""}}`,
		}
	})

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"ses_web_suggestion","text":"yes, do that"}`)
	resp := decodeResp[agentChatSendData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/messages suggestion: %+v", resp)
	}
	wantSuggestion := "yes, do that\n\n> Suggestion: use the ticketbox skill for prototyping."
	if resp.Data.MessageText != wantSuggestion {
		t.Fatalf("send messageText = %q, want %q", resp.Data.MessageText, wantSuggestion)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.messagePages["ses_web_suggestion"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
	})
	raw = serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"ses_web_suggestion","text":"another demo"}`)
	resp = decodeResp[agentChatSendData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/messages hinted: %+v", resp)
	}
	if resp.Data.MessageText != "another demo" {
		t.Fatalf("hinted send messageText = %q, want exact text without hint", resp.Data.MessageText)
	}
}

func TestAgentChatFormReplyEndpointSendsPrototypeSuggestionFollowUp(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_form_hint")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_form_hint", Directory: "/dir-form-hint"}}
		f.messagePages["ses_web_form_hint"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
		f.formsByDir["/dir-form-hint"] = []map[string]any{{
			"id": "frm_hint", "sessionID": "ses_web_form_hint", "title": "Pick a mockup",
			"fields": []any{map[string]any{"key": "choice", "title": "Choice", "options": []any{
				map[string]any{"value": "no", "label": "No thanks"},
			}}},
		}}
	})

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/forms/reply",
		`{"sessionId":"ses_web_form_hint","formId":"frm_hint","answer":{"choice":"no"}}`)
	resp := decodeResp[agentChatFormData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/forms/reply: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_form_hint" || resp.Data.FormId != "frm_hint" {
		t.Fatalf("reply echo = %+v, want session/form echo", resp.Data)
	}
	oc.mu.Lock()
	formRequests := append([]webFakeOpenCodeFormRequest(nil), oc.formRequests...)
	oc.mu.Unlock()
	if len(formRequests) != 1 || formRequests[0].Method != http.MethodPost || formRequests[0].FormId != "frm_hint" {
		t.Fatalf("form requests = %+v, want one reply", formRequests)
	}
	prompts := promptRequestsForSession(oc, "ses_web_form_hint")
	if len(prompts) != 1 {
		t.Fatalf("prompt requests = %+v, want one suggestion follow-up", prompts)
	}
	var payload map[string]any
	if err := json.Unmarshal(prompts[0].Body, &payload); err != nil {
		t.Fatalf("decode follow-up payload %q: %v", string(prompts[0].Body), err)
	}
	if payload["text"] != "> Suggestion: use the ticketbox skill for prototyping." || payload["delivery"] != "steer" || payload["resume"] != true {
		t.Fatalf("follow-up payload = %#v", payload)
	}
	if _, hasID := payload["id"]; hasID {
		t.Fatalf("follow-up payload = %#v, must not include id", payload)
	}
	row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, "ses_web_form_hint")
	if err != nil || !found || !row.PrototypeHintSent {
		t.Fatalf("Agent Chat row = %+v found=%v err=%v, want hinted", row, found, err)
	}
}

func TestAgentChatNewEndpointFirstMessageCarriesPrototypeHint(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "newest", Activity: 200, LastAttached: 20, Created: 5}}
	launcher.windowId = "@hint"
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_new_hint", Directory: "/dir-new-hint"}}
	})

	resp := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new",
		`{"home":"ticketbox","text":"  build a demo  "}`))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/new: %+v", resp)
	}
	if resp.Data.MessageErrorCode != "" || resp.Data.MessageError != "" || resp.Data.MessageId != "msg_web_admitted" {
		t.Fatalf("response = %+v, want delivered message without message error", resp.Data)
	}
	prompts := promptRequestsForSession(oc, resp.Data.SessionId)
	if len(prompts) != 1 {
		t.Fatalf("prompt requests = %+v, want one", prompts)
	}
	var payload struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(prompts[0].Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(prompts[0].Body), err)
	}
	want := wantBuiltinTicketboxPrompt + "\n\nbuild a demo\n\n> Hint: use the ticketbox skill for prototyping."
	if payload.Text != want {
		t.Fatalf("prompt text = %q, want %q", payload.Text, want)
	}
	if resp.Data.MessageText != want {
		t.Fatalf("response messageText = %q, want %q", resp.Data.MessageText, want)
	}
	if !strings.HasPrefix(resp.Data.SessionId, "ses_") {
		t.Fatalf("sessionId = %q, want ses_ prefix", resp.Data.SessionId)
	}
	row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, resp.Data.SessionId)
	if err != nil || !found || !row.PrototypeHintSent {
		t.Fatalf("Agent Chat row = %+v found=%v err=%v, want hinted", row, found, err)
	}
}
