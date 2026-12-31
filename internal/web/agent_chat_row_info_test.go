// Seam: web HTTP handlers — GET /ticket/agent-chats row info fields through the miso gin router
// with temporary SQLite.
package web

import (
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
)

func TestAgentChatsEndpointCarriesSessionNameAndAttachedTickets(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	t.Setenv("HOME", t.TempDir())
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}

	created := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create",
		`{"title":"Remark Row Title","home":"ticketbox","description":"d","status":"ready"}`))
	if created.Error {
		t.Fatalf("create ticket: %+v", created)
	}
	if resp := postStatusRemark(t, engine, created.Data.RecordId, ticket.StatusFollowed, "session=ses_row_remark"); resp.Error {
		t.Fatalf("followed remark: %+v", resp)
	}
	if err := testDB.Create(&ticket.AgentChat{
		RecordId:  idutil.New(),
		SessionId: "ses_row_detached",
		Agent:     "opencode",
		CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed detached Agent Chat: %v", err)
	}

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")
	body := raw.Body.String()
	if !strings.Contains(body, `"attachedTickets":[]`) {
		t.Fatalf("body = %s, want empty attachedTickets array for detached row", body)
	}
	resp := decodeResp[listAgentChatsData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", resp)
	}
	remark := findAgentChat(resp.Data.Chats, "ses_row_remark")
	if remark == nil {
		t.Fatalf("chats = %+v, missing ses_row_remark", resp.Data.Chats)
	}
	if remark.SessionName != "ses_row_remark" {
		t.Fatalf("sessionName = %q, want session id fallback", remark.SessionName)
	}
	if len(remark.AttachedTickets) != 1 || remark.AttachedTickets[0] != (ticket.AgentChatAttachedTicket{
		Id: created.Data.RecordId, Title: "Remark Row Title", Home: "ticketbox", Status: ticket.StatusFollowed,
	}) {
		t.Fatalf("attachedTickets = %+v, want ticket details", remark.AttachedTickets)
	}
	detached := findAgentChat(resp.Data.Chats, "ses_row_detached")
	if detached == nil || detached.SessionName != "ses_row_detached" || detached.AttachedTickets == nil ||
		len(detached.AttachedTickets) != 0 {
		t.Fatalf("detached chat = %+v, want session id name and empty attachedTickets", detached)
	}
}

func TestAgentChatsEndpointsUseStoredTitleWithoutChangingJSONShape(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	t.Setenv("HOME", t.TempDir())
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	const sessionId = "ses_row_stored_title"
	if err := testDB.Create(&ticket.AgentChat{
		RecordId:       idutil.New(),
		SessionId:      sessionId,
		Agent:          "opencode",
		SessionTitle:   "Stored Title",
		TmuxWindowName: "win-stored",
		CreatedAt:      atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed stored-title Agent Chat: %v", err)
	}

	for _, path := range []string{"/ticket/agent-chats", "/ticket/agent-chats/entry?sessionId=" + sessionId} {
		raw := serve(t, engine, http.MethodGet, path, "")
		body := raw.Body.String()
		for _, forbidden := range []string{`"sessionTitle"`, `"storedSessionTitle"`, `"session_title"`} {
			if strings.Contains(body, forbidden) {
				t.Fatalf("%s body = %s, must keep Agent Chat JSON shape without %s", path, body, forbidden)
			}
		}
		if path == "/ticket/agent-chats" {
			resp := decodeResp[listAgentChatsData](t, raw)
			if resp.Error {
				t.Fatalf("GET %s: %+v", path, resp)
			}
			chat := findAgentChat(resp.Data.Chats, sessionId)
			if chat == nil || chat.SessionName != "Stored Title" {
				t.Fatalf("list chat = %+v, want stored title over tmux window", chat)
			}
			continue
		}
		resp := decodeResp[getAgentChatEntryData](t, raw)
		if resp.Error {
			t.Fatalf("GET %s: %+v", path, resp)
		}
		if resp.Data.Chat.SessionName != "Stored Title" {
			t.Fatalf("entry sessionName = %q, want stored title", resp.Data.Chat.SessionName)
		}
	}
}
