// Seam: Spawn domain service — Agent Attachment checker clears stale Ready attachments against
// temporary SQLite with a fake tmux launcher.
package spawn

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func countSpawnAgentRows(t *testing.T, rail miso.Rail, db *gorm.DB) int {
	t.Helper()
	n, err := dbquery.NewQuery(rail, db).Table(ticket.TableAgentSpawn).Count()
	if err != nil {
		t.Fatalf("count agent spawn rows: %v", err)
	}
	return int(n)
}

func TestCheckerClearsDeadReadyAttachmentKeepsChatLinkAndDeletesOrphanSpawn(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Dead")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	attached, err := ticket.ListAttachedAgents(rail, db)
	if err != nil || len(attached) != 1 {
		t.Fatalf("attached = %+v, err %v", attached, err)
	}
	spawnId := attached[0].RecordId

	attachmentEvents, unsubscribeAttachments := ticket.SubscribeAgentAttachmentChanges()
	t.Cleanup(unsubscribeAttachments)
	ticketEvents, unsubscribeTickets := ticket.SubscribeTicketChanges()
	t.Cleanup(unsubscribeTickets)
	workerEvents, unsubscribeWorkers := ticket.SubscribeWorkerChanges()
	t.Cleanup(unsubscribeWorkers)

	launcher.agentWindows = nil
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if checker.Running(spawnId) {
		t.Fatal("running = true after clearing dead spawn, want false")
	}

	entry := listTicketEntry(t, rail, db, tk.RecordId)
	if entry.AgentAttachment != nil {
		t.Fatalf("agentAttachment = %+v, want nil after dead window", entry.AgentAttachment)
	}
	if entry.AgentChatSessionId != res.SessionId {
		t.Fatalf("agentChatSessionId = %q, want %q", entry.AgentChatSessionId, res.SessionId)
	}
	linkSession, err := ticket.FindAgentChatSessionId(rail, db, tk.RecordId)
	if err != nil || linkSession != res.SessionId {
		t.Fatalf("FindAgentChatSessionId = %q, err %v, want %q", linkSession, err, res.SessionId)
	}
	if _, found, err := ticket.FindAgentSpawn(rail, db, tk.RecordId); err != nil || found {
		t.Fatalf("FindAgentSpawn found = %v, err %v, want no attachment", found, err)
	}
	if got := countSpawnAgentRows(t, rail, db); got != 0 {
		t.Fatalf("agent spawn rows = %d, want 0 orphan deleted", got)
	}

	select {
	case ids := <-attachmentEvents:
		if !slices.Equal(ids, []string{tk.RecordId}) {
			t.Fatalf("agent-attachments-changed ids = %v, want [%s]", ids, tk.RecordId)
		}
	case <-time.After(time.Second):
		t.Fatal("no agent-attachments-changed event after clearing")
	}
	select {
	case <-ticketEvents:
	case <-time.After(time.Second):
		t.Fatal("no tickets-changed event after clearing")
	}
	select {
	case <-workerEvents:
	case <-time.After(time.Second):
		t.Fatal("no workers-changed event after clearing")
	}
}

func TestCheckerKeepsReadyAttachmentWhenWindowLive(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Live")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}

	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}

	entry := listTicketEntry(t, rail, db, tk.RecordId)
	if entry.AgentAttachment == nil {
		t.Fatal("agentAttachment = nil, want attachment kept for live window")
	}
	if _, found, err := ticket.FindAgentSpawn(rail, db, tk.RecordId); err != nil || !found {
		t.Fatalf("FindAgentSpawn found = %v, err %v, want kept attachment", found, err)
	}
	if got := countSpawnAgentRows(t, rail, db); got != 1 {
		t.Fatalf("agent spawn rows = %d, want 1 kept", got)
	}
}

func TestCheckerKeepsReadyAttachmentWhenTmuxListingFails(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "List fail")
	spawnFixture(t, rail, db, launcher, tk.RecordId)
	launcher.listWindowsErr = errors.New("tmux unavailable")

	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}

	entry := listTicketEntry(t, rail, db, tk.RecordId)
	if entry.AgentAttachment == nil {
		t.Fatal("agentAttachment = nil, want attachment kept when tmux listing fails")
	}
	if got := countSpawnAgentRows(t, rail, db); got != 1 {
		t.Fatalf("agent spawn rows = %d, want 1 kept", got)
	}
}

func TestCheckerLeavesFollowedAttachmentUntouchedWhenWindowMissing(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Followed")
	spawnFixture(t, rail, db, launcher, tk.RecordId)
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, ""); err != nil {
		t.Fatalf("transition to followed: %v", err)
	}

	launcher.agentWindows = nil
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}

	entry := listTicketEntry(t, rail, db, tk.RecordId)
	if entry.AgentAttachment == nil {
		t.Fatal("agentAttachment = nil, want Followed attachment untouched")
	}
	if got := countSpawnAgentRows(t, rail, db); got != 1 {
		t.Fatalf("agent spawn rows = %d, want 1 untouched", got)
	}
}

func TestCheckerKeepsReadyAttachmentWhenWindowIsDeadPane(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Dead pane")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName, Dead: true}}

	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}

	entry := listTicketEntry(t, rail, db, tk.RecordId)
	if entry.AgentAttachment == nil {
		t.Fatal("agentAttachment = nil, want attachment kept for listed dead-pane window")
	}
	if got := countSpawnAgentRows(t, rail, db); got != 1 {
		t.Fatalf("agent spawn rows = %d, want 1 kept", got)
	}
}

func TestCheckerKeepsSharedSpawnRowWhileAnotherTicketReferencesIt(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	first := createSpawnFixtureTicket(t, rail, db, "First")
	second := createSpawnFixtureTicket(t, rail, db, "Second")
	spawnFixture(t, rail, db, launcher, first.RecordId, second.RecordId)
	if _, err := ticket.Transition(rail, db, second.RecordId, ticket.StatusFollowed, ""); err != nil {
		t.Fatalf("transition second to followed: %v", err)
	}

	launcher.agentWindows = nil
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}

	if entry := listTicketEntry(t, rail, db, first.RecordId); entry.AgentAttachment != nil {
		t.Fatalf("first agentAttachment = %+v, want nil", entry.AgentAttachment)
	}
	if entry := listTicketEntry(t, rail, db, second.RecordId); entry.AgentAttachment == nil {
		t.Fatal("second agentAttachment = nil, want kept attachment")
	}
	if _, found, err := ticket.FindAgentSpawn(rail, db, second.RecordId); err != nil || !found {
		t.Fatalf("FindAgentSpawn for second found = %v, err %v, want shared spawn kept", found, err)
	}
	if got := countSpawnAgentRows(t, rail, db); got != 1 {
		t.Fatalf("agent spawn rows = %d, want 1 shared row kept", got)
	}
}
