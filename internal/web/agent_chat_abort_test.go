// Seam: web HTTP handler — POST /ticket/agent-chats/messages/abort through the miso gin router
// with a temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/base64"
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
	Restored    *struct {
		Text   string               `json:"text"`
		Images []agentChatImageData `json:"images"`
	} `json:"restored"`
}

func postAgentChatAbortRequest(t *testing.T, engine *gin.Engine, request map[string]any) (agentChatAbortData, string) {
	t.Helper()
	body, err := json.Marshal(request)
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

func postAgentChatAbort(t *testing.T, engine *gin.Engine, sessionId string) (agentChatAbortData, string) {
	t.Helper()
	return postAgentChatAbortRequest(t, engine, map[string]any{"sessionId": sessionId})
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
	if strings.Contains(raw, `"restored"`) {
		t.Fatalf("abort body = %s, restored must be absent without restore request", raw)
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
		if req.SessionId != want || req.Path != "/api/session/"+want+"/interrupt" || req.RawQuery != "resume=true" || req.Resume != "true" {
			t.Fatalf("interrupt[%d] = %+v, want %s interrupt with resume=true", i, req, want)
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
	if strings.Contains(raw, `"restored"`) {
		t.Fatalf("abort body = %s, restored must be absent for idle tree", raw)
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

func TestAgentChatAbortEndpointRestoresPromptAndImagesWhenRequested(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_abort_restore"
	seedWebAgentChat(t, sessionId)
	pngB64 := base64.StdEncoding.EncodeToString(testPNG())
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/work/root"}}
		f.active = []string{sessionId}
		f.interruptedBySession[sessionId] = true
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[
				{"id":"msg_a","time":{"created":3000},"type":"assistant","content":[{"type":"text","text":"  "}],"error":{"type":"aborted","message":"Step interrupted"}},
				{"id":"msg_u","time":{"created":2000},"type":"user","text":"restore prompt","files":[{"uri":"data:image/png;base64,` + pngB64 + `","name":"shot.png"}]}
			],"cursor":{"previous":"","next":"older"}}`,
			"older": `{"data":[
				{"id":"msg_old","time":{"created":1000},"type":"user","text":"older prompt"}
			],"cursor":{"previous":"","next":""}}`,
		}
	})

	data, raw := postAgentChatAbortRequest(t, engine, map[string]any{"sessionId": " " + sessionId + " ", "restore": true})
	if data.SessionId != sessionId || !data.Interrupted {
		t.Fatalf("abort result = %+v, want %s interrupted true", data, sessionId)
	}
	if data.Restored == nil || data.Restored.Text != "restore prompt" {
		t.Fatalf("restored = %+v, want restore prompt", data.Restored)
	}
	if len(data.Restored.Images) != 1 {
		t.Fatalf("restored images = %+v, want one image", data.Restored.Images)
	}
	image := data.Restored.Images[0]
	if image.ID == "" || image.Filename != "shot.png" || image.ContentType != ticket.ImageTypePNG || image.Size == 0 || image.Url == "" {
		t.Fatalf("restored image = %+v, want unbound PNG metadata", image)
	}
	if !stringsContainsAll(raw, `"restored":{`, `"text":"restore prompt"`, `"images":[`) || strings.Contains(raw, `"images":null`) {
		t.Fatalf("abort body = %s, want restored with non-null images array", raw)
	}

	var storedIds []string
	if err := testDB.Table(ticket.TableTicketImage).Pluck("record_id", &storedIds).Error; err != nil {
		t.Fatalf("list Ticket Image rows: %v", err)
	}
	if len(storedIds) != 1 || storedIds[0] != image.ID {
		t.Fatalf("stored Ticket Image ids = %v, want exactly %s", storedIds, image.ID)
	}
	var unbound int64
	if err := testDB.Table(ticket.TableTicketImage).Where("ticket_record_id IS NULL AND comment_record_id IS NULL").Count(&unbound).Error; err != nil {
		t.Fatalf("count unbound Ticket Images: %v", err)
	}
	if unbound != 1 {
		t.Fatalf("unbound Ticket Images = %d, want 1", unbound)
	}

	oc.mu.Lock()
	waits := append([]webFakeOpenCodeReadRequest(nil), oc.waitRequests...)
	messages := append([]webFakeOpenCodeMessageRequest(nil), oc.messageRequests...)
	reverts := append([]webFakeOpenCodeRevertRequest(nil), oc.revertRequests...)
	var revertAfterCommit any
	if len(oc.sessions) > 0 {
		revertAfterCommit = oc.sessions[0].Revert
	}
	oc.mu.Unlock()
	if len(waits) != 1 || waits[0].Method != http.MethodPost || waits[0].Path != "/api/experimental/session/"+sessionId+"/wait" || !waits[0].AuthOK {
		t.Fatalf("wait requests = %+v, want one authenticated POST wait", waits)
	}
	cursors := map[string]bool{}
	for _, req := range messages {
		cursors[req.Cursor] = true
	}
	if !cursors[""] || !cursors["older"] {
		t.Fatalf("message cursors = %v, want paginated blank and older pages", cursors)
	}
	if len(reverts) != 2 || reverts[0].Action != "stage" || reverts[1].Action != "commit" {
		t.Fatalf("revert requests = %+v, want stage then commit", reverts)
	}
	for _, req := range reverts {
		if req.SessionId != sessionId || !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("revert request = %+v, want authenticated request for %s", req, sessionId)
		}
	}
	var stagePayload map[string]any
	if err := json.Unmarshal(reverts[0].Body, &stagePayload); err != nil {
		t.Fatalf("decode stage payload %q: %v", string(reverts[0].Body), err)
	}
	if len(stagePayload) != 2 || stagePayload["messageID"] != "msg_u" || stagePayload["files"] != false {
		t.Fatalf("stage payload = %#v, want messageID msg_u and files false", stagePayload)
	}
	if revertAfterCommit != nil {
		t.Fatalf("session revert after commit = %+v, want nil", revertAfterCommit)
	}
}

func TestAgentChatAbortEndpointMapsRestoreFailures(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_abort_restore_fail"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/work/root"}}
		f.active = []string{sessionId}
		f.interruptedBySession[sessionId] = true
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_u","time":{"created":1000},"type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`,
		}
	})
	cases := []struct {
		name     string
		setup    func(f *webFakeOpenCode)
		wantCode string
	}{
		{name: "wait status error", setup: func(f *webFakeOpenCode) { f.waitStatus = http.StatusInternalServerError }, wantCode: spawn.ErrCodeAgentChatFailed},
		{name: "wait unauthorized", setup: func(f *webFakeOpenCode) { f.waitStatus = http.StatusUnauthorized }, wantCode: spawn.ErrCodeAgentServiceUnavailable},
		{name: "stage status error", setup: func(f *webFakeOpenCode) { f.revertStageStatus = http.StatusInternalServerError }, wantCode: spawn.ErrCodeAgentChatFailed},
		{name: "commit status error", setup: func(f *webFakeOpenCode) { f.revertCommitStatus = http.StatusInternalServerError }, wantCode: spawn.ErrCodeAgentChatFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.waitStatus = 0
				f.revertStageStatus = 0
				f.revertCommitStatus = 0
				f.revertRequests = nil
				f.waitRequests = nil
				c.setup(f)
			})
			body, err := json.Marshal(map[string]any{"sessionId": sessionId, "restore": true})
			if err != nil {
				t.Fatalf("marshal abort request: %v", err)
			}
			resp := decodeResp[agentChatAbortData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages/abort", string(body)))
			if !resp.Error || resp.ErrorCode != c.wantCode {
				t.Fatalf("%s response = %+v, want error %s", c.name, resp, c.wantCode)
			}
		})
	}
}

func TestAgentChatAbortEndpointReturnsNonNullEmptyRestoredImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_abort_restore_text"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/work/root"}}
		f.active = []string{sessionId}
		f.interruptedBySession[sessionId] = true
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_u","time":{"created":1000},"type":"user","text":"text only"}],"cursor":{"previous":"","next":""}}`,
		}
	})
	data, raw := postAgentChatAbortRequest(t, engine, map[string]any{"sessionId": sessionId, "restore": true})
	if data.Restored == nil || data.Restored.Text != "text only" || len(data.Restored.Images) != 0 {
		t.Fatalf("restored = %+v, want text only with no images", data.Restored)
	}
	if !strings.Contains(raw, `"images":[]`) || strings.Contains(raw, `"images":null`) {
		t.Fatalf("abort body = %s, want non-null empty images array", raw)
	}
}
