// Seam: web HTTP handlers — POST /ticket/agent-chats/tmux/close and Agent Chat canCloseTmux
// projection through the miso gin router with temporary SQLite and fake tmux/checker.
package web

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type closeAgentChatTmuxData struct {
	SessionId string `json:"sessionId"`
}

func TestCloseAgentChatTmuxEndpointValidatesClosesAndKeepsAttachedChat(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}

	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, sessionId)
	if chat == nil || !chat.Running || !chat.CanCloseTmux {
		t.Fatalf("chat = %+v, want running and canCloseTmux", chat)
	}

	postClose := func(session string) miso.GnResp[closeAgentChatTmuxData] {
		t.Helper()
		return decodeResp[closeAgentChatTmuxData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/close",
			fmt.Sprintf(`{"sessionId":%q}`, session)))
	}
	if resp := postClose("  "); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("blank close = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := postClose("ses_missing"); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("missing close = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}
	launcher.killErr = errors.New("kill failed")
	if resp := postClose(sessionId); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentCloseFailed {
		t.Fatalf("kill failure close = %+v, want %s", resp, spawn.ErrCodeAgentCloseFailed)
	}
	launcher.killErr = nil
	launcher.killCalls = nil

	ok := postClose(sessionId)
	if ok.Error || ok.Data.SessionId != sessionId {
		t.Fatalf("close = %+v, want success sessionId %s", ok, sessionId)
	}
	if !slices.Equal(launcher.killCalls, []string{"@7"}) {
		t.Fatalf("kill calls = %v, want [@7]", launcher.killCalls)
	}

	after := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if after.Error {
		t.Fatalf("GET /ticket/agent-chats after close: %+v", after)
	}
	kept := findAgentChat(after.Data.Chats, sessionId)
	if kept == nil || kept.Running || kept.CanCloseTmux || !slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("chat after close = %+v, want attached, not running, not closable", kept)
	}
	attachment := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+tk.RecordId, ""))
	if attachment.Error || attachment.Data.AgentAttachment == nil || attachment.Data.AgentAttachment.Running {
		t.Fatalf("attachment after close = %+v, want kept and not running", attachment)
	}

	launcher.agentWindows = nil
	if resp := postClose(sessionId); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentNotRunning {
		t.Fatalf("second close = %+v, want %s", resp, spawn.ErrCodeAgentNotRunning)
	}
}
