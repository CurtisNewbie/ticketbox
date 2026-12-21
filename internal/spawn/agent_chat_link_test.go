// Seam: Spawn domain service — Spawn batch Agent Chat links, Agents tab linked Done tickets and
// detached removal availability against temporary SQLite with fake launcher and checker.
package spawn

import (
	"slices"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestSpawnLinksEveryBatchTicketAndReplacesPriorLink(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	first := createSpawnFixtureTicket(t, rail, db, "First")
	second := createSpawnFixtureTicket(t, rail, db, "Second")

	res := spawnFixture(t, rail, db, launcher, first.RecordId, second.RecordId)
	for _, id := range []string{first.RecordId, second.RecordId} {
		if got := listTicketEntry(t, rail, db, id).AgentChatSessionId; got != res.SessionId {
			t.Fatalf("ticket %s AgentChatSessionId = %q, want %q", id, got, res.SessionId)
		}
	}

	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusFollowed, ""); err != nil {
		t.Fatalf("transition first followed: %v", err)
	}
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusReady, ""); err != nil {
		t.Fatalf("transition first ready: %v", err)
	}
	if got := listTicketEntry(t, rail, db, first.RecordId).AgentChatSessionId; got != res.SessionId {
		t.Fatalf("first link after clearing attachment = %q, want retained %q", got, res.SessionId)
	}
	launcher.newWindowID = "@8"
	again := spawnFixture(t, rail, db, launcher, first.RecordId)
	if again.SessionId == res.SessionId {
		t.Fatalf("respawn sessionId = %q, want fresh session", again.SessionId)
	}
	if got := listTicketEntry(t, rail, db, first.RecordId).AgentChatSessionId; got != again.SessionId {
		t.Fatalf("first replaced link = %q, want %q", got, again.SessionId)
	}
	if got := listTicketEntry(t, rail, db, second.RecordId).AgentChatSessionId; got != res.SessionId {
		t.Fatalf("second link after first respawn = %q, want unchanged %q", got, res.SessionId)
	}
}

func TestListAgentChatsShowsLinkedDoneTicketsInAttachedIdsWithoutRunningStatus(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	first := createSpawnFixtureTicket(t, rail, db, "First")
	second := createSpawnFixtureTicket(t, rail, db, "Second")
	res := spawnFixture(t, rail, db, launcher, first.RecordId, second.RecordId)

	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/dir-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	for _, id := range []string{first.RecordId, second.RecordId} {
		if _, err := ticket.Transition(rail, db, id, ticket.StatusFollowed, ""); err != nil {
			t.Fatalf("transition %s followed: %v", id, err)
		}
	}
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "done"); err != nil {
		t.Fatalf("transition first done: %v", err)
	}

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats active batch: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	wantBoth := []string{first.RecordId, second.RecordId}
	slices.Sort(wantBoth)
	if entry == nil || !slices.Equal(entry.AttachedTicketIds, wantBoth) {
		t.Fatalf("entry = %+v, want attached to both done and active tickets %v", entry, wantBoth)
	}
	if !entry.Running || entry.SessionStatus != SessionStatusWorking || entry.SessionStatusLabel != "Working" {
		t.Fatalf("entry status = running %v %q/%q, want working from active attachment", entry.Running, entry.SessionStatus, entry.SessionStatusLabel)
	}

	if _, err := ticket.Transition(rail, db, second.RecordId, ticket.StatusDone, "done"); err != nil {
		t.Fatalf("transition second done: %v", err)
	}
	launcher.agentWindows = nil
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check after done: %v", err)
	}
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus after done: %v", err)
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats linked done: %v", err)
	}
	entry = findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !slices.Equal(entry.AttachedTicketIds, wantBoth) {
		t.Fatalf("entry after done = %+v, want attached to linked done tickets %v", entry, wantBoth)
	}
	if entry.Running || entry.CanCloseTmux || entry.SessionStatus != "" || entry.SessionStatusLabel != "" {
		t.Fatalf("entry after done status = %+v, want not running with empty status from active attachments only", entry)
	}
	if _, err := ticket.RemoveAgentChat(rail, db, res.SessionId); spawnErrorCode(err) != ticket.ErrCodeAgentChatAttached {
		t.Fatalf("remove linked done chat err = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatAttached)
	}

	for _, id := range []string{first.RecordId, second.RecordId} {
		if _, err := ticket.Delete(rail, db, id); err != nil {
			t.Fatalf("Delete %s: %v", id, err)
		}
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats detached: %v", err)
	}
	entry = findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.AttachedTicketIds == nil || len(entry.AttachedTicketIds) != 0 {
		t.Fatalf("entry after delete = %+v, want retained detached chat", entry)
	}
	if _, err := ticket.RemoveAgentChat(rail, db, res.SessionId); err != nil {
		t.Fatalf("remove detached chat after delete: %v", err)
	}
}
