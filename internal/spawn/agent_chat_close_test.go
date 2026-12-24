// Seam: Spawn domain service — Close Agent Chat tmux window orchestration against temporary SQLite
// with fake tmux launcher and checker.
package spawn

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func newCloseFixture(t *testing.T) (miso.Rail, *gorm.DB, *fakeTmuxLauncher, *Checker, ticket.Entry, Result) {
	t.Helper()
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Close tmux")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	return rail, db, launcher, NewChecker(), tk, res
}

func TestCloseAgentChatTmuxKillsOnlyAgentWindowAndKeepsAttachedChat(t *testing.T) {
	rail, db, launcher, checker, tk, res := newCloseFixture(t)
	launcher.agentWindows = []AgentWindow{
		{Session: "dev", WindowId: "@7", WindowName: res.WindowName},
		{Session: "dev", WindowId: "@8", WindowName: "other"},
	}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	attached, err := ticket.ListAttachedAgents(rail, db)
	if err != nil || len(attached) != 1 {
		t.Fatalf("attached = %+v, err = %v, want one spawn", attached, err)
	}
	spawnId := attached[0].RecordId

	if err := ticket.MarkAgentChatUnread(rail, db, res.SessionId); err != nil {
		t.Fatalf("mark unread: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || !entry.CanCloseTmux || !entry.Unread {
		t.Fatalf("entry = %+v, want running, closable and unread", entry)
	}
	chatChanges, unsubscribeChat := ticket.SubscribeAgentChatChanges()
	defer unsubscribeChat()
	attachmentChanges, unsubscribeAttachment := ticket.SubscribeAgentAttachmentStateChanges()
	defer unsubscribeAttachment()

	closed, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker)
	if err != nil {
		t.Fatalf("CloseAgentChatTmux: %v", err)
	}
	if closed.SessionId != res.SessionId {
		t.Fatalf("closed session = %q, want %q", closed.SessionId, res.SessionId)
	}
	if !slices.Equal(launcher.killCalls, []string{"@7"}) {
		t.Fatalf("kill calls = %v, want only [@7]", launcher.killCalls)
	}
	if checker.Running(spawnId) {
		t.Fatal("spawn is still running after close")
	}

	after, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats after close: %v", err)
	}
	kept := findAgentChatEntry(after, res.SessionId)
	if kept == nil || kept.Running || kept.CanCloseTmux || !kept.Unread || !slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry after close = %+v, want attached unread, not running, not closable", kept)
	}
	spawn, isAttached, err := ticket.FindAgentSpawn(rail, db, tk.RecordId)
	if err != nil || !isAttached || spawn.SessionId != res.SessionId {
		t.Fatalf("ticket attachment = %+v attached=%v err=%v, want kept", spawn, isAttached, err)
	}
	select {
	case ids := <-chatChanges:
		if !slices.Contains(ids, res.SessionId) {
			t.Fatalf("agent-chats-changed ids = %v, want %s", ids, res.SessionId)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for agent-chats-changed")
	}
	select {
	case ids := <-attachmentChanges:
		if !slices.Contains(ids, tk.RecordId) {
			t.Fatalf("agent-attachments-changed ids = %v, want %s", ids, tk.RecordId)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for agent-attachments-changed")
	}
}

func TestCloseAgentChatTmuxKillsRemarkAgentWindowAndKeepsAttachedChat(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Remark close")
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, "session=ses_remark_close"); err != nil {
		t.Fatalf("followed remark: %v", err)
	}
	launcher.processes = []AgentProcess{{
		Pid: 12, Tty: "ttys001",
		Args: "/fake/bin/opencode --session ses_remark_close --prompt work",
	}}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@9", WindowName: "remark-win",
		Panes: []AgentPane{{Pid: 12, Tty: "ttys001"}},
	}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, "ses_remark_close")
	if entry == nil || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want running and CanCloseTmux", entry)
	}

	if _, err := CloseAgentChatTmux(rail, db, "ses_remark_close", launcher, checker); err != nil {
		t.Fatalf("CloseAgentChatTmux: %v", err)
	}
	if !slices.Equal(launcher.killCalls, []string{"@9"}) {
		t.Fatalf("kill calls = %v, want [@9]", launcher.killCalls)
	}
	after, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats after close: %v", err)
	}
	kept := findAgentChatEntry(after, "ses_remark_close")
	if kept == nil || kept.Running || kept.CanCloseTmux || !slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry after close = %+v, want attached, not running, not closable", kept)
	}
}

func TestCloseAgentChatTmuxRejectsTtyOnlyRemarkAgent(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Remark tty")
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, "session=ses_remark_tty"); err != nil {
		t.Fatalf("followed remark: %v", err)
	}
	launcher.processes = []AgentProcess{{
		Pid: 12, Tty: "ttys001",
		Args: "/fake/bin/opencode --session ses_remark_tty --prompt work",
	}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, "ses_remark_tty")
	if entry == nil || !entry.Running || entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want running without CanCloseTmux", entry)
	}

	_, err = CloseAgentChatTmux(rail, db, "ses_remark_tty", launcher, checker)
	if spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("kill calls = %v, want none", launcher.killCalls)
	}
	after, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats after rejected close: %v", err)
	}
	kept := findAgentChatEntry(after, "ses_remark_tty")
	if kept == nil || !kept.Running || !slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry after rejected close = %+v, want still running and attached", kept)
	}
}

func TestCloseAgentChatTmuxRemovesDetachedChatRow(t *testing.T) {
	rail, db, launcher, checker, tk, res := newCloseFixture(t)
	seedAgentChatRow(t, db, res.SessionId)
	if err := db.Exec("UPDATE ticket SET agent_spawn_id = NULL WHERE record_id = ?", tk.RecordId).Error; err != nil {
		t.Fatalf("detach fixture ticket: %v", err)
	}
	if err := db.Exec("DELETE FROM "+ticket.TableAgentChatTicketLink+" WHERE ticket_id = ?", tk.RecordId).Error; err != nil {
		t.Fatalf("clear fixture ticket link: %v", err)
	}
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}

	if _, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker); err != nil {
		t.Fatalf("CloseAgentChatTmux: %v", err)
	}
	if !slices.Equal(launcher.killCalls, []string{"@7"}) {
		t.Fatalf("kill calls = %v, want [@7]", launcher.killCalls)
	}
	entries, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	for _, entry := range entries {
		if entry.SessionId == res.SessionId {
			t.Fatalf("detached Agent Chat row still exists: %+v", entry)
		}
	}
}

func TestCloseAgentChatTmuxPreservesListingFailureMessageAndCode(t *testing.T) {
	rail, db, launcher, checker, _, res := newCloseFixture(t)
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	launcher.listWindowsErr = errors.New("no server running")

	_, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker)
	if spawnErrorCode(err) != ErrCodeAgentCloseFailed {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentCloseFailed)
	}
	if msg := spawnErrorMessage(t, err); msg != "Failed to list tmux windows: no server running" {
		t.Fatalf("error msg = %q, want %q", msg, "Failed to list tmux windows: no server running")
	}
}

func TestCloseAgentChatTmuxFailureCodesAndStaleWindow(t *testing.T) {
	rail, db, launcher, checker, tk, res := newCloseFixture(t)
	if _, err := CloseAgentChatTmux(rail, db, "  ", launcher, checker); spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
	if _, err := CloseAgentChatTmux(rail, db, "ses_missing", launcher, checker); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("missing error = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
	}

	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	attachedBefore, err := ticket.ListAttachedAgents(rail, db)
	if err != nil || len(attachedBefore) != 1 {
		t.Fatalf("attached = %+v, err = %v, want one spawn", attachedBefore, err)
	}
	spawnId := attachedBefore[0].RecordId
	launcher.agentWindows = nil
	if _, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker); spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("stale window error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("stale kill calls = %v, want none", launcher.killCalls)
	}
	if !checker.Running(spawnId) {
		t.Fatal("stale-window rejection mutated cached running state")
	}
	_ = tk

	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	checker.Check(rail, db, launcher)
	launcher.killErr = errors.New("kill failed")
	if _, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker); spawnErrorCode(err) != ErrCodeAgentCloseFailed {
		t.Fatalf("kill failure = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentCloseFailed)
	}
}
