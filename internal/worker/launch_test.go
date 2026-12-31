// Seam: Worker domain/service — Worker launch OpenCode session create before attach-only tmux
// window and prompt delivery through injected OpenCode hooks, with launch failure policy.
package worker

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func TestWorkerLaunchCreatesOpenCodeSessionBeforeWindowSendsPromptAndUsesAttachOnlyCommand(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	workDir := t.TempDir()
	opt := createWorkerHomeOption(t, rail, db, "Ticketbox", workDir)
	createWorkerTicket(t, rail, db, "ticketbox", "Old title", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc, oc := newTestWorkerServiceWithOpenCode(launcher, status.get)
	oc.onCreate = func() {
		launcher.mu.Lock()
		defer launcher.mu.Unlock()
		if len(launcher.windows) != 0 {
			t.Errorf("windows before OpenCode session create = %d, want 0", len(launcher.windows))
		}
	}
	oc.onPrompt = func() {
		launcher.mu.Lock()
		defer launcher.mu.Unlock()
		if len(launcher.windows) != 1 {
			t.Errorf("windows before OpenCode prompt = %d, want 1", len(launcher.windows))
		}
	}

	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if len(started.CurrentTickets) != 1 {
		t.Fatalf("started currentTickets = %+v, want one", started.CurrentTickets)
	}
	ticketId := started.CurrentTickets[0].ID
	claimed, err := ticket.Get(rail, db, ticketId)
	if err != nil {
		t.Fatalf("Get claimed: %v", err)
	}
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	if sessionId == "" {
		t.Fatalf("followed remark = %q, want session id", claimed.FollowedRemark)
	}

	creates, prompts, _ := oc.snapshot()
	if len(creates) != 1 || creates[0].sessionId != sessionId || creates[0].workDir != workDir {
		t.Fatalf("session creates = %+v, want one for %s in %s", creates, sessionId, workDir)
	}
	wantPrompt := expectedWorkerPrompt("Ticketbox", ticketId, "Old title", sessionId, "")
	if len(prompts) != 1 || prompts[0].sessionId != sessionId || prompts[0].text != wantPrompt {
		t.Fatalf("prompts = %+v, want exact Worker prompt for %s", prompts, sessionId)
	}

	window := launcher.lastWindow(t)
	if window.Command != spawn.NewChatWindowCommand {
		t.Fatalf("window command = %q, want attach-only %q", window.Command, spawn.NewChatWindowCommand)
	}
	wantEnv := []string{
		spawn.EnvOpencode + "=" + launcher.opencodePath,
		spawn.EnvSessionId + "=" + sessionId,
	}
	if !slices.Equal(window.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q without a prompt", window.Env, wantEnv)
	}
	if strings.Contains(window.Command, "--prompt") || strings.Contains(window.Command, spawn.EnvPrompt) {
		t.Fatalf("window command = %q, must not pass a prompt", window.Command)
	}
	if window.WorkDir != workDir {
		t.Fatalf("window workdir = %q, want %q", window.WorkDir, workDir)
	}
	attachment, found, err := ticket.FindAgentSpawn(rail, db, ticketId)
	if err != nil || !found || attachment.SessionId != sessionId || attachment.TmuxWindowId != "@w1" {
		t.Fatalf("agent attachment = %+v found=%v err=%v, want launch attachment", attachment, found, err)
	}
}

func TestWorkerLaunchOpenCodeCreateFailureUsesLaunchFailurePolicy(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Create fails", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	svc, oc := newTestWorkerServiceWithOpenCode(launcher, nil)
	oc.createErr = errors.New("session create failed")

	entry, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if entry.Started || entry.State != StateStopped {
		t.Fatalf("entry = %+v, want stopped after create failure", entry)
	}
	creates, prompts, _ := oc.snapshot()
	if len(creates) != 1 || len(prompts) != 0 {
		t.Fatalf("creates/prompts = %d/%d, want create attempted without prompt", len(creates), len(prompts))
	}
	launcher.mu.Lock()
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 0 {
		t.Fatalf("windows = %d, want none after create failure", windowCount)
	}
	verifyWorkerLaunchFailure(t, rail, db, opt.RecordId, tk.RecordId, "session create failed")
}

func TestWorkerLaunchWindowFailureDeletesOpenCodeSessionAndUsesLaunchFailurePolicy(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Window fails", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	launcher.newWindowErr = errors.New("tmux window failed")
	svc, oc := newTestWorkerServiceWithOpenCode(launcher, nil)

	entry, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if entry.Started || entry.State != StateStopped {
		t.Fatalf("entry = %+v, want stopped after window failure", entry)
	}
	creates, prompts, deletes := oc.snapshot()
	if len(creates) != 1 || len(prompts) != 0 {
		t.Fatalf("creates/prompts = %d/%d, want session create without prompt", len(creates), len(prompts))
	}
	if !slices.Equal(deletes, []string{creates[0].sessionId}) {
		t.Fatalf("deletes = %v, want created session %s", deletes, creates[0].sessionId)
	}
	verifyWorkerLaunchFailure(t, rail, db, opt.RecordId, tk.RecordId, "tmux window failed")
}

func TestWorkerLaunchPromptFailureUsesLaunchFailurePolicyAndClosesWindow(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Prompt fails", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	svc, oc := newTestWorkerServiceWithOpenCode(launcher, nil)
	oc.promptErr = errors.New("prompt rejected")

	entry, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if entry.Started || entry.State != StateStopped {
		t.Fatalf("entry = %+v, want stopped after prompt failure", entry)
	}
	creates, prompts, deletes := oc.snapshot()
	if len(creates) != 1 || len(prompts) != 1 {
		t.Fatalf("creates/prompts = %d/%d, want session create and prompt attempt", len(creates), len(prompts))
	}
	if !slices.Equal(deletes, []string{creates[0].sessionId}) {
		t.Fatalf("deletes = %v, want created session %s", deletes, creates[0].sessionId)
	}
	launcher.mu.Lock()
	killed := slices.Clone(launcher.killCalls)
	launcher.mu.Unlock()
	if len(killed) != 1 || killed[0] != "@w1" {
		t.Fatalf("killed windows = %v, want @w1 closed by launch failure policy", killed)
	}
	verifyWorkerLaunchFailure(t, rail, db, opt.RecordId, tk.RecordId, "prompt rejected")
}

func verifyWorkerLaunchFailure(t *testing.T, rail miso.Rail, db *gorm.DB, homeOptionId, ticketId, detail string) {
	t.Helper()
	after, err := ticket.Get(rail, db, ticketId)
	if err != nil {
		t.Fatalf("Get ticket after launch failure: %v", err)
	}
	if after.Status != ticket.StatusFollowed {
		t.Fatalf("ticket status after launch failure = %q, want followed", after.Status)
	}
	sessionId := ticket.RemarkSessionId(after.FollowedRemark)
	if sessionId == "" {
		t.Fatalf("followed remark after launch failure = %q, want session id", after.FollowedRemark)
	}
	comments, err := ticket.ListComments(rail, db, ticketId)
	if err != nil || len(comments) != 1 || !strings.Contains(comments[0].Content, detail) {
		t.Fatalf("failure comments = %+v, %v; want one containing %q", comments, err, detail)
	}
	var session WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
		t.Fatalf("load Worker Session: %v", err)
	}
	if session.State != SessionStateFinished || session.FinishedAt == nil {
		t.Fatalf("worker session after launch failure = %+v, want finished", session)
	}
	state, found, err := loadWorkerState(rail, db, homeOptionId)
	if err != nil || !found || state.Started {
		t.Fatalf("worker state after launch failure = %+v found=%v err=%v; want stopped", state, found, err)
	}
}
