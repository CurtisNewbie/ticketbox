// Seam: web HTTP handlers — agentChatSessionId response fields, link-gated Agent Chat removal and
// link-change SSE signals over the miso gin router with temporary SQLite.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/gin-gonic/gin"
)

type attachmentLinkData struct {
	AgentAttachment    *ticket.AgentAttachment `json:"agentAttachment"`
	AgentChatSessionId string                  `json:"agentChatSessionId"`
}

func findListEntryWeb(t *testing.T, engine *gin.Engine, path string, id string) ticket.Entry {
	t.Helper()
	resp := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, path, ""))
	if resp.Error {
		t.Fatalf("GET %s: %+v", path, resp)
	}
	for _, entry := range resp.Data.Tickets {
		if entry.RecordId == id {
			return entry
		}
	}
	t.Fatalf("ticket %q not found in %s", id, path)
	return ticket.Entry{}
}

func attachmentLinkOf(t *testing.T, engine *gin.Engine, id string) attachmentLinkData {
	t.Helper()
	resp := decodeResp[attachmentLinkData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+id, ""))
	if resp.Error {
		t.Fatalf("GET /ticket/attachment?id=%s: %+v", id, resp)
	}
	return resp.Data
}

func TestTicketEndpointsExposeAgentChatSessionIdAcrossLifecycle(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}

	spawned, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	if got := findListEntryWeb(t, engine, "/ticket/list", spawned.RecordId).AgentChatSessionId; got != sessionId {
		t.Fatalf("list AgentChatSessionId after spawn = %q, want %q", got, sessionId)
	}
	if raw := serve(t, engine, http.MethodGet, "/ticket/list", ""); !strings.Contains(raw.Body.String(), `"agentChatSessionId":"`+sessionId+`"`) {
		t.Fatalf("list body = %s, want agentChatSessionId %q", raw.Body.String(), sessionId)
	}
	att := attachmentLinkOf(t, engine, spawned.RecordId)
	if att.AgentChatSessionId != sessionId || att.AgentAttachment == nil {
		t.Fatalf("attachment response after spawn = %+v, want link %q and attachment", att, sessionId)
	}
	if raw := serve(t, engine, http.MethodGet, "/ticket/attachment?id="+spawned.RecordId, ""); !strings.Contains(raw.Body.String(), `"agentChatSessionId":"`+sessionId+`"`) {
		t.Fatalf("attachment body = %s, want agentChatSessionId %q", raw.Body.String(), sessionId)
	}

	if resp := postStatus(t, engine, spawned.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, spawned.RecordId, ticket.StatusReady); resp.Error {
		t.Fatalf("ready: %+v", resp)
	}
	ready := findListEntryWeb(t, engine, "/ticket/list", spawned.RecordId)
	if ready.AgentAttachment != nil || ready.AgentChatSessionId != sessionId {
		t.Fatalf("ready entry = %+v, want no attachment and retained link %q", ready, sessionId)
	}
	att = attachmentLinkOf(t, engine, spawned.RecordId)
	if att.AgentAttachment != nil || att.AgentChatSessionId != sessionId {
		t.Fatalf("ready attachment response = %+v, want nil attachment and link %q", att, sessionId)
	}

	if resp := postStatus(t, engine, spawned.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed again: %+v", resp)
	}
	if resp := postStatus(t, engine, spawned.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	done := findListEntryWeb(t, engine, "/ticket/list", spawned.RecordId)
	if done.AgentAttachment != nil || done.AgentChatSessionId != sessionId {
		t.Fatalf("done entry = %+v, want no attachment and retained link %q", done, sessionId)
	}
	att = attachmentLinkOf(t, engine, spawned.RecordId)
	if att.AgentAttachment != nil || att.AgentChatSessionId != sessionId {
		t.Fatalf("done attachment response = %+v, want nil attachment and link %q", att, sessionId)
	}

	if resp := postID(t, engine, "/ticket/delete", spawned.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}
	deleted := findListEntryWeb(t, engine, "/ticket/deleted", spawned.RecordId)
	if deleted.AgentChatSessionId != "" {
		t.Fatalf("deleted AgentChatSessionId = %q, want empty", deleted.AgentChatSessionId)
	}
	if raw := serve(t, engine, http.MethodGet, "/ticket/deleted", ""); !strings.Contains(raw.Body.String(), `"agentChatSessionId":""`) {
		t.Fatalf("deleted body = %s, want empty agentChatSessionId", raw.Body.String())
	}
	att = attachmentLinkOf(t, engine, spawned.RecordId)
	if att.AgentChatSessionId != "" {
		t.Fatalf("deleted attachment response = %+v, want empty link", att)
	}
	if resp := postID(t, engine, "/ticket/restore", spawned.RecordId); resp.Error {
		t.Fatalf("restore: %+v", resp)
	}
	if got := findListEntryWeb(t, engine, "/ticket/list", spawned.RecordId).AgentChatSessionId; got != "" {
		t.Fatalf("restored AgentChatSessionId = %q, want empty", got)
	}

	closed, closedSession := spawnOneForSession(t, engine, launcher, "@8")
	if resp := postStatus(t, engine, closed.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("closed ticket followed: %+v", resp)
	}
	if resp := postStatus(t, engine, closed.RecordId, ticket.StatusClosed); resp.Error {
		t.Fatalf("closed ticket closed: %+v", resp)
	}
	if got := findListEntryWeb(t, engine, "/ticket/list", closed.RecordId).AgentChatSessionId; got != closedSession {
		t.Fatalf("closed AgentChatSessionId = %q, want %q", got, closedSession)
	}

	remarkTk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, remarkTk.RecordId, ticket.StatusFollowed, "session=ses_web_remark_link"); resp.Error {
		t.Fatalf("followed remark: %+v", resp)
	}
	if got := findListEntryWeb(t, engine, "/ticket/list", remarkTk.RecordId).AgentChatSessionId; got != "ses_web_remark_link" {
		t.Fatalf("remark AgentChatSessionId = %q, want ses_web_remark_link", got)
	}
	if att = attachmentLinkOf(t, engine, remarkTk.RecordId); att.AgentChatSessionId != "ses_web_remark_link" {
		t.Fatalf("remark attachment response = %+v, want link ses_web_remark_link", att)
	}
}

func TestRemoveAgentChatEndpointRefusesLinkedDoneTicketAndSucceedsAfterDelete(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	if resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")); resp.Error {
		t.Fatalf("list chats: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	removeBody := fmt.Sprintf(`{"sessionId":%q}`, sessionId)
	refused := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove", removeBody))
	if !refused.Error || refused.ErrorCode != ticket.ErrCodeAgentChatAttached {
		t.Fatalf("remove linked done chat = %+v, want %s", refused, ticket.ErrCodeAgentChatAttached)
	}
	if resp := postID(t, engine, "/ticket/delete", tk.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}
	ok := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove", removeBody))
	if ok.Error || ok.Data.SessionId != sessionId {
		t.Fatalf("remove detached chat = %+v, want success %s", ok, sessionId)
	}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error || len(list.Data.Chats) != 0 {
		t.Fatalf("chats after remove = %+v, want none", list)
	}
}

func expectLinkChangeSignals(t *testing.T, sub *ticketSubscriber, ticketId string, sessionIds []string) {
	t.Helper()
	timeout := time.After(3 * time.Second)
	event := ""
	data := ""
	sawAttachments := false
	sawChats := false
	for !sawAttachments || !sawChats {
		select {
		case line, ok := <-sub.lines:
			if !ok {
				t.Fatal("SSE stream closed before link change signals")
			}
			switch {
			case strings.HasPrefix(line, "event:"):
				event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			case line == "" && data != "":
				switch event {
				case ticket.EventAgentAttachmentsChanged:
					var payload ticket.AgentAttachmentsChanged
					if err := json.Unmarshal([]byte(data), &payload); err != nil {
						t.Fatalf("decode attachments signal %q: %v", data, err)
					}
					for _, id := range payload.TicketIds {
						if id == ticketId {
							sawAttachments = true
						}
					}
				case ticket.EventAgentChatsChanged:
					var payload ticket.AgentChatsChanged
					if err := json.Unmarshal([]byte(data), &payload); err != nil {
						t.Fatalf("decode chats signal %q: %v", data, err)
					}
					found := 0
					for _, want := range sessionIds {
						for _, id := range payload.SessionIds {
							if id == want {
								found++
								break
							}
						}
					}
					if found == len(sessionIds) {
						sawChats = true
					}
				}
				event = ""
				data = ""
			}
		case <-timeout:
			t.Fatalf("timed out waiting for link signals; attachments=%v chats=%v", sawAttachments, sawChats)
		}
	}
}

func TestTicketEventsEmitLinkChangeSignals(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	srv := newTicketServer(t)

	sub := openTicketEvents(t, srv.URL)
	postExpectOK(t, srv.URL, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"followed","remark":"session=ses_web_replaced"}`, tk.RecordId))
	expectLinkChangeSignals(t, sub, tk.RecordId, []string{sessionId, "ses_web_replaced"})
	sub.close()

	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	sub = openTicketEvents(t, srv.URL)
	postExpectOK(t, srv.URL, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, tk.RecordId))
	expectLinkChangeSignals(t, sub, tk.RecordId, []string{"ses_web_replaced"})
}
