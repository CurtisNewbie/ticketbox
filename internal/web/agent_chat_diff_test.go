// Seam: web HTTP handlers — GET /ticket/agent-chats/diff through the miso gin router with a
// temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

type agentChatDiffData struct {
	Files []struct {
		File        string `json:"file"`
		Patch       string `json:"patch"`
		Additions   int    `json:"additions"`
		Deletions   int    `json:"deletions"`
		Status      string `json:"status"`
		StatusLabel string `json:"statusLabel"`
	} `json:"files"`
}

func TestAgentChatDiffEndpointReturnsFilesAndValidatesRequest(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_diff")
	oc.set(func(f *webFakeOpenCode) {
		f.messagePages["ses_web_diff"] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
		f.diffBody = `{"data":[
			{"file":"pkg/a.ts","patch":"diff --git a/pkg/a.ts b/pkg/a.ts\n@@ -1 +1 @@\n-a\n+b\n","additions":1,"deletions":1,"status":"modified"},
			{"file":"new.bin","patch":"","additions":0,"deletions":0,"status":"added"}
		]}`
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff?sessionId=ses_web_diff", "")
	resp := decodeResp[agentChatDiffData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/diff: %+v", resp)
	}
	if len(resp.Data.Files) != 2 {
		t.Fatalf("files = %+v, want 2", resp.Data.Files)
	}
	first := resp.Data.Files[0]
	if first.File != "pkg/a.ts" || first.Patch != "diff --git a/pkg/a.ts b/pkg/a.ts\n@@ -1 +1 @@\n-a\n+b\n" ||
		first.Additions != 1 || first.Deletions != 1 || first.Status != "modified" || first.StatusLabel != "Modified" {
		t.Fatalf("files[0] = %+v, want modified pkg/a.ts", first)
	}
	second := resp.Data.Files[1]
	if second.File != "new.bin" || second.Patch != "" || second.Additions != 0 || second.Deletions != 0 || second.Status != "added" || second.StatusLabel != "Added" {
		t.Fatalf("files[1] = %+v, want added new.bin with empty patch", second)
	}
	body := raw.Body.String()
	for _, want := range []string{`"files":[`, `"file":"pkg/a.ts"`, `"patch":"`, `"additions":1`, `"deletions":1`, `"status":"modified"`, `"statusLabel":"Modified"`, `"statusLabel":"Added"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("response body = %s, want %s", body, want)
		}
	}
	if strings.Contains(body, oc.password) {
		t.Fatalf("response body = %s, must not contain OpenCode password", body)
	}

	oc.set(func(f *webFakeOpenCode) { f.diffBody = `{"data":[]}` })
	emptyRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff?sessionId=ses_web_diff", "")
	empty := decodeResp[agentChatDiffData](t, emptyRaw)
	if empty.Error {
		t.Fatalf("empty GET /ticket/agent-chats/diff: %+v", empty)
	}
	if empty.Data.Files == nil || len(empty.Data.Files) != 0 {
		t.Fatalf("empty files = %#v, want empty array", empty.Data.Files)
	}
	if !strings.Contains(emptyRaw.Body.String(), `"files":[]`) {
		t.Fatalf("empty response body = %s, want files empty array", emptyRaw.Body.String())
	}

	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("missing sessionId = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff?sessionId=%20%20", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank sessionId = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff?sessionId=ses_unknown", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}
}

func TestAgentChatDiffEndpointFollowsRemoteAccessGate(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_diff_remote")
	oc.set(func(f *webFakeOpenCode) {
		f.messagePages["ses_web_diff_remote"] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
		f.diffBody = `{"data":[{"file":"remote.go","patch":"","additions":2,"deletions":0,"status":"added"}]}`
	})

	path := "/ticket/agent-chats/diff?sessionId=ses_web_diff_remote"
	unauthorized := serveRemote(t, engine, http.MethodGet, path, "192.168.1.50:5555", "", nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("remote GET without session status = %d body %q, want 401", unauthorized.Code, unauthorized.Body.String())
	}

	cookie := remoteSessionCookie(t, engine)
	rec := serveRemote(t, engine, http.MethodGet, path, "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("remote GET with session status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	resp := decodeRemoteResp[agentChatDiffData](t, rec)
	if resp.Error {
		t.Fatalf("remote GET /ticket/agent-chats/diff: %+v", resp)
	}
	if len(resp.Data.Files) != 1 || resp.Data.Files[0].File != "remote.go" || resp.Data.Files[0].Additions != 2 || resp.Data.Files[0].StatusLabel != "Added" {
		t.Fatalf("remote files = %+v, want remote.go with 2 additions and Added label", resp.Data.Files)
	}
}
