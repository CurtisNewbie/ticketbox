// Seam: Spawn domain service — Agent Chat list row info against temporary SQLite and a fake
// OpenCode service discovered through HOME's service.json.
package spawn

import (
	"slices"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
)

func TestListAgentChatsIncludesAttachedTicketDetailsInAttachedIdOrderAndEmptyForDetached(t *testing.T) {
	rail, db, _, _, _ := newSessionStatusFixture(t)
	first, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Bravo ticket", Home: "home-b", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create first ticket: %v", err)
	}
	second, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Alpha ticket", Home: "home-a", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create second ticket: %v", err)
	}
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds:      []string{first.RecordId, second.RecordId},
		Agent:          AgentOpencode,
		SessionId:      "ses_details",
		TmuxSession:    "dev",
		TmuxWindowId:   "@7",
		TmuxWindowName: "win-details",
	}); err != nil {
		t.Fatalf("record attachments: %v", err)
	}
	if err := db.Create(&ticket.AgentChat{
		RecordId:  idutil.New(),
		SessionId: "ses_detached_rows",
		Agent:     AgentOpencode,
		CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed detached Agent Chat: %v", err)
	}

	entries, err := ListAgentChats(rail, db, NewChecker())
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, "ses_details")
	if entry == nil {
		t.Fatalf("entries = %+v, missing ses_details", entries)
	}
	if len(entry.AttachedTicketIds) != 2 {
		t.Fatalf("attachedTicketIds = %v, want both tickets", entry.AttachedTicketIds)
	}
	detailsById := map[string]ticket.AgentChatAttachedTicket{
		first.RecordId:  {Id: first.RecordId, Title: "Bravo ticket", Home: "home-b", Status: ticket.StatusReady},
		second.RecordId: {Id: second.RecordId, Title: "Alpha ticket", Home: "home-a", Status: ticket.StatusReady},
	}
	want := make([]ticket.AgentChatAttachedTicket, 0, len(entry.AttachedTicketIds))
	for _, id := range entry.AttachedTicketIds {
		want = append(want, detailsById[id])
	}
	if !slices.Equal(entry.AttachedTickets, want) {
		t.Fatalf("attachedTickets = %+v, want %+v in attachedTicketIds order %v", entry.AttachedTickets, want, entry.AttachedTicketIds)
	}
	detached := findAgentChatEntry(entries, "ses_detached_rows")
	if detached == nil || detached.AttachedTickets == nil || len(detached.AttachedTickets) != 0 {
		t.Fatalf("detached attachedTickets = %#v, want empty non-nil slice", detached)
	}
}

func TestListAgentChatsSessionNamePrefersTrimmedOpencodeTitleOverTmuxWindow(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	tk, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Titled", Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create ticket: %v", err)
	}
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds:      []string{tk.RecordId},
		Agent:          AgentOpencode,
		SessionId:      "ses_title",
		TmuxSession:    "dev",
		TmuxWindowId:   "@7",
		TmuxWindowName: "win-title",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_title", Title: "  Fix Login Bug  ", Directory: "/work"}}
	})
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, "ses_title")
	if entry == nil || entry.SessionName != "Fix Login Bug" {
		t.Fatalf("sessionName = %q, want trimmed opencode title", entry.SessionName)
	}
}

func TestListAgentChatsSessionNameFallsBackToTmuxWindowRemarkWindowThenSessionId(t *testing.T) {
	rail, db, launcher, checker, _ := newSessionStatusFixture(t)
	oldTicket, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Old", Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create old ticket: %v", err)
	}
	newTicket, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "New", Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create new ticket: %v", err)
	}
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{oldTicket.RecordId}, Agent: AgentOpencode, SessionId: "ses_running_pref",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "win-old",
	}); err != nil {
		t.Fatalf("record old attachment: %v", err)
	}
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{newTicket.RecordId}, Agent: AgentOpencode, SessionId: "ses_running_pref",
		TmuxSession: "dev", TmuxWindowId: "@2", TmuxWindowName: "win-new",
	}); err != nil {
		t.Fatalf("record new attachment: %v", err)
	}
	fallbackTicket, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Fallback", Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create fallback ticket: %v", err)
	}
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{fallbackTicket.RecordId}, Agent: AgentOpencode, SessionId: "ses_first_window",
		TmuxSession: "dev", TmuxWindowId: "@3", TmuxWindowName: "win-first",
	}); err != nil {
		t.Fatalf("record fallback attachment: %v", err)
	}
	remarkTicket, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Remark", Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create remark ticket: %v", err)
	}
	if _, err := ticket.Transition(rail, db, remarkTicket.RecordId, ticket.StatusFollowed, "session=ses_remark_name"); err != nil {
		t.Fatalf("followed remark: %v", err)
	}
	if err := db.Create(&ticket.AgentChat{
		RecordId: idutil.New(), SessionId: "ses_named_fallback_id", Agent: AgentOpencode, CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed id fallback Agent Chat: %v", err)
	}
	launcher.processes = []AgentProcess{{
		Pid: 12, Tty: "ttys001", Args: "/fake/bin/opencode --session ses_remark_name --prompt work",
	}}
	launcher.agentWindows = []AgentWindow{
		{Session: "dev", WindowId: "@2", WindowName: "win-new"},
		{Session: "dev", WindowId: "@3", WindowName: "win-first", Dead: true},
		{Session: "dev", WindowId: "@4", WindowName: "remark-window", Panes: []AgentPane{{Pid: 12, Tty: "ttys001"}}},
	}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	cases := map[string]string{
		"ses_running_pref":      "win-new",
		"ses_first_window":      "win-first",
		"ses_remark_name":       "remark-window",
		"ses_named_fallback_id": "ses_named_fallback_id",
	}
	for sessionId, want := range cases {
		entry := findAgentChatEntry(entries, sessionId)
		if entry == nil || entry.SessionName != want {
			t.Fatalf("session %s sessionName = %q, want %q", sessionId, entry.SessionName, want)
		}
	}
}

func TestListAgentChatsTicketSpawnWithoutSpawnStatusKeepsEmptySessionStatus(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	spawnTicket, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Spawn without status", Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create spawn ticket: %v", err)
	}
	const sessionId = "ses_spawn_no_status"
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{spawnTicket.RecordId}, Agent: AgentOpencode, SessionId: sessionId,
		TmuxSession: "dev", TmuxWindowId: "@spawn-missing", TmuxWindowName: "win-missing",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	if _, err := ticket.Transition(rail, db, createSpawnFixtureTicket(t, rail, db, "Remark").RecordId, ticket.StatusFollowed, "session="+sessionId); err != nil {
		t.Fatalf("followed remark: %v", err)
	}
	process := liveOpencodeProcess(sessionId)
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{
		{Session: "dev", WindowId: "@spawn-missing", WindowName: "win-missing", Dead: true},
		{
			Session: "dev", WindowId: "@remark-live", WindowName: "remark-win",
			Panes: []AgentPane{{Pid: process.Pid, Tty: process.Tty}},
		},
	}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work"}}
		f.active = []string{sessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, sessionId)
	if entry == nil {
		t.Fatalf("entries = %+v, missing %s", entries, sessionId)
	}
	if entry.Home != "" || entry.HomeAttached {
		t.Fatalf("entry home = %q homeAttached=%v, want ticket-only", entry.Home, entry.HomeAttached)
	}
	if !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry running=%v canClose=%v, want remark running and closeable", entry.Running, entry.CanCloseTmux)
	}
	if entry.SessionStatus != "" || entry.SessionStatusLabel != "" {
		t.Fatalf("entry status = %q/%q, want empty without spawn status for ticket spawn", entry.SessionStatus, entry.SessionStatusLabel)
	}
}

func TestListAgentChatsSucceedsWhenOpencodeUnavailableWithFallbackSessionName(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	rail, db, _, _ := newAgentSpawnFixture(t)
	tk, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Unavailable", Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create ticket: %v", err)
	}
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_unavailable",
		TmuxSession: "dev", TmuxWindowId: "@5", TmuxWindowName: "win-unavailable",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	entries, err := ListAgentChats(rail, db, NewChecker())
	if err != nil {
		t.Fatalf("ListAgentChats with OpenCode unavailable: %v", err)
	}
	entry := findAgentChatEntry(entries, "ses_unavailable")
	if entry == nil || entry.SessionName != "win-unavailable" {
		t.Fatalf("sessionName = %q, want tmux window fallback", entry.SessionName)
	}
}
