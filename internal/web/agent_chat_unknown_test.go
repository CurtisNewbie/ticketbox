// Seam: web HTTP handlers — GET /ticket/agent-chats/unknown through the miso gin router with
// temporary SQLite and fake opencode service discovered through HOME's service.json.
package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type unknownAgentChatsData struct {
	Sessions []spawn.UnknownAgentSession `json:"sessions"`
}

func TestUnknownAgentChatsEndpointReturnsEmptyArrayAndListsUnknownSessions(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)

	rawEmpty := serve(t, engine, http.MethodGet, "/ticket/agent-chats/unknown", "")
	if !strings.Contains(rawEmpty.Body.String(), `"sessions":[]`) {
		t.Fatalf("empty unknown sessions body = %s, want sessions empty array", rawEmpty.Body.String())
	}
	empty := decodeResp[unknownAgentChatsData](t, rawEmpty)
	if empty.Error || len(empty.Data.Sessions) != 0 {
		t.Fatalf("empty unknown sessions = %+v, want no sessions", empty)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_web_known_chat", Title: "Known", Directory: "/repo/known"},
			{ID: "ses_web_unknown_work", Title: "  Working session  ", Directory: "/repo/a"},
			{ID: "ses_web_child", HasParent: true, ParentID: "ses_web_unknown_work", Title: "Child", Directory: "/repo/a"},
			{ID: "ses_web_unknown_blank", Title: "   ", Directory: "/repo/b"},
			{ID: "ses_web_known_link", Title: "Known link", Directory: "/repo/link"},
		}
		f.active = []string{"ses_web_unknown_work"}
	})
	seedPagedWebAgentChat(t, "ses_web_known_chat", time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC))
	home := ensureWebHomeOption(t, "ticketbox")
	linkTk, err := ticket.Create(miso.EmptyRail(), testDB, ticket.CreateParam{
		Title: "Linked", Home: home, Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create linked ticket: %v", err)
	}
	if _, err := ticket.Transition(miso.EmptyRail(), testDB, linkTk.RecordId, ticket.StatusFollowed, "session=ses_web_known_link"); err != nil {
		t.Fatalf("follow linked ticket: %v", err)
	}

	resp := decodeResp[unknownAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/unknown", ""))
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/unknown: %+v", resp)
	}
	want := []spawn.UnknownAgentSession{
		{SessionId: "ses_web_unknown_work", Title: "Working session", Directory: "/repo/a", Status: "working", StatusLabel: "Working"},
		{SessionId: "ses_web_unknown_blank", Title: "ses_web_unknown_blank", Directory: "/repo/b", Status: "idle", StatusLabel: "Idle"},
	}
	if len(resp.Data.Sessions) != len(want) {
		t.Fatalf("sessions = %+v, want %+v", resp.Data.Sessions, want)
	}
	for i := range want {
		if resp.Data.Sessions[i] != want[i] {
			t.Fatalf("session %d = %+v, want %+v", i, resp.Data.Sessions[i], want[i])
		}
	}
}

func TestUnknownAgentChatsEndpointFailureCodesPropagate(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})

	t.Run("missing service file", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/unknown", ""))
		if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
			t.Fatalf("response = %+v, want %q", resp, spawn.ErrCodeAgentServiceUnavailable)
		}
	})

	t.Run("session list request failure", func(t *testing.T) {
		oc := newWebFakeOpenCode(t)
		installWebServiceFile(t, oc)
		oc.set(func(f *webFakeOpenCode) { f.sessionsStatus = http.StatusInternalServerError })
		resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/unknown", ""))
		if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
			t.Fatalf("response = %+v, want %q", resp, spawn.ErrCodeAgentServiceUnavailable)
		}
	})

	t.Run("database read failure", func(t *testing.T) {
		oc := newWebFakeOpenCode(t)
		installWebServiceFile(t, oc)
		oc.set(func(f *webFakeOpenCode) {
			f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_unknown_db", Title: "Unknown", Directory: "/repo"}}
		})
		hidden := ticket.TableAgentChat + "_hidden"
		if err := testDB.Exec("DROP TABLE IF EXISTS " + hidden).Error; err != nil {
			t.Fatalf("drop stale hidden table: %v", err)
		}
		if err := testDB.Exec("ALTER TABLE " + ticket.TableAgentChat + " RENAME TO " + hidden).Error; err != nil {
			t.Fatalf("rename agent_chat: %v", err)
		}
		t.Cleanup(func() {
			_ = testDB.Exec("ALTER TABLE " + hidden + " RENAME TO " + ticket.TableAgentChat).Error
		})
		resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/unknown", ""))
		if !resp.Error || resp.ErrorCode != spawn.ErrCodeFailed {
			t.Fatalf("response = %+v, want %q", resp, spawn.ErrCodeFailed)
		}
	})
}
