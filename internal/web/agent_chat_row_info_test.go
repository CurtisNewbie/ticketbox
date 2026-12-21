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
		Id: created.Data.RecordId, Title: "Remark Row Title", Home: "ticketbox",
	}) {
		t.Fatalf("attachedTickets = %+v, want ticket details", remark.AttachedTickets)
	}
	detached := findAgentChat(resp.Data.Chats, "ses_row_detached")
	if detached == nil || detached.SessionName != "ses_row_detached" || detached.AttachedTickets == nil ||
		len(detached.AttachedTickets) != 0 {
		t.Fatalf("detached chat = %+v, want session id name and empty attachedTickets", detached)
	}
}
