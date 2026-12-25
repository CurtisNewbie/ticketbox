// Seam: Spawn domain service — linked cleared-attachment Agent Chats derive running state,
// session status and Close Tmux targets from live opencode processes against temporary SQLite
// with the fake tmux launcher and fake opencode service.
package spawn

import (
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func newLinkedClearedChatFixture(t *testing.T, target string) (miso.Rail, *gorm.DB, *fakeTmuxLauncher, *Checker, *fakeOpenCode, ticket.Entry, Result) {
	t.Helper()
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Linked cleared")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	switch target {
	case ticket.StatusDone:
		if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, ""); err != nil {
			t.Fatalf("transition followed: %v", err)
		}
		if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusDone, ""); err != nil {
			t.Fatalf("transition done: %v", err)
		}
	case ticket.StatusReady:
		if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, ""); err != nil {
			t.Fatalf("transition followed: %v", err)
		}
		if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusReady, ""); err != nil {
			t.Fatalf("transition ready: %v", err)
		}
	case ticket.StatusClosed:
		if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusClosed, ""); err != nil {
			t.Fatalf("transition closed: %v", err)
		}
	default:
		t.Fatalf("unsupported target status %q", target)
	}
	return rail, db, launcher, checker, oc, tk, res
}

func liveOpencodeProcess(sessionId string) AgentProcess {
	return AgentProcess{
		Pid: 900, Ppid: 1, Tty: "ttys101",
		Args: "/fake/bin/opencode --session " + sessionId + " --prompt work",
	}
}

func TestListAgentChatsShowsLinkedDoneChatWorkingFromLiveTtyProcess(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !slices.Equal(entry.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry = %+v, want linked to done ticket %s", entry, tk.RecordId)
	}
	if !entry.Running || entry.SessionStatus != SessionStatusWorking || entry.SessionStatusLabel != "Working" {
		t.Fatalf("entry status = running %v %q/%q, want running working/Working", entry.Running, entry.SessionStatus, entry.SessionStatusLabel)
	}
	if entry.CanCloseTmux {
		t.Fatalf("entry CanCloseTmux = true, want false for tty-only process")
	}
	if entry.Unread {
		t.Fatalf("entry unread = true, want false after working transition")
	}
}

func TestListAgentChatsSetsCanCloseTmuxForLinkedDoneChatWithResolvedTmuxWindow(t *testing.T) {
	rail, db, launcher, checker, oc, _, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	process := liveOpencodeProcess(res.SessionId)
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@linked", WindowName: "linked-win",
		Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want running and CanCloseTmux from resolved tmux window", entry)
	}
}

func TestListAgentChatsLinkedClearedIdleChatReportsIdleLabelAndCanCloseTmux(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	process := liveOpencodeProcess(res.SessionId)
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@linked", WindowName: "linked-win",
		Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || entry.SessionStatus != SessionStatusIdle || entry.SessionStatusLabel != "Idle" {
		t.Fatalf("entry = %+v, want running idle with Idle label", entry)
	}
	if !entry.CanCloseTmux {
		t.Fatalf("entry CanCloseTmux = false, want true from live resolved tmux window")
	}
	if !slices.Equal(entry.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry attachedTicketIds = %v, want [%s]", entry.AttachedTicketIds, tk.RecordId)
	}
}

func TestCloseAgentChatTmuxClosesIdleLinkedClearedChatWithLiveWindowAndKeepsRow(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	process := liveOpencodeProcess(res.SessionId)
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{
		{
			Session: "dev", WindowId: "@linked", WindowName: "linked-win",
			Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
		},
		{Session: "dev", WindowId: "@other", WindowName: "other"},
	}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || entry.SessionStatus != SessionStatusIdle || entry.SessionStatusLabel != "Idle" || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want running idle with Idle label and CanCloseTmux from live resolved window", entry)
	}

	closed, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker)
	if err != nil {
		t.Fatalf("CloseAgentChatTmux: %v", err)
	}
	if closed.SessionId != res.SessionId {
		t.Fatalf("closed session = %q, want %q", closed.SessionId, res.SessionId)
	}
	if !slices.Equal(launcher.killCalls, []string{"@linked"}) {
		t.Fatalf("kill calls = %v, want only [@linked]", launcher.killCalls)
	}
	after, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats after close: %v", err)
	}
	kept := findAgentChatEntry(after, res.SessionId)
	if kept == nil || kept.Running || kept.CanCloseTmux || kept.SessionStatus != "" || kept.SessionStatusLabel != "" ||
		!slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry after close = %+v, want kept linked row, not running, not closable", kept)
	}
	if _, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker); spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("second close error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
	if !slices.Equal(launcher.killCalls, []string{"@linked"}) {
		t.Fatalf("kill calls after rejected second close = %v, want only [@linked]", launcher.killCalls)
	}
}

func TestListAgentChatsAndCloseNotRunningLinkedClearedChatWithoutLiveWindow(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.Running || entry.CanCloseTmux || entry.SessionStatus != "" || entry.SessionStatusLabel != "" {
		t.Fatalf("entry = %+v, want not running, not closable, empty status", entry)
	}
	if _, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker); spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("close error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("kill calls = %v, want none", launcher.killCalls)
	}
	after, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats after rejected close: %v", err)
	}
	kept := findAgentChatEntry(after, res.SessionId)
	if kept == nil || kept.Running || kept.CanCloseTmux || !slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry after rejected close = %+v, want kept linked row not running not closable", kept)
	}
}

func TestListAgentChatsLinkedClearedRunningStatusAndNonRunningStates(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(launcher *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string)
		wantRun    bool
		wantClose  bool
		wantStatus string
		wantLabel  string
	}{
		{
			name: "waiting",
			setup: func(_ *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
					f.formItems["/work-linked"] = []string{sessionId}
				})
			},
			wantRun: true, wantStatus: SessionStatusWaiting, wantLabel: "Waiting",
		},
		{
			name: "error",
			setup: func(_ *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Outcome: "failed", Directory: "/work-linked"}}
				})
			},
			wantRun: true, wantStatus: SessionStatusError, wantLabel: "Error",
		},
		{
			name: "idle",
			setup: func(_ *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
				})
			},
		},
		{
			name: "idle with live matched window",
			setup: func(launcher *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				process := liveOpencodeProcess(sessionId)
				launcher.processes = []AgentProcess{process}
				launcher.agentWindows = []AgentWindow{{
					Session: "dev", WindowId: "@linked", WindowName: "linked-win",
					Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
				}}
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
				})
			},
			wantRun: true, wantClose: true, wantStatus: SessionStatusIdle, wantLabel: "Idle",
		},
		{
			name: "idle with dead process",
			setup: func(launcher *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				launcher.processes = nil
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
				})
			},
		},
		{
			name: "unknown session absent from list",
			setup: func(_ *fakeTmuxLauncher, oc *fakeOpenCode, _ string) {
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: "ses_absent", Directory: "/work-linked"}}
				})
			},
		},
		{
			name: "opencode api failure",
			setup: func(_ *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
					f.infoStatus = http.StatusInternalServerError
				})
			},
		},
		{
			name: "dead process",
			setup: func(launcher *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				launcher.processes = nil
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
					f.active = []string{sessionId}
				})
			},
		},
		{
			name: "process list failure",
			setup: func(launcher *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				launcher.listProcessesErr = errors.New("ps failed")
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
					f.active = []string{sessionId}
				})
			},
		},
		{
			name: "idle with dead matched pane",
			setup: func(launcher *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				process := liveOpencodeProcess(sessionId)
				launcher.agentWindows = []AgentWindow{{
					Session: "dev", WindowId: "@linked", WindowName: "linked-win", Dead: true,
					Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
				}}
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
				})
			},
		},
		{
			name: "working with dead matched pane",
			setup: func(launcher *fakeTmuxLauncher, oc *fakeOpenCode, sessionId string) {
				process := liveOpencodeProcess(sessionId)
				launcher.agentWindows = []AgentWindow{{
					Session: "dev", WindowId: "@linked", WindowName: "linked-win", Dead: true,
					Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
				}}
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
					f.active = []string{sessionId}
				})
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, checker, oc, _, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
			launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
			c.setup(launcher, oc, res.SessionId)
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check: %v", err)
			}
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("CheckSessionStatus: %v", err)
			}
			entries, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			entry := findAgentChatEntry(entries, res.SessionId)
			if entry == nil {
				t.Fatalf("entry missing for %s", res.SessionId)
			}
			if entry.Running != c.wantRun || entry.SessionStatus != c.wantStatus || entry.SessionStatusLabel != c.wantLabel {
				t.Fatalf("entry status = running %v %q/%q, want running %v %q/%q", entry.Running, entry.SessionStatus, entry.SessionStatusLabel, c.wantRun, c.wantStatus, c.wantLabel)
			}
			if entry.CanCloseTmux != c.wantClose {
				t.Fatalf("entry CanCloseTmux = %v, want %v", entry.CanCloseTmux, c.wantClose)
			}
		})
	}
}

func TestCheckerLeavesLinkedClearedChatUnreadUnchangedOnStatusTransitions(t *testing.T) {
	rail, db, launcher, checker, oc, _, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	process := liveOpencodeProcess(res.SessionId)
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@linked", WindowName: "linked-win",
		Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	if _, err := ListAgentChats(rail, db, checker); err != nil {
		t.Fatalf("ListAgentChats initial: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus working: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats working: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.SessionStatus != SessionStatusWorking || entry.Unread {
		t.Fatalf("entry after working = %+v, want working unread false", entry)
	}
	if err := ticket.MarkAgentChatUnread(rail, db, res.SessionId); err != nil {
		t.Fatalf("MarkAgentChatUnread: %v", err)
	}

	oc.set(func(f *fakeOpenCode) { f.active = nil; f.sessions[0].Outcome = "failed" })
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus error: %v", err)
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats error: %v", err)
	}
	entry = findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.SessionStatus != SessionStatusError || !entry.Unread {
		t.Fatalf("entry after error = %+v, want error with unread true unchanged", entry)
	}
	if _, err := ticket.MarkAgentChatRead(rail, db, res.SessionId); err != nil {
		t.Fatalf("MarkAgentChatRead: %v", err)
	}

	oc.set(func(f *fakeOpenCode) {
		f.sessions[0].Outcome = ""
		f.formItems["/work-linked"] = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus waiting: %v", err)
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats waiting: %v", err)
	}
	entry = findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.SessionStatus != SessionStatusWaiting || entry.SessionStatusLabel != "Waiting" || entry.Unread {
		t.Fatalf("entry after waiting = %+v, want waiting and unread false", entry)
	}
	oc.set(func(f *fakeOpenCode) { f.formItems["/work-linked"] = nil })
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus idle: %v", err)
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats idle: %v", err)
	}
	entry = findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || entry.SessionStatus != SessionStatusIdle || entry.SessionStatusLabel != "Idle" || entry.Unread {
		t.Fatalf("entry after idle = %+v, want running idle and unread false", entry)
	}
}

func TestListAgentChatsKeepsDetachedChatNotRunningWhileProcessAlive(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	if _, err := ListAgentChats(rail, db, checker); err != nil {
		t.Fatalf("ListAgentChats initial: %v", err)
	}
	if _, err := ticket.Delete(rail, db, tk.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.Running || entry.SessionStatus != "" || entry.SessionStatusLabel != "" || entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want detached not running with empty status", entry)
	}
}

func TestListAgentChatsPagedKeepsLinkedClearedRunningStatusHomeFilterAndPaging(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	process := liveOpencodeProcess(res.SessionId)
	launcher.processes = []AgentProcess{process}
	seedPagingAgentChat(t, db, "ses_detached_paged", time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC))
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	filtered, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10, Home: "  TICKETBOX  "})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged home: %v", err)
	}
	if filtered.Total != 1 || len(filtered.Chats) != 1 {
		t.Fatalf("filtered result = total %d chats %+v, want linked chat only", filtered.Total, filtered.Chats)
	}
	entry := filtered.Chats[0]
	if entry.SessionId != res.SessionId || !entry.Running || entry.SessionStatus != SessionStatusWorking ||
		entry.SessionStatusLabel != "Working" || !slices.Equal(entry.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("filtered entry = %+v, want linked running working entry", entry)
	}

	first, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 1})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged page 1: %v", err)
	}
	if first.Total != 2 || len(first.Chats) != 1 || first.Chats[0].SessionId != res.SessionId {
		t.Fatalf("page 1 = total %d chats %+v, want linked working chat first", first.Total, first.Chats)
	}
	if !first.Chats[0].Running || first.Chats[0].SessionStatus != SessionStatusWorking || first.Chats[0].SessionStatusLabel != "Working" {
		t.Fatalf("page 1 entry = %+v, want running working status preserved", first.Chats[0])
	}
	second, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 2, Size: 1})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged page 2: %v", err)
	}
	if second.Total != 2 || len(second.Chats) != 1 || second.Chats[0].SessionId != "ses_detached_paged" {
		t.Fatalf("page 2 = total %d chats %+v, want detached chat second", second.Total, second.Chats)
	}
}

func TestLinkedClearedChatTmuxWindowListFailureKeepsRunningWithoutCloseTarget(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
	launcher.listWindowsErr = errors.New("tmux list failed")
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || entry.SessionStatus != SessionStatusWorking || entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want running working without canCloseTmux", entry)
	}
	_, err = CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker)
	if spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("close error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("kill calls = %v, want none", launcher.killCalls)
	}
	after, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats after rejected close: %v", err)
	}
	kept := findAgentChatEntry(after, res.SessionId)
	if kept == nil || !kept.Running || !slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry after rejected close = %+v, want still running and linked", kept)
	}
}

func TestLinkedClearedChatPendingInputFailureDegradesToWorkingOrNotRunning(t *testing.T) {
	cases := []struct {
		name       string
		active     bool
		permission bool
		wantRun    bool
		wantStatus string
		wantLabel  string
	}{
		{name: "form failure while active", active: true, wantRun: true, wantStatus: SessionStatusWorking, wantLabel: "Working"},
		{name: "permission failure while active", active: true, permission: true, wantRun: true, wantStatus: SessionStatusWorking, wantLabel: "Working"},
		{name: "form failure while idle", wantStatus: ""},
		{name: "permission failure while idle", permission: true, wantStatus: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, checker, oc, _, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
			launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check: %v", err)
			}
			oc.set(func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
				if c.active {
					f.active = []string{res.SessionId}
				}
				if c.permission {
					f.permissionStatus["/work-linked"] = http.StatusInternalServerError
				} else {
					f.formStatus["/work-linked"] = http.StatusInternalServerError
				}
			})
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("CheckSessionStatus: %v", err)
			}
			entries, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			entry := findAgentChatEntry(entries, res.SessionId)
			if entry == nil || entry.Running != c.wantRun || entry.SessionStatus != c.wantStatus || entry.SessionStatusLabel != c.wantLabel {
				t.Fatalf("entry = %+v, want running %v %q/%q", entry, c.wantRun, c.wantStatus, c.wantLabel)
			}
			if entry.Running && entry.CanCloseTmux {
				t.Fatalf("entry CanCloseTmux = true for tty-only process")
			}
		})
	}
}

func TestCloseAgentChatTmuxClosesLinkedClearedChatWithLiveWindowAcrossStatuses(t *testing.T) {
	cases := []struct {
		name        string
		setup       func(f *fakeOpenCode, sessionId string)
		wantRunning bool
	}{
		{
			name: "idle closes",
			setup: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
			},
			wantRunning: true,
		},
		{
			name: "working closes",
			setup: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
				f.active = []string{sessionId}
			},
			wantRunning: true,
		},
		{
			name: "waiting closes",
			setup: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
				f.formItems["/work-linked"] = []string{sessionId}
			},
			wantRunning: true,
		},
		{
			name: "error closes",
			setup: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Outcome: "failed", Directory: "/work-linked"}}
			},
			wantRunning: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
			process := liveOpencodeProcess(res.SessionId)
			launcher.processes = []AgentProcess{process}
			launcher.agentWindows = []AgentWindow{{
				Session: "dev", WindowId: "@linked", WindowName: "linked-win",
				Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
			}}
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check: %v", err)
			}
			oc.set(func(f *fakeOpenCode) { c.setup(f, res.SessionId) })
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("CheckSessionStatus: %v", err)
			}
			entries, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			entry := findAgentChatEntry(entries, res.SessionId)
			if entry == nil || entry.Running != c.wantRunning || !entry.CanCloseTmux {
				t.Fatalf("entry = %+v, want running %v and canClose true", entry, c.wantRunning)
			}
			if _, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker); err != nil {
				t.Fatalf("CloseAgentChatTmux: %v", err)
			}
			if !slices.Equal(launcher.killCalls, []string{"@linked"}) {
				t.Fatalf("kill calls = %v, want [@linked]", launcher.killCalls)
			}
			after, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats after close: %v", err)
			}
			kept := findAgentChatEntry(after, res.SessionId)
			if kept == nil || kept.Running || kept.CanCloseTmux || kept.SessionStatus != "" || kept.SessionStatusLabel != "" ||
				!slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
				t.Fatalf("entry after close = %+v, want kept linked row, not running, not closable", kept)
			}
		})
	}
}

func TestCloseAgentChatTmuxClosesLinkedClearedChatResolvedWindowAndKeepsRow(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	process := liveOpencodeProcess(res.SessionId)
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{
		{
			Session: "dev", WindowId: "@linked", WindowName: "linked-win",
			Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
		},
		{Session: "dev", WindowId: "@other", WindowName: "other"},
	}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want running and closable", entry)
	}

	chatChanges, unsubscribeChat := ticket.SubscribeAgentChatChanges()
	defer unsubscribeChat()
	attachmentChanges, unsubscribeAttachments := ticket.SubscribeAgentAttachmentStateChanges()
	defer unsubscribeAttachments()

	closed, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker)
	if err != nil {
		t.Fatalf("CloseAgentChatTmux: %v", err)
	}
	if closed.SessionId != res.SessionId {
		t.Fatalf("closed session = %q, want %q", closed.SessionId, res.SessionId)
	}
	if !slices.Equal(launcher.killCalls, []string{"@linked"}) {
		t.Fatalf("kill calls = %v, want only [@linked]", launcher.killCalls)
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

	after, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats after close: %v", err)
	}
	kept := findAgentChatEntry(after, res.SessionId)
	if kept == nil || kept.Running || kept.CanCloseTmux || kept.SessionStatus != "" || kept.SessionStatusLabel != "" || !slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry after close = %+v, want kept linked row, not running, empty status", kept)
	}
	if _, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker); spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("second close error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
	if !slices.Equal(launcher.killCalls, []string{"@linked"}) {
		t.Fatalf("kill calls after rejected second close = %v, want only [@linked]", launcher.killCalls)
	}
	if _, err := ticket.RemoveAgentChat(rail, db, res.SessionId); spawnErrorCode(err) != ticket.ErrCodeAgentChatAttached {
		t.Fatalf("remove linked chat error = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatAttached)
	}
}

func TestCloseAgentChatTmuxRejectsLinkedClearedTtyOnlyProcess(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	if _, err := ListAgentChats(rail, db, checker); err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	_, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker)
	if spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("close error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("kill calls = %v, want none", launcher.killCalls)
	}
	after, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats after rejected close: %v", err)
	}
	kept := findAgentChatEntry(after, res.SessionId)
	if kept == nil || !kept.Running || !slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry after rejected close = %+v, want still running and linked", kept)
	}
}

func TestGetAgentChatAndSummaryCountLinkedClearedChatRunningWithoutAttachment(t *testing.T) {
	rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entry, err := GetAgentChatEntry(rail, db, checker, res.SessionId)
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if !entry.Running || entry.SessionStatus != SessionStatusWorking || entry.SessionStatusLabel != "Working" {
		t.Fatalf("entry = %+v, want running working/Working", entry)
	}
	summary, err := checker.Summarize(rail, db)
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	if summary.Attached != 1 {
		t.Fatalf("summary attached = %d, want 1 for linked cleared chat", summary.Attached)
	}
	wantStates := []AgentSummaryState{
		{Value: "waiting", Label: "Waiting", Count: 0},
		{Value: "working", Label: "Working", Count: 1},
		{Value: "idle", Label: "Idle", Count: 0},
		{Value: "error", Label: "Error", Count: 0},
	}
	if !reflect.DeepEqual(summary.States, wantStates) {
		t.Fatalf("summary states = %+v, want %+v", summary.States, wantStates)
	}
	list, err := ListTickets(rail, db, ticket.ListParam{Size: ticket.MaxSize}, false, checker)
	if err != nil {
		t.Fatalf("ListTickets: %v", err)
	}
	ticketEntry := findEntryById(list.Tickets, tk.RecordId)
	if ticketEntry == nil || ticketEntry.AgentAttachment != nil {
		t.Fatalf("ticket list entry = %+v, want cleared agent attachment", ticketEntry)
	}
	view, err := GetTicket(rail, db, tk.RecordId, checker)
	if err != nil {
		t.Fatalf("GetTicket: %v", err)
	}
	if view.AgentAttachment != nil {
		t.Fatalf("ticket view attachment = %+v, want nil", view.AgentAttachment)
	}
}

func createLinkedClearedChatInBox(t *testing.T, rail miso.Rail, db *gorm.DB, launcher *fakeTmuxLauncher, target string) (ticket.Entry, Result) {
	t.Helper()
	tk := createSpawnFixtureTicket(t, rail, db, "Linked "+target)
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	switch target {
	case ticket.StatusDone, ticket.StatusReady:
		if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, ""); err != nil {
			t.Fatalf("transition followed: %v", err)
		}
		if _, err := ticket.Transition(rail, db, tk.RecordId, target, ""); err != nil {
			t.Fatalf("transition %s: %v", target, err)
		}
	case ticket.StatusClosed:
		if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusClosed, ""); err != nil {
			t.Fatalf("transition closed: %v", err)
		}
	default:
		t.Fatalf("unsupported target status %q", target)
	}
	return tk, res
}

func TestSummaryCountsLinkedClearedChatsByAgentRunningRule(t *testing.T) {
	allZero := []AgentSummaryState{
		{Value: SessionStatusWaiting, Label: "Waiting", Count: 0},
		{Value: SessionStatusWorking, Label: "Working", Count: 0},
		{Value: SessionStatusIdle, Label: "Idle", Count: 0},
		{Value: SessionStatusError, Label: "Error", Count: 0},
	}
	cases := []struct {
		name       string
		target     string
		process    bool
		window     bool
		openCode   func(*fakeOpenCode, string)
		wantCount  int
		wantStatus string
	}{
		{
			name:    "working done",
			target:  ticket.StatusDone,
			process: true,
			openCode: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
				f.active = []string{sessionId}
			},
			wantCount:  1,
			wantStatus: SessionStatusWorking,
		},
		{
			name:    "waiting ready",
			target:  ticket.StatusReady,
			process: true,
			openCode: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
				f.formItems["/work-linked"] = []string{sessionId}
			},
			wantCount:  1,
			wantStatus: SessionStatusWaiting,
		},
		{
			name:    "error closed",
			target:  ticket.StatusClosed,
			process: true,
			openCode: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Outcome: "failed", Directory: "/work-linked"}}
			},
			wantCount:  1,
			wantStatus: SessionStatusError,
		},
		{
			name:    "idle with live tmux window",
			target:  ticket.StatusDone,
			process: true,
			window:  true,
			openCode: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
			},
			wantCount:  1,
			wantStatus: SessionStatusIdle,
		},
		{
			name:    "idle without tmux window",
			target:  ticket.StatusDone,
			process: true,
			openCode: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
			},
		},
		{
			name:   "not running",
			target: ticket.StatusDone,
			openCode: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "/work-linked"}}
			},
		},
		{
			name:    "unknown status",
			target:  ticket.StatusDone,
			process: true,
			openCode: func(f *fakeOpenCode, sessionId string) {
				f.sessions = []fakeOpenCodeSession{}
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, checker, oc := newSessionStatusFixture(t)
			if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
				t.Fatalf("create home option: %v", err)
			}
			_, res := createLinkedClearedChatInBox(t, rail, db, launcher, c.target)
			process := liveOpencodeProcess(res.SessionId)
			if c.process {
				launcher.processes = []AgentProcess{process}
			}
			if c.window {
				launcher.agentWindows = []AgentWindow{{
					Session: "dev", WindowId: "@linked", WindowName: "linked-win",
					Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
				}}
			}
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check: %v", err)
			}
			oc.set(func(f *fakeOpenCode) { c.openCode(f, res.SessionId) })
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("CheckSessionStatus: %v", err)
			}
			summary, err := checker.Summarize(rail, db)
			if err != nil {
				t.Fatalf("Summarize: %v", err)
			}
			if summary.Attached != c.wantCount {
				t.Fatalf("summary attached = %d, want %d", summary.Attached, c.wantCount)
			}
			wantStates := append([]AgentSummaryState(nil), allZero...)
			if c.wantStatus != "" {
				for i := range wantStates {
					if wantStates[i].Value == c.wantStatus {
						wantStates[i].Count = c.wantCount
					}
				}
			}
			if !reflect.DeepEqual(summary.States, wantStates) {
				t.Fatalf("summary states = %+v, want %+v", summary.States, wantStates)
			}
			sum := 0
			for _, state := range summary.States {
				sum += state.Count
			}
			if sum != summary.Attached {
				t.Fatalf("state count sum = %d, attached = %d", sum, summary.Attached)
			}
		})
	}
}

func TestSummaryDedupesLinkedClearedChatsAndExcludesDeletedTickets(t *testing.T) {
	t.Run("one session linked by two done tickets counts once", func(t *testing.T) {
		rail, db, launcher, checker, oc := newSessionStatusFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		first := createSpawnFixtureTicket(t, rail, db, "First")
		second := createSpawnFixtureTicket(t, rail, db, "Second")
		res := spawnFixture(t, rail, db, launcher, first.RecordId, second.RecordId)
		for _, id := range []string{first.RecordId, second.RecordId} {
			if _, err := ticket.Transition(rail, db, id, ticket.StatusFollowed, ""); err != nil {
				t.Fatalf("followed %s: %v", id, err)
			}
			if _, err := ticket.Transition(rail, db, id, ticket.StatusDone, ""); err != nil {
				t.Fatalf("done %s: %v", id, err)
			}
		}
		launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
		if err := checker.Check(rail, db, launcher); err != nil {
			t.Fatalf("checker check: %v", err)
		}
		oc.set(func(f *fakeOpenCode) {
			f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
			f.active = []string{res.SessionId}
		})
		if err := checker.CheckSessionStatus(rail, db); err != nil {
			t.Fatalf("CheckSessionStatus: %v", err)
		}
		summary, err := checker.Summarize(rail, db)
		if err != nil {
			t.Fatalf("Summarize: %v", err)
		}
		if summary.Attached != 1 {
			t.Fatalf("summary attached = %d, want 1 for one session linked twice", summary.Attached)
		}
		if summary.States[1].Value != SessionStatusWorking || summary.States[1].Count != 1 {
			t.Fatalf("summary states = %+v, want working count 1", summary.States)
		}
	})

	t.Run("active attachment wins over linked cleared link", func(t *testing.T) {
		rail, db, launcher, checker, oc := newSessionStatusFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		first := createSpawnFixtureTicket(t, rail, db, "First")
		second := createSpawnFixtureTicket(t, rail, db, "Second")
		res := spawnFixture(t, rail, db, launcher, first.RecordId, second.RecordId)
		if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusFollowed, ""); err != nil {
			t.Fatalf("first followed: %v", err)
		}
		if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, ""); err != nil {
			t.Fatalf("first done: %v", err)
		}
		if _, err := ticket.Transition(rail, db, second.RecordId, ticket.StatusFollowed, ""); err != nil {
			t.Fatalf("second followed: %v", err)
		}
		process := liveOpencodeProcess(res.SessionId)
		launcher.processes = []AgentProcess{process}
		launcher.agentWindows = []AgentWindow{{
			Session: "dev", WindowId: "@7", WindowName: res.WindowName,
			Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
		}}
		if err := checker.Check(rail, db, launcher); err != nil {
			t.Fatalf("checker check: %v", err)
		}
		oc.set(func(f *fakeOpenCode) {
			f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		})
		if err := checker.CheckSessionStatus(rail, db); err != nil {
			t.Fatalf("CheckSessionStatus: %v", err)
		}
		summary, err := checker.Summarize(rail, db)
		if err != nil {
			t.Fatalf("Summarize: %v", err)
		}
		if summary.Attached != 1 {
			t.Fatalf("summary attached = %d, want 1 (active attachment and link count once)", summary.Attached)
		}
		if summary.States[2].Value != SessionStatusIdle || summary.States[2].Count != 1 {
			t.Fatalf("summary states = %+v, want idle count 1", summary.States)
		}
	})

	t.Run("linked deleted ticket does not count", func(t *testing.T) {
		rail, db, launcher, checker, oc := newSessionStatusFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		tk, res := createLinkedClearedChatInBox(t, rail, db, launcher, ticket.StatusDone)
		if err := db.Exec("UPDATE ticket SET deleted = ? WHERE record_id = ?", true, tk.RecordId).Error; err != nil {
			t.Fatalf("mark ticket deleted: %v", err)
		}
		launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
		if err := checker.Check(rail, db, launcher); err != nil {
			t.Fatalf("checker check: %v", err)
		}
		oc.set(func(f *fakeOpenCode) {
			f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
			f.active = []string{res.SessionId}
		})
		if err := checker.CheckSessionStatus(rail, db); err != nil {
			t.Fatalf("CheckSessionStatus: %v", err)
		}
		summary, err := checker.Summarize(rail, db)
		if err != nil {
			t.Fatalf("Summarize: %v", err)
		}
		if summary.Attached != 0 {
			t.Fatalf("summary attached = %d, want 0 for deleted linked ticket", summary.Attached)
		}
		for _, state := range summary.States {
			if state.Count != 0 {
				t.Fatalf("summary state = %+v, want zero count", state)
			}
		}
	})
}

func TestLinkedClearedChatDefersToActiveRemarkAttachment(t *testing.T) {
	rail, db, launcher, checker, oc, doneTk, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	remarkTk := createRemarkAgentTicket(t, rail, db, "Active remark", "session="+res.SessionId)
	launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || entry.SessionStatus != SessionStatusIdle || entry.SessionStatusLabel != "Idle" {
		t.Fatalf("entry = %+v, want active remark running idle", entry)
	}
	wantTickets := []string{doneTk.RecordId, remarkTk.RecordId}
	slices.Sort(wantTickets)
	if !slices.Equal(entry.AttachedTicketIds, wantTickets) {
		t.Fatalf("attachedTicketIds = %v, want %v", entry.AttachedTicketIds, wantTickets)
	}
	attachment := listAttachment(t, rail, db, checker, remarkTk.RecordId)
	if attachment == nil || !attachment.Running || attachment.SessionStatus != SessionStatusIdle {
		t.Fatalf("remark attachment = %+v, want running idle", attachment)
	}
}

func TestSummaryCountsActiveRemarkAndLinkedClearedChatOnce(t *testing.T) {
	rail, db, launcher, checker, oc, _, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	createRemarkAgentTicket(t, rail, db, "Active remark", "session="+res.SessionId)
	launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	summary, err := checker.Summarize(rail, db)
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	if summary.Attached != 1 {
		t.Fatalf("summary attached = %d, want 1 for remark and linked cleared session counted once", summary.Attached)
	}
	wantStates := []AgentSummaryState{
		{Value: SessionStatusWaiting, Label: "Waiting", Count: 0},
		{Value: SessionStatusWorking, Label: "Working", Count: 0},
		{Value: SessionStatusIdle, Label: "Idle", Count: 1},
		{Value: SessionStatusError, Label: "Error", Count: 0},
	}
	if !reflect.DeepEqual(summary.States, wantStates) {
		t.Fatalf("summary states = %+v, want %+v", summary.States, wantStates)
	}
	sum := 0
	for _, state := range summary.States {
		sum += state.Count
	}
	if sum != summary.Attached {
		t.Fatalf("state count sum = %d, attached = %d", sum, summary.Attached)
	}
}

func TestLinkedClearedChatDefersToActiveSpawnAttachment(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	first := createSpawnFixtureTicket(t, rail, db, "First")
	second := createSpawnFixtureTicket(t, rail, db, "Second")
	res := spawnFixture(t, rail, db, launcher, first.RecordId, second.RecordId)
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusFollowed, ""); err != nil {
		t.Fatalf("first followed: %v", err)
	}
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, ""); err != nil {
		t.Fatalf("first done: %v", err)
	}
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || entry.SessionStatus != SessionStatusIdle || entry.SessionStatusLabel != "Idle" || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want active spawn running idle closable", entry)
	}
	wantTickets := []string{first.RecordId, second.RecordId}
	slices.Sort(wantTickets)
	if !slices.Equal(entry.AttachedTicketIds, wantTickets) {
		t.Fatalf("attachedTicketIds = %v, want %v", entry.AttachedTicketIds, wantTickets)
	}
}

func TestCheckerNotifiesLinkedClearedChatOnRunningAndStatusChanges(t *testing.T) {
	rail, db, launcher, checker, oc, _, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
	process := liveOpencodeProcess(res.SessionId)
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@linked", WindowName: "linked-win",
		Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus working: %v", err)
	}
	if _, err := ListAgentChats(rail, db, checker); err != nil {
		t.Fatalf("ListAgentChats baseline: %v", err)
	}
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	defer unsubscribe()
	expectSessionChange := func(label string) {
		t.Helper()
		select {
		case ids := <-changes:
			if !slices.Contains(ids, res.SessionId) {
				t.Fatalf("%s agent-chats-changed ids = %v, want %s", label, ids, res.SessionId)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: timed out waiting for agent-chats-changed", label)
		}
	}
	oc.set(func(f *fakeOpenCode) { f.active = nil })
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus idle: %v", err)
	}
	expectSessionChange("status idle")
	launcher.processes = nil
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check stopped: %v", err)
	}
	expectSessionChange("process stopped")
}

func TestListAgentChatsShowsLinkedReadyAndClosedChatsRunningFromLiveProcess(t *testing.T) {
	for _, target := range []string{ticket.StatusReady, ticket.StatusClosed} {
		t.Run(target, func(t *testing.T) {
			rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, target)
			launcher.processes = []AgentProcess{liveOpencodeProcess(res.SessionId)}
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check: %v", err)
			}
			oc.set(func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
				f.active = []string{res.SessionId}
			})
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("CheckSessionStatus: %v", err)
			}
			entries, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			entry := findAgentChatEntry(entries, res.SessionId)
			if entry == nil || !slices.Equal(entry.AttachedTicketIds, []string{tk.RecordId}) {
				t.Fatalf("entry = %+v, want linked to %s ticket %s", entry, target, tk.RecordId)
			}
			if !entry.Running || entry.SessionStatus != SessionStatusWorking || entry.SessionStatusLabel != "Working" {
				t.Fatalf("entry status = running %v %q/%q, want running working/Working for %s", entry.Running, entry.SessionStatus, entry.SessionStatusLabel, target)
			}
		})
	}
}

func TestListAgentChatsShowsLinkedClearedIdleChatRunningWithLiveMatchedWindow(t *testing.T) {
	for _, target := range []string{ticket.StatusDone, ticket.StatusReady, ticket.StatusClosed} {
		t.Run(target, func(t *testing.T) {
			rail, db, launcher, checker, oc, tk, res := newLinkedClearedChatFixture(t, target)
			process := liveOpencodeProcess(res.SessionId)
			launcher.processes = []AgentProcess{process}
			launcher.agentWindows = []AgentWindow{{
				Session: "dev", WindowId: "@linked", WindowName: "linked-win",
				Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
			}}
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check: %v", err)
			}
			oc.set(func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
			})
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("CheckSessionStatus: %v", err)
			}
			entries, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			entry := findAgentChatEntry(entries, res.SessionId)
			if entry == nil || !entry.Running || entry.SessionStatus != SessionStatusIdle || entry.SessionStatusLabel != "Idle" || !entry.CanCloseTmux || entry.Unread {
				t.Fatalf("entry = %+v, want running idle/Idle closable unread false for %s ticket %s", entry, target, tk.RecordId)
			}
			single, err := GetAgentChatEntry(rail, db, checker, res.SessionId)
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if !single.Running || single.SessionStatus != SessionStatusIdle || single.SessionStatusLabel != "Idle" || !single.CanCloseTmux {
				t.Fatalf("single entry = %+v, want running idle/Idle closable", single)
			}
		})
	}
}

func TestLinkedClearedIdleChatStopsRunningWhenTmuxWindowTargetIsLost(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(launcher *fakeTmuxLauncher)
	}{
		{name: "window removed", mutate: func(launcher *fakeTmuxLauncher) { launcher.agentWindows = nil }},
		{name: "tmux window list failure", mutate: func(launcher *fakeTmuxLauncher) { launcher.listWindowsErr = errors.New("tmux list failed") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, checker, oc, _, res := newLinkedClearedChatFixture(t, ticket.StatusDone)
			process := liveOpencodeProcess(res.SessionId)
			launcher.processes = []AgentProcess{process}
			launcher.agentWindows = []AgentWindow{{
				Session: "dev", WindowId: "@linked", WindowName: "linked-win",
				Panes: []AgentPane{{Pid: 901, Tty: process.Tty}},
			}}
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check: %v", err)
			}
			oc.set(func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/work-linked"}}
			})
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("CheckSessionStatus: %v", err)
			}
			before, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats before: %v", err)
			}
			entry := findAgentChatEntry(before, res.SessionId)
			if entry == nil || !entry.Running || entry.SessionStatus != SessionStatusIdle || entry.SessionStatusLabel != "Idle" || !entry.CanCloseTmux {
				t.Fatalf("entry = %+v, want running idle/Idle closable before %s", entry, c.name)
			}

			c.mutate(launcher)
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check with %s: %v", c.name, err)
			}
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("CheckSessionStatus with %s: %v", c.name, err)
			}
			after, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats after: %v", err)
			}
			entry = findAgentChatEntry(after, res.SessionId)
			if entry == nil || entry.Running || entry.CanCloseTmux || entry.SessionStatus != "" || entry.SessionStatusLabel != "" {
				t.Fatalf("entry = %+v, want not running, not closable, empty status after %s", entry, c.name)
			}
		})
	}
}
