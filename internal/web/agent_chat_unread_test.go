// Seam: web HTTP handlers — POST /ticket/agent-chats/read over the miso gin router with a
// temporary SQLite database, spawn rig and ticket event stream.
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
	"github.com/curtisnewbie/miso/miso"
)

type markAgentChatReadData struct {
	SessionId string `json:"sessionId"`
	Unread    *bool  `json:"unread"`
}

func expectUnreadEvents(t *testing.T, sub *ticketSubscriber, sessionId, ticketId string) {
	t.Helper()
	seenChats := false
	seenAttachments := false
	deadline := time.After(2 * time.Second)
	for !seenChats || !seenAttachments {
		select {
		case line, ok := <-sub.lines:
			if !ok {
				t.Fatal("SSE stream closed before unread events")
			}
			if len(line) < 6 || line[:6] != "event:" {
				continue
			}
			event := strings.TrimSpace(line[6:])
			dataLine, ok := <-sub.lines
			if !ok || len(dataLine) < 5 || dataLine[:5] != "data:" {
				t.Fatalf("malformed SSE event %q followed by %q", line, dataLine)
			}
			payload := dataLine[5:]
			if blank, ok := <-sub.lines; !ok || blank != "" {
				t.Fatalf("malformed SSE frame %q/%q followed by %q", line, dataLine, blank)
			}
			switch event {
			case ticket.EventAgentChatsChanged:
				var got ticket.AgentChatsChanged
				if err := json.Unmarshal([]byte(payload), &got); err != nil {
					t.Fatalf("decode agent-chats-changed %q: %v", payload, err)
				}
				if len(got.SessionIds) != 1 || got.SessionIds[0] != sessionId {
					t.Fatalf("agent-chats-changed sessionIds = %v, want [%s]", got.SessionIds, sessionId)
				}
				seenChats = true
			case ticket.EventAgentAttachmentsChanged:
				var got ticket.AgentAttachmentsChanged
				if err := json.Unmarshal([]byte(payload), &got); err != nil {
					t.Fatalf("decode agent-attachments-changed %q: %v", payload, err)
				}
				if len(got.TicketIds) != 1 || got.TicketIds[0] != ticketId {
					t.Fatalf("agent-attachments-changed ticketIds = %v, want [%s]", got.TicketIds, ticketId)
				}
				seenAttachments = true
			default:
				t.Fatalf("unexpected SSE event %q", event)
			}
		case <-deadline:
			t.Fatalf("timed out waiting for unread events; chats=%v attachments=%v", seenChats, seenAttachments)
		}
	}
}

func TestAgentChatReadEndpointValidationPersistenceAndEvents(t *testing.T) {
	prepare(t)
	engine := newRouter()
	srv := newTicketServer(t)
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	if resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")); resp.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", resp)
	}
	if err := ticket.MarkAgentChatUnread(miso.EmptyRail(), testDB, sessionId); err != nil {
		t.Fatalf("mark unread: %v", err)
	}

	postRead := func(baseURL, body string) miso.GnResp[markAgentChatReadData] {
		t.Helper()
		status, raw := postHTTP(t, baseURL, "/ticket/agent-chats/read", body)
		if status != http.StatusOK {
			t.Fatalf("POST /ticket/agent-chats/read status = %d, body %q, want 200", status, string(raw))
		}
		var resp miso.GnResp[markAgentChatReadData]
		if err := json.Unmarshal(raw, &resp); err != nil {
			t.Fatalf("decode read response %q: %v", string(raw), err)
		}
		return resp
	}

	sub := openTicketEvents(t, srv.URL)
	ok := postRead(srv.URL, fmt.Sprintf(`{"sessionId":%q}`, sessionId))
	if ok.Error {
		t.Fatalf("POST /ticket/agent-chats/read: %+v", ok)
	}
	if ok.Data.SessionId != sessionId || ok.Data.Unread == nil || *ok.Data.Unread {
		t.Fatalf("read data = %+v, want sessionId %s unread false", ok.Data, sessionId)
	}
	expectUnreadEvents(t, sub, sessionId, tk.RecordId)
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	chats := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if chats.Error || len(chats.Data.Chats) != 1 || chats.Data.Chats[0].Unread {
		t.Fatalf("chats after read = %+v, want unread false", chats)
	}
	attachment := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+tk.RecordId, ""))
	if attachment.Error || attachment.Data.AgentAttachment == nil || attachment.Data.AgentAttachment.Unread {
		t.Fatalf("attachment after read = %+v, want unread false", attachment)
	}

	repeat := postRead(srv.URL, fmt.Sprintf(`{"sessionId":%q}`, sessionId))
	if repeat.Error || repeat.Data.Unread == nil || *repeat.Data.Unread {
		t.Fatalf("repeat read = %+v, want success unread false", repeat)
	}
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	for _, body := range []string{`{}`, `{"sessionId":""}`, `{"sessionId":"   "}`} {
		resp := postRead(srv.URL, body)
		if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
			t.Fatalf("read body %s = %+v, want %s", body, resp, ticket.ErrCodeValidationFailed)
		}
	}
	missing := postRead(srv.URL, `{"sessionId":"ses_missing"}`)
	if !missing.Error || missing.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("missing read = %+v, want %s", missing, ticket.ErrCodeAgentChatNotFound)
	}
	assertNoTicketEvent(t, sub, 100*time.Millisecond)
}
