// Seam: web HTTP handlers — pendingPermissions in GET /ticket/agent-chats/messages and
// POST /ticket/agent-chats/permissions/reply through the miso gin router with a temporary SQLite
// database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

type agentChatPermissionReplyData struct {
	SessionId          string `json:"sessionId"`
	RequestId          string `json:"requestId"`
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
}

func webPermissionFixture() []map[string]any {
	return []map[string]any{
		{
			"id":        "perm_web_root",
			"sessionID": "ses_web_root",
			"action":    "bash",
			"resources": []string{"rm -rf /tmp/web"},
			"save":      []string{"bash"},
			"metadata":  map[string]any{"command": "rm -rf /tmp/web", "description": "Remove temp"},
			"source":    map[string]any{"type": "tool", "callID": "call_web"},
			"message":   "Allow this command?",
		},
		{
			"id":        "perm_web_child",
			"sessionID": "ses_web_child",
			"action":    "edit",
			"resources": []string{"main.go"},
		},
		{
			"id":        "perm_web_other",
			"sessionID": "ses_web_other",
			"action":    "read",
		},
	}
}

func seedWebPermissionTree(oc *webFakeOpenCode) {
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_web_root", Directory: "/dir/permissions"},
			{ID: "ses_web_child", ParentID: "ses_web_root", HasParent: true, Directory: "/dir/permissions"},
			{ID: "ses_web_grand", ParentID: "ses_web_child", HasParent: true, Directory: "/dir/permissions"},
			{ID: "ses_web_other", ParentID: "ses_web_root", HasParent: true, Directory: "/dir/other"},
		}
		f.messagePages["ses_web_root"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
		f.permissionsByDir["/dir/permissions"] = webPermissionFixture()
	})
}

func TestAgentChatPermissionEndpointsListReplyAndUpdatePending(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_root")
	seedWebPermissionTree(oc)

	snapshotRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_root", "")
	snapshot := decodeResp[agentChatMessagesData](t, snapshotRaw)
	if snapshot.Error {
		t.Fatalf("GET messages snapshot: %+v", snapshot)
	}
	if snapshot.Data.PendingPermissions == nil {
		t.Fatal("pendingPermissions = nil, want array")
	}
	if len(snapshot.Data.PendingPermissions) != 2 {
		t.Fatalf("pendingPermissions = %+v, want root and child permissions only", snapshot.Data.PendingPermissions)
	}
	root := snapshot.Data.PendingPermissions[0]
	if root.ID != "perm_web_root" || root.SessionId != "ses_web_root" || root.Action != "bash" ||
		root.Message != "Allow this command?" || len(root.Resources) != 1 || root.Resources[0] != "rm -rf /tmp/web" ||
		len(root.Save) != 1 || root.Save[0] != "bash" || root.Metadata["command"] != "rm -rf /tmp/web" ||
		root.Metadata["description"] != "Remove temp" || root.Source["type"] != "tool" || root.Source["callID"] != "call_web" {
		t.Fatalf("root pending permission = %+v, want full request fields", root)
	}
	child := snapshot.Data.PendingPermissions[1]
	if child.ID != "perm_web_child" || child.SessionId != "ses_web_child" || child.Action != "edit" ||
		len(child.Resources) != 1 || child.Resources[0] != "main.go" || child.Save == nil || len(child.Save) != 0 {
		t.Fatalf("child pending permission = %+v, want mapped fields with non-null empty save", child)
	}
	if !strings.Contains(snapshotRaw.Body.String(), `"pendingPermissions":[`) || strings.Contains(snapshotRaw.Body.String(), "perm_web_other") {
		t.Fatalf("messages body = %s, want filtered pendingPermissions array", snapshotRaw.Body.String())
	}

	replyRaw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/permissions/reply",
		`{"sessionId":" ses_web_root ","requestId":" perm_web_child ","decision":"always"}`)
	reply := decodeResp[agentChatPermissionReplyData](t, replyRaw)
	if reply.Error {
		t.Fatalf("POST permissions/reply: %+v", reply)
	}
	if reply.Data.SessionId != "ses_web_root" || reply.Data.RequestId != "perm_web_child" {
		t.Fatalf("reply echo = %+v, want ses_web_root/perm_web_child", reply.Data)
	}
	if len(reply.Data.PendingPermissions) != 1 || reply.Data.PendingPermissions[0].ID != "perm_web_root" {
		t.Fatalf("reply pendingPermissions = %+v, want remaining root permission", reply.Data.PendingPermissions)
	}
	if !strings.Contains(replyRaw.Body.String(), `"pendingPermissions":[`) {
		t.Fatalf("reply body = %s, want pendingPermissions array", replyRaw.Body.String())
	}

	oc.mu.Lock()
	replies := append([]webFakeOpenCodePermissionReplyRequest(nil), oc.permissionReplyRequests...)
	oc.mu.Unlock()
	if len(replies) != 1 {
		t.Fatalf("permission reply requests = %+v, want one", replies)
	}
	replyReq := replies[0]
	if replyReq.Path != "/api/session/ses_web_child/permission/perm_web_child/reply" ||
		!replyReq.AuthOK || replyReq.Username != "opencode" || replyReq.Password != oc.password {
		t.Fatalf("permission reply request = %+v, want authenticated owning session path", replyReq)
	}
	var payload map[string]any
	if err := json.Unmarshal(replyReq.Body, &payload); err != nil {
		t.Fatalf("decode reply body %q: %v", string(replyReq.Body), err)
	}
	if len(payload) != 1 || payload["decision"] != "always" {
		t.Fatalf("reply payload = %#v, want only decision always", payload)
	}

	emptyRaw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/permissions/reply",
		`{"sessionId":"ses_web_root","requestId":"perm_web_root","decision":"reject"}`)
	empty := decodeResp[agentChatPermissionReplyData](t, emptyRaw)
	if empty.Error {
		t.Fatalf("POST permissions/reply last: %+v", empty)
	}
	if empty.Data.PendingPermissions == nil || len(empty.Data.PendingPermissions) != 0 {
		t.Fatalf("last reply pendingPermissions = %#v, want non-null empty array", empty.Data.PendingPermissions)
	}
	if !strings.Contains(emptyRaw.Body.String(), `"pendingPermissions":[]`) {
		t.Fatalf("last reply body = %s, want pendingPermissions empty array", emptyRaw.Body.String())
	}
}

func TestAgentChatMessagesReturnsNonNullEmptyPendingPermissions(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_empty_perm")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_empty_perm", Directory: "/dir/empty-perm"}}
		f.messagePages["ses_web_empty_perm"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
		f.permissionsByDir["/dir/empty-perm"] = make([]map[string]any, 0)
	})
	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_empty_perm", "")
	resp := decodeResp[agentChatMessagesData](t, raw)
	if resp.Error {
		t.Fatalf("GET messages: %+v", resp)
	}
	if resp.Data.PendingPermissions == nil || len(resp.Data.PendingPermissions) != 0 {
		t.Fatalf("pendingPermissions = %#v, want non-null empty array", resp.Data.PendingPermissions)
	}
	if !strings.Contains(raw.Body.String(), `"pendingPermissions":[]`) {
		t.Fatalf("messages body = %s, want pendingPermissions empty array", raw.Body.String())
	}
}

func TestAgentChatPermissionReplyEndpointValidationAndFailureCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_root")
	seedWebPermissionTree(oc)

	post := func(body string) spawnErrorOnly {
		t.Helper()
		resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/permissions/reply", body))
		return spawnErrorOnly{Error: resp.Error, ErrorCode: resp.ErrorCode}
	}
	validationCases := []struct {
		name string
		body string
	}{
		{name: "missing session", body: `{"requestId":"perm_web_root","decision":"once"}`},
		{name: "blank session", body: `{"sessionId":"  ","requestId":"perm_web_root","decision":"once"}`},
		{name: "missing request", body: `{"sessionId":"ses_web_root","decision":"once"}`},
		{name: "blank request", body: `{"sessionId":"ses_web_root","requestId":"  ","decision":"once"}`},
		{name: "missing decision", body: `{"sessionId":"ses_web_root","requestId":"perm_web_root"}`},
		{name: "blank decision", body: `{"sessionId":"ses_web_root","requestId":"perm_web_root","decision":"  "}`},
		{name: "invalid decision", body: `{"sessionId":"ses_web_root","requestId":"perm_web_root","decision":"yes"}`},
	}
	before := oc.requestCount()
	for _, c := range validationCases {
		t.Run(c.name, func(t *testing.T) {
			got := post(c.body)
			if !got.Error || got.ErrorCode != spawn.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %s", got, spawn.ErrCodeValidationFailed)
			}
		})
	}
	got := post(`{"sessionId":"ses_unknown","requestId":"perm_web_root","decision":"once"}`)
	if !got.Error || got.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat response = %+v, want %s", got, ticket.ErrCodeAgentChatNotFound)
	}
	if after := oc.requestCount(); after != before {
		t.Fatalf("opencode requests after validation/unknown chat = %d, want unchanged %d", after, before)
	}

	got = post(`{"sessionId":"ses_web_root","requestId":"perm_web_other","decision":"once"}`)
	if !got.Error || got.ErrorCode != spawn.ErrCodeAgentPermissionNotFound {
		t.Fatalf("unowned request response = %+v, want %s", got, spawn.ErrCodeAgentPermissionNotFound)
	}
	oc.mu.Lock()
	if len(oc.permissionReplyRequests) != 0 {
		t.Fatalf("reply requests for unowned request = %+v, want none", oc.permissionReplyRequests)
	}
	oc.mu.Unlock()

	cases := []struct {
		name   string
		status int
		code   string
	}{
		{name: "invalid 400", status: http.StatusBadRequest, code: spawn.ErrCodeAgentPermissionInvalid},
		{name: "not found 404", status: http.StatusNotFound, code: spawn.ErrCodeAgentPermissionNotFound},
		{name: "auth 401", status: http.StatusUnauthorized, code: spawn.ErrCodeAgentServiceUnavailable},
		{name: "upstream 500", status: http.StatusInternalServerError, code: spawn.ErrCodeAgentPermissionFailed},
		{name: "unexpected 200", status: http.StatusOK, code: spawn.ErrCodeAgentPermissionFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.permissionReplyStatus = c.status
				f.permissionStatus = 0
				f.permissionBody = ""
			})
			got := post(`{"sessionId":"ses_web_root","requestId":"perm_web_child","decision":"once"}`)
			if !got.Error || got.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", got, c.code)
			}
		})
	}
	oc.set(func(f *webFakeOpenCode) {
		f.permissionReplyStatus = 0
		f.permissionStatus = http.StatusInternalServerError
	})
	if got := post(`{"sessionId":"ses_web_root","requestId":"perm_web_root","decision":"once"}`); !got.Error || got.ErrorCode != spawn.ErrCodeAgentPermissionFailed {
		t.Fatalf("pending list failure response = %+v, want %s", got, spawn.ErrCodeAgentPermissionFailed)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.permissionStatus = http.StatusUnauthorized
	})
	if got := post(`{"sessionId":"ses_web_root","requestId":"perm_web_root","decision":"once"}`); !got.Error || got.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("pending list auth response = %+v, want %s", got, spawn.ErrCodeAgentServiceUnavailable)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.permissionStatus = 0
		f.permissionBody = ""
	})
	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	if got := post(`{"sessionId":"ses_web_root","requestId":"perm_web_root","decision":"once"}`); !got.Error || got.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service response = %+v, want %s", got, spawn.ErrCodeAgentServiceUnavailable)
	}
}

func TestAgentChatPermissionReplyEndpointFollowsRemoteAccessGate(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_perm_remote")
	seedWebPermissionTree(oc)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_perm_remote", Directory: "/dir/permissions"}}
		f.permissionsByDir["/dir/permissions"] = []map[string]any{
			{"id": "perm_remote", "sessionID": "ses_web_perm_remote", "action": "bash"},
		}
	})
	body := `{"sessionId":"ses_web_perm_remote","requestId":"perm_remote","decision":"once"}`

	unauthorized := serveRemote(t, engine, http.MethodPost, "/ticket/agent-chats/permissions/reply", "192.168.1.50:5555", body, nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("remote POST without session status = %d body %q, want 401", unauthorized.Code, unauthorized.Body.String())
	}
	if count := oc.requestCount(); count != 0 {
		t.Fatalf("opencode requests after unauthorized remote permission reply = %d, want 0", count)
	}

	cookie := remoteSessionCookie(t, engine)
	rec := serveRemote(t, engine, http.MethodPost, "/ticket/agent-chats/permissions/reply", "192.168.1.50:5555", body, map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("remote POST with session status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	resp := decodeRemoteResp[agentChatPermissionReplyData](t, rec)
	if resp.Error || resp.Data.SessionId != "ses_web_perm_remote" || resp.Data.RequestId != "perm_remote" || len(resp.Data.PendingPermissions) != 0 {
		t.Fatalf("remote permission reply response = %+v, want answered request and empty pending list", resp)
	}
}
