// Seam: web HTTP handler — POST /ticket/agent-chats/messages/abort through the miso gin router
// with a temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/gin-gonic/gin"
)

type agentChatAbortData struct {
	SessionId   string `json:"sessionId"`
	Interrupted bool   `json:"interrupted"`
}

func postAgentChatAbort(t *testing.T, engine *gin.Engine, sessionId string) (agentChatAbortData, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"sessionId": sessionId})
	if err != nil {
		t.Fatalf("marshal abort request: %v", err)
	}
	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages/abort", string(body))
	resp := decodeResp[agentChatAbortData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/messages/abort: %+v", resp)
	}
	return resp.Data, raw.Body.String()
}

func TestAgentChatAbortEndpointInterruptsActiveTreeAndReturnsInterrupted(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_abort")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_abort", Directory: "/work/root"},
			{ID: "ses_child", ParentID: "ses_abort", HasParent: true, Directory: "/work/root"},
			{ID: "ses_idle", ParentID: "ses_abort", HasParent: true, Directory: "/work/root"},
			{ID: "ses_grand", ParentID: "ses_child", HasParent: true, Directory: "/work/root"},
			{ID: "ses_other", Directory: "/work/root"},
		}
		f.active = []string{"ses_grand", "ses_other", "ses_abort", "ses_child"}
		f.interruptedBySession = map[string]bool{
			"ses_abort": false,
			"ses_child": true,
			"ses_grand": false,
		}
		f.inboxBodies["ses_abort"] = `{"data":[{"id":"msg_queued","type":"user","delivery":"queue","payload":{"text":"Keep queued"}}]}`
	})

	data, raw := postAgentChatAbort(t, engine, " ses_abort ")
	if data.SessionId != "ses_abort" || !data.Interrupted {
		t.Fatalf("abort result = %+v, want ses_abort interrupted true", data)
	}
	if !stringsContainsAll(raw, `"sessionId":"ses_abort"`, `"interrupted":true`) {
		t.Fatalf("abort body = %s, want sessionId and interrupted true", raw)
	}

	oc.mu.Lock()
	interrupts := append([]webFakeOpenCodeInterruptRequest(nil), oc.interruptRequests...)
	inboxDeletes := len(oc.inboxDeleteRequests)
	inboxReads := len(oc.inboxRequests)
	oc.mu.Unlock()
	if len(interrupts) != 3 {
		t.Fatalf("interrupt requests = %+v, want 3", interrupts)
	}
	wantOrder := []string{"ses_abort", "ses_child", "ses_grand"}
	for i, want := range wantOrder {
		req := interrupts[i]
		if req.SessionId != want || req.Path != "/api/session/"+want+"/interrupt" || req.RawQuery != "resume=false" || req.Resume != "false" {
			t.Fatalf("interrupt[%d] = %+v, want %s interrupt with resume=false", i, req, want)
		}
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("interrupt[%d] auth = %+v, want opencode basic auth", i, req)
		}
	}
	if inboxDeletes != 0 || inboxReads != 0 {
		t.Fatalf("inbox requests = deletes %d reads %d, want untouched", inboxDeletes, inboxReads)
	}
}

func TestAgentChatAbortEndpointIdleReturnsInterruptedFalseWithoutInterruptCall(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_abort_idle")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_abort_idle", Directory: "/work/root"},
			{ID: "ses_other", Directory: "/work/root"},
		}
		f.active = []string{"ses_other"}
	})

	data, raw := postAgentChatAbort(t, engine, "ses_abort_idle")
	if data.SessionId != "ses_abort_idle" || data.Interrupted {
		t.Fatalf("abort result = %+v, want ses_abort_idle interrupted false", data)
	}
	if !stringsContainsAll(raw, `"sessionId":"ses_abort_idle"`, `"interrupted":false`) {
		t.Fatalf("abort body = %s, want sessionId and interrupted false", raw)
	}
	oc.mu.Lock()
	interrupts := len(oc.interruptRequests)
	oc.mu.Unlock()
	if interrupts != 0 {
		t.Fatalf("interrupt requests = %d, want 0 for idle tree", interrupts)
	}
	if count := oc.requestCount(); count != 2 {
		t.Fatalf("opencode requests = %d, want only session list and active lookup", count)
	}
}

func TestAgentChatAbortEndpointValidatesAndMapsFailures(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_abort_fail")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_abort_fail", Directory: "/work/root"}}
		f.active = []string{"ses_abort_fail"}
	})
	postExpectError := func(t *testing.T, sessionId string) string {
		t.Helper()
		body, err := json.Marshal(map[string]string{"sessionId": sessionId})
		if err != nil {
			t.Fatalf("marshal abort request: %v", err)
		}
		resp := decodeResp[agentChatAbortData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages/abort", string(body)))
		if !resp.Error {
			t.Fatalf("abort %q = %+v, want error", sessionId, resp)
		}
		return resp.ErrorCode
	}

	before := oc.requestCount()
	if code := postExpectError(t, "  "); code != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank session code = %q, want %s", code, ticket.ErrCodeValidationFailed)
	}
	if code := postExpectError(t, "ses_unknown"); code != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat code = %q, want %s", code, ticket.ErrCodeAgentChatNotFound)
	}
	if after := oc.requestCount(); after != before {
		t.Fatalf("opencode requests after validation failures = %d, want unchanged %d", after, before)
	}

	cases := []struct {
		name     string
		setup    func(f *webFakeOpenCode)
		wantCode string
	}{
		{name: "interrupt unauthorized", setup: func(f *webFakeOpenCode) { f.interruptStatus = http.StatusUnauthorized }, wantCode: spawn.ErrCodeAgentServiceUnavailable},
		{name: "interrupt server error", setup: func(f *webFakeOpenCode) { f.interruptStatus = http.StatusInternalServerError }, wantCode: spawn.ErrCodeAgentChatFailed},
		{name: "active server error", setup: func(f *webFakeOpenCode) { f.activeStatus = http.StatusInternalServerError }, wantCode: spawn.ErrCodeAgentChatFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.interruptStatus = 0
				f.activeStatus = 0
				c.setup(f)
			})
			if code := postExpectError(t, "ses_abort_fail"); code != c.wantCode {
				t.Fatalf("%s code = %q, want %s", c.name, code, c.wantCode)
			}
		})
	}

	oc.set(func(f *webFakeOpenCode) {
		f.interruptStatus = 0
		f.activeStatus = 0
	})
	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	if code := postExpectError(t, "ses_abort_fail"); code != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service file code = %q, want %s", code, spawn.ErrCodeAgentServiceUnavailable)
	}
}

func TestAgentChatAbortEndpointFollowsRemoteAccessGate(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_abort_remote")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_abort_remote", Directory: "/work/root"}}
		f.active = []string{"ses_abort_remote"}
	})
	body := `{"sessionId":"ses_abort_remote"}`

	unauthorized := serveRemote(t, engine, http.MethodPost, "/ticket/agent-chats/messages/abort", "192.168.1.50:5555", body, nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("remote POST without session status = %d body %q, want 401", unauthorized.Code, unauthorized.Body.String())
	}
	if count := oc.requestCount(); count != 0 {
		t.Fatalf("opencode requests after unauthorized remote abort = %d, want 0", count)
	}

	cookie := remoteSessionCookie(t, engine)
	rec := serveRemote(t, engine, http.MethodPost, "/ticket/agent-chats/messages/abort", "192.168.1.50:5555", body, map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("remote POST with session status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	resp := decodeRemoteResp[agentChatAbortData](t, rec)
	if resp.Error || resp.Data.SessionId != "ses_abort_remote" || !resp.Data.Interrupted {
		t.Fatalf("remote abort response = %+v, want ses_abort_remote interrupted true", resp)
	}
}

func stringsContainsAll(value string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(value, part) {
			return false
		}
	}
	return true
}
