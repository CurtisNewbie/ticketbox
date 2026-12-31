// Seam: web HTTP handlers — removed Ticket Artifact routes return not found and ticket, comment
// and Agent Chat responses omit artifact fields through the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func assertNoArtifactFieldsInBody(t *testing.T, label, body string) {
	t.Helper()
	for _, field := range []string{`"artifacts"`, `"artifactIds"`, `"maxArtifacts"`} {
		if strings.Contains(body, field) {
			t.Fatalf("%s response = %s, want no %s", label, body, field)
		}
	}
}

func TestRemovedTicketArtifactRoutesReturnNotFound(t *testing.T) {
	prepare(t)
	engine := newRouter()
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodPost, path: "/ticket/artifact", body: ""},
		{method: http.MethodGet, path: "/ticket/artifact?id=20123456789ABCDEFGHJKMNPQR0"},
		{method: http.MethodPost, path: "/ticket/agent-chats/artifacts/remove", body: `{"sessionId":"ses_web_removed","artifactId":"20123456789ABCDEFGHJKMNPQR0"}`},
	} {
		rec := serve(t, engine, tc.method, tc.path, tc.body)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s status = %d body %q, want 404", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestTicketCommentAndAgentChatResponsesOmitArtifactFields(t *testing.T) {
	prepare(t)
	engine := newRouter()

	home := ensureWebHomeOption(t, "ticketbox")
	createRec := serve(t, engine, http.MethodPost, "/ticket/create", fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"ready"}`, home))
	assertNoArtifactFieldsInBody(t, "create ticket", createRec.Body.String())
	created := decodeResp[ticket.Entry](t, createRec)
	if created.Error {
		t.Fatalf("create ticket: %+v", created)
	}
	recordId := created.Data.RecordId

	getRec := serve(t, engine, http.MethodGet, "/ticket/get?id="+recordId, "")
	assertNoArtifactFieldsInBody(t, "get ticket", getRec.Body.String())

	listRec := serve(t, engine, http.MethodGet, "/ticket/list", "")
	assertNoArtifactFieldsInBody(t, "list tickets", listRec.Body.String())

	updateRec := serve(t, engine, http.MethodPost, "/ticket/update", `{"id":"`+recordId+`","title":"t2","home":"ticketbox","description":"d"}`)
	assertNoArtifactFieldsInBody(t, "update ticket", updateRec.Body.String())

	commentRec := serve(t, engine, http.MethodPost, "/ticket/comment", `{"id":"`+recordId+`","content":"hello"}`)
	assertNoArtifactFieldsInBody(t, "append comment", commentRec.Body.String())

	commentsRec := serve(t, engine, http.MethodGet, "/ticket/comments?id="+recordId, "")
	assertNoArtifactFieldsInBody(t, "list comments", commentsRec.Body.String())

	statusRec := serve(t, engine, http.MethodPost, "/ticket/status", `{"id":"`+recordId+`","status":"followed"}`)
	assertNoArtifactFieldsInBody(t, "status ticket", statusRec.Body.String())

	deleteRec := serve(t, engine, http.MethodPost, "/ticket/delete", `{"id":"`+recordId+`"}`)
	assertNoArtifactFieldsInBody(t, "delete ticket", deleteRec.Body.String())

	restoreRec := serve(t, engine, http.MethodPost, "/ticket/restore", `{"id":"`+recordId+`"}`)
	assertNoArtifactFieldsInBody(t, "restore ticket", restoreRec.Body.String())

	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_removed_fields")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_removed_fields", Directory: t.TempDir()}}
		f.messagePages["ses_web_removed_fields"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
	})
	messagesRec := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_removed_fields", "")
	if messagesRec.Code != http.StatusOK {
		t.Fatalf("agent chat messages status = %d body = %s, want 200", messagesRec.Code, messagesRec.Body.String())
	}
	assertNoArtifactFieldsInBody(t, "agent chat messages", messagesRec.Body.String())
}
