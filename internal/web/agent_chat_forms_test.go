// Seam: web HTTP handlers — pending question forms in GET /ticket/agent-chats/messages and
// POST /ticket/agent-chats/forms/reply and /forms/dismiss through the miso gin router with a
// temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
)

type agentChatFormData struct {
	SessionId string `json:"sessionId"`
	FormId    string `json:"formId"`
}

func TestAgentChatFormsEndpointsSnapshotReplyAndDismiss(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_root")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_web_root", Directory: "/dir/forms"},
			{ID: "ses_web_child", ParentID: "ses_web_root", HasParent: true, Directory: "/dir/forms"},
			{ID: "ses_web_grand", ParentID: "ses_web_child", HasParent: true, Directory: "/dir/forms"},
			{ID: "ses_web_other", ParentID: "ses_web_root", HasParent: true, Directory: "/dir/other"},
		}
		f.messagePages["ses_web_root"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
		f.formsByDir["/dir/forms"] = []map[string]any{
			{
				"id":        "frm_web_root",
				"sessionID": "ses_web_root",
				"title":     "Root form",
				"metadata":  map[string]any{"source": "plan"},
				"fields": []any{
					map[string]any{"key": "env", "type": "string", "title": "Env", "required": true, "options": []any{map[string]any{"value": "dev", "label": "Dev"}}, "custom": true},
					map[string]any{"key": "count", "type": "integer", "minimum": 1, "maximum": 5},
				},
			},
			{
				"id":        "frm_web_child",
				"sessionID": "ses_web_child",
				"title":     "Child form",
				"fields": []any{
					map[string]any{"key": "ok", "type": "boolean", "title": "OK?"},
				},
			},
			{
				"id":        "frm_web_other",
				"sessionID": "ses_web_other",
				"title":     "Other location form",
				"fields":    []any{},
			},
		}
	})

	snapshot := decodeResp[agentChatMessagesData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_root", ""))
	if snapshot.Error {
		t.Fatalf("GET messages snapshot: %+v", snapshot)
	}
	if len(snapshot.Data.PendingForms) != 2 {
		t.Fatalf("pendingForms = %+v, want root and child forms only", snapshot.Data.PendingForms)
	}
	if snapshot.Data.PendingForms[0].ID != "frm_web_root" || snapshot.Data.PendingForms[0].SessionId != "ses_web_root" ||
		snapshot.Data.PendingForms[0].Title != "Root form" || snapshot.Data.PendingForms[0].Metadata["source"] != "plan" ||
		len(snapshot.Data.PendingForms[0].Fields) != 2 ||
		snapshot.Data.PendingForms[0].Fields[0]["custom"] != true {
		t.Fatalf("root pending form = %+v, want metadata and fields preserved", snapshot.Data.PendingForms[0])
	}
	if snapshot.Data.PendingForms[1].ID != "frm_web_child" || snapshot.Data.PendingForms[1].SessionId != "ses_web_child" {
		t.Fatalf("child pending form = %+v, want ses_web_child", snapshot.Data.PendingForms[1])
	}

	reply := decodeResp[agentChatFormData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/forms/reply",
		`{"sessionId":" ses_web_child ","formId":" frm_web_child ","answer":{"name":"Ada","count":2,"ok":true,"tags":["a","b"]}}`))
	if reply.Error {
		t.Fatalf("POST forms/reply: %+v", reply)
	}
	if reply.Data.SessionId != "ses_web_child" || reply.Data.FormId != "frm_web_child" {
		t.Fatalf("reply echo = %+v, want ses_web_child/frm_web_child", reply.Data)
	}
	dismiss := decodeResp[agentChatFormData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/forms/dismiss",
		`{"sessionId":"ses_web_child","formId":"frm_web_child"}`))
	if dismiss.Error {
		t.Fatalf("POST forms/dismiss: %+v", dismiss)
	}
	if dismiss.Data.SessionId != "ses_web_child" || dismiss.Data.FormId != "frm_web_child" {
		t.Fatalf("dismiss echo = %+v, want ses_web_child/frm_web_child", dismiss.Data)
	}

	oc.mu.Lock()
	requests := append([]webFakeOpenCodeFormRequest(nil), oc.formRequests...)
	oc.mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("form requests = %+v, want one reply and one dismiss", requests)
	}
	replyReq := requests[0]
	if replyReq.Method != http.MethodPost || replyReq.SessionId != "ses_web_child" || replyReq.FormId != "frm_web_child" ||
		!replyReq.AuthOK || replyReq.Username != "opencode" || replyReq.Password != oc.password {
		t.Fatalf("reply request = %+v, want authenticated POST child form", replyReq)
	}
	var payload map[string]any
	if err := json.Unmarshal(replyReq.Body, &payload); err != nil {
		t.Fatalf("decode reply body %q: %v", string(replyReq.Body), err)
	}
	answer, ok := payload["answer"].(map[string]any)
	if len(payload) != 1 || !ok || answer["name"] != "Ada" || answer["count"] != float64(2) ||
		answer["ok"] != true || fmt.Sprint(answer["tags"]) != "[a b]" {
		t.Fatalf("reply payload = %#v, want answer map with typed values", payload)
	}
	dismissReq := requests[1]
	if dismissReq.Method != http.MethodDelete || dismissReq.SessionId != "ses_web_child" || dismissReq.FormId != "frm_web_child" {
		t.Fatalf("dismiss request = %+v, want authenticated DELETE child form", dismissReq)
	}
}

func TestAgentChatFormsEndpointsValidationAndFailureCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)

	post := func(path, body string) spawnErrorOnly {
		t.Helper()
		resp := decodeResp[any](t, serve(t, engine, http.MethodPost, path, body))
		return spawnErrorOnly{Error: resp.Error, ErrorCode: resp.ErrorCode}
	}
	validationCases := []struct {
		name string
		path string
		body string
	}{
		{name: "reply missing session", path: "/ticket/agent-chats/forms/reply", body: `{"formId":"frm_1","answer":{"a":"b"}}`},
		{name: "reply blank session", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"  ","formId":"frm_1","answer":{"a":"b"}}`},
		{name: "reply missing form", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","answer":{"a":"b"}}`},
		{name: "reply blank form", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"  ","answer":{"a":"b"}}`},
		{name: "reply missing answer", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"frm_1"}`},
		{name: "reply null answer", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"frm_1","answer":null}`},
		{name: "reply invalid answer shape", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"frm_1","answer":[]}`},
		{name: "reply invalid answer value", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"frm_1","answer":{"a":{"nested":true}}}`},
		{name: "dismiss missing session", path: "/ticket/agent-chats/forms/dismiss", body: `{"formId":"frm_1"}`},
		{name: "dismiss blank form", path: "/ticket/agent-chats/forms/dismiss", body: `{"sessionId":"ses_web_root","formId":"  "}`},
	}
	for _, c := range validationCases {
		t.Run(c.name, func(t *testing.T) {
			got := post(c.path, c.body)
			if !got.Error || got.ErrorCode != spawn.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %s", got, spawn.ErrCodeValidationFailed)
			}
		})
	}
	oc.mu.Lock()
	if len(oc.formRequests) != 0 {
		t.Fatalf("form requests for validation failures = %+v, want none", oc.formRequests)
	}
	oc.mu.Unlock()

	cases := []struct {
		name    string
		path    string
		body    string
		dismiss bool
		status  int
		code    string
	}{
		{name: "reply invalid", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"frm_1","answer":{"a":"b"}}`, status: http.StatusBadRequest, code: spawn.ErrCodeAgentFormInvalid},
		{name: "reply not found", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"frm_1","answer":{"a":"b"}}`, status: http.StatusNotFound, code: spawn.ErrCodeAgentFormNotFound},
		{name: "reply settled", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"frm_1","answer":{"a":"b"}}`, status: http.StatusConflict, code: spawn.ErrCodeAgentFormSettled},
		{name: "reply upstream", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"frm_1","answer":{"a":"b"}}`, status: http.StatusInternalServerError, code: spawn.ErrCodeAgentFormFailed},
		{name: "reply auth", path: "/ticket/agent-chats/forms/reply", body: `{"sessionId":"ses_web_root","formId":"frm_1","answer":{"a":"b"}}`, status: http.StatusUnauthorized, code: spawn.ErrCodeAgentServiceUnavailable},
		{name: "dismiss bad request", path: "/ticket/agent-chats/forms/dismiss", body: `{"sessionId":"ses_web_root","formId":"frm_1"}`, dismiss: true, status: http.StatusBadRequest, code: spawn.ErrCodeAgentFormFailed},
		{name: "dismiss not found", path: "/ticket/agent-chats/forms/dismiss", body: `{"sessionId":"ses_web_root","formId":"frm_1"}`, dismiss: true, status: http.StatusNotFound, code: spawn.ErrCodeAgentFormNotFound},
		{name: "dismiss settled", path: "/ticket/agent-chats/forms/dismiss", body: `{"sessionId":"ses_web_root","formId":"frm_1"}`, dismiss: true, status: http.StatusConflict, code: spawn.ErrCodeAgentFormSettled},
		{name: "dismiss upstream", path: "/ticket/agent-chats/forms/dismiss", body: `{"sessionId":"ses_web_root","formId":"frm_1"}`, dismiss: true, status: http.StatusInternalServerError, code: spawn.ErrCodeAgentFormFailed},
		{name: "dismiss auth", path: "/ticket/agent-chats/forms/dismiss", body: `{"sessionId":"ses_web_root","formId":"frm_1"}`, dismiss: true, status: http.StatusUnauthorized, code: spawn.ErrCodeAgentServiceUnavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.formReplyStatus = 0
				f.formCancelStatus = 0
				if c.dismiss {
					f.formCancelStatus = c.status
				} else {
					f.formReplyStatus = c.status
				}
			})
			got := post(c.path, c.body)
			if !got.Error || got.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", got, c.code)
			}
		})
	}

	oc.set(func(f *webFakeOpenCode) {
		f.formReplyStatus = 0
		f.formCancelStatus = 0
	})
	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	if got := post("/ticket/agent-chats/forms/reply", `{"sessionId":"ses_web_root","formId":"frm_1","answer":{"a":"b"}}`); !got.Error || got.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service reply = %+v, want %s", got, spawn.ErrCodeAgentServiceUnavailable)
	}
	if got := post("/ticket/agent-chats/forms/dismiss", `{"sessionId":"ses_web_root","formId":"frm_1"}`); !got.Error || got.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service dismiss = %+v, want %s", got, spawn.ErrCodeAgentServiceUnavailable)
	}
}

type spawnErrorOnly struct {
	Error     bool
	ErrorCode string
}
