// Seam: Worker domain/service — multi-worker Git-root blocking and per-ticket worktree
// isolation against temporary SQLite, real temporary Git repositories and a fake launcher.
package worker

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func createWorkerHomeOptionFull(t *testing.T, rail miso.Rail, db *gorm.DB, name, path, extraPrompt string, maxWorkers int) homeoption.Entry {
	t.Helper()
	mw := maxWorkers
	opt, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name: name, AbsolutePath: path, ExtraPrompt: extraPrompt, MaxWorkers: &mw,
	})
	if err != nil {
		t.Fatalf("create home option %q: %v", name, err)
	}
	return opt
}

func workerGitTestEnv() []string {
	env := os.Environ()
	cleaned := make([]string, 0, len(env))
	for _, pair := range env {
		name, _, ok := strings.Cut(pair, "=")
		if ok && strings.HasPrefix(name, "GIT_") {
			continue
		}
		cleaned = append(cleaned, pair)
	}
	return cleaned
}

func runWorkerGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = workerGitTestEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func initWorkerGitRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir repo %s: %v", dir, err)
	}
	runWorkerGit(t, dir, "init", "-q")
	runWorkerGit(t, dir, "config", "user.name", "ticketbox-test")
	runWorkerGit(t, dir, "config", "user.email", "ticketbox-test@example.com")
	runWorkerGit(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
}

func TestWorkerMultiWorkerRequiresGitWorktreeRoot(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	svc := newTestWorkerService(nil, nil)

	nonGit := createWorkerHomeOptionFull(t, rail, db, "nongit", t.TempDir(), "", 2)
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 {
		t.Fatalf("workers = %+v, want one", list.Workers)
	}
	w := list.Workers[0]
	if !w.Blocked || !strings.Contains(w.BlockedReason, "not a Git repository root") || w.State != StateStopped || w.Started {
		t.Fatalf("non-Git concurrent worker = %+v, want blocked stopped with not Git repository root reason", w)
	}
	if _, err := svc.Start(rail, db, nonGit.RecordId); workerErrorCode(err) != ErrCodeWorkerHomeNotGit {
		t.Fatalf("Start non-Git concurrent error = %v, want %s", err, ErrCodeWorkerHomeNotGit)
	}
	if _, err := svc.Start(rail, db, nonGit.RecordId); err == nil || !strings.Contains(err.Error(), "not a Git repository root") {
		t.Fatalf("Start non-Git concurrent error = %v, want reason naming Git repository root", err)
	}
	list, err = svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || list.Workers[0].Started || list.Workers[0].State != StateStopped {
		t.Fatalf("non-Git worker after failed Start = %+v, %v; want blocked stopped not started", list.Workers, err)
	}

	missing := createWorkerHomeOptionFull(t, rail, db, "missing", t.TempDir(), "", 2)
	setHomeOptionPath(t, db, missing.RecordId, "")
	if _, err := svc.Start(rail, db, missing.RecordId); workerErrorCode(err) != ErrCodeWorkerHomePathMissing {
		t.Fatalf("Start missing concurrent path error = %v, want %s", err, ErrCodeWorkerHomePathMissing)
	}
	filePath := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	invalid := createWorkerHomeOptionFull(t, rail, db, "invalid", filePath, "", 2)
	if _, err := svc.Start(rail, db, invalid.RecordId); workerErrorCode(err) != ErrCodeWorkerHomePathMissing {
		t.Fatalf("Start invalid concurrent path error = %v, want %s", err, ErrCodeWorkerHomePathMissing)
	}

	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	gitHome := createWorkerHomeOptionFull(t, rail, db, "gitroot", repo, "", 2)
	started, err := svc.Start(rail, db, gitHome.RecordId)
	if err != nil {
		t.Fatalf("Start Git root: %v", err)
	}
	if started.Blocked || !started.Started || started.State != StateIdle {
		t.Fatalf("Git root worker = %+v, want started idle unblocked", started)
	}

	linked := filepath.Join(root, "repo-linked")
	runWorkerGit(t, repo, "worktree", "add", "-q", linked, "-b", "linked-branch")
	linkedHome := createWorkerHomeOptionFull(t, rail, db, "linked", linked, "", 2)
	started, err = svc.Start(rail, db, linkedHome.RecordId)
	if err != nil {
		t.Fatalf("Start linked Git worktree root: %v", err)
	}
	if started.Blocked || !started.Started || started.State != StateIdle {
		t.Fatalf("linked worktree worker = %+v, want started idle unblocked", started)
	}

	sub := filepath.Join(repo, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	subHome := createWorkerHomeOptionFull(t, rail, db, "subdir", sub, "", 2)
	if _, err := svc.Start(rail, db, subHome.RecordId); workerErrorCode(err) != ErrCodeWorkerHomeNotGit {
		t.Fatalf("Start subdir concurrent error = %v, want %s", err, ErrCodeWorkerHomeNotGit)
	}

	single := createWorkerHomeOptionFull(t, rail, db, "single", t.TempDir(), "", 1)
	started, err = svc.Start(rail, db, single.RecordId)
	if err != nil {
		t.Fatalf("Start single-worker non-Git Home: %v", err)
	}
	if started.Blocked || !started.Started || started.State != StateIdle {
		t.Fatalf("single-worker non-Git worker = %+v, want started idle unblocked", started)
	}

	foreign := filepath.Join(root, "foreign")
	initWorkerGitRepo(t, foreign)
	envHome := createWorkerHomeOptionFull(t, rail, db, "envpoison", t.TempDir(), "", 2)
	t.Setenv("GIT_DIR", filepath.Join(foreign, ".git"))
	t.Setenv("GIT_WORK_TREE", foreign)
	if _, err := svc.Start(rail, db, envHome.RecordId); workerErrorCode(err) != ErrCodeWorkerHomeNotGit {
		t.Fatalf("Start non-Git concurrent with inherited Git env = %v, want %s", err, ErrCodeWorkerHomeNotGit)
	}
}

func TestWorkerStartAlreadyStartedRejectsUpdatedConcurrentNonGitHome(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	svc := newTestWorkerService(nil, nil)
	opt := createWorkerHomeOptionFull(t, rail, db, "nongit", t.TempDir(), "", 1)
	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil || !started.Started || started.State != StateIdle {
		t.Fatalf("Start single-worker non-Git Home = %+v, %v; want started idle", started, err)
	}
	three := 3
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: opt.Name, AbsolutePath: opt.AbsolutePath, MaxWorkers: &three,
	}); err != nil {
		t.Fatalf("raise maxWorkers on non-Git Home: %v", err)
	}
	if _, err := svc.Start(rail, db, opt.RecordId); workerErrorCode(err) != ErrCodeWorkerHomeNotGit {
		t.Fatalf("Start already started concurrent non-Git Home error = %v, want %s", err, ErrCodeWorkerHomeNotGit)
	}
	if _, err := svc.Start(rail, db, opt.RecordId); err == nil || !strings.Contains(err.Error(), "not a Git repository root") {
		t.Fatalf("Start already started concurrent non-Git Home error = %v, want reason naming Git repository root", err)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || !list.Workers[0].Started || !list.Workers[0].Blocked || list.Workers[0].MaxWorkers != 3 {
		t.Fatalf("worker after rejected Start = %+v, %v; want started blocked 3-worker entry", list.Workers, err)
	}
}

func expectedWorktreeWorkerPrompt(home, ticketId, ticketTitle, sessionId, extraPrompt, worktreePath, branch string) string {
	lines := []string{
		testBuiltinPrompt,
		fmt.Sprintf("You are the Ticketbox Worker for Home %q. Work on ticket %s (%s). The ticket is already Followed with followed remark session=%s; do not move it to Followed.", home, ticketId, ticketTitle, sessionId),
		"Load the ticketbox skill and the dev-flow skill. Before you start, follow dev-flow strictly: determine which lane to follow, grill the ticket with the user, and confirm the lane and plan with the user. Do not start work until the user confirms. Read the ticket description and its comments newest first, then implement, test and verify the ticket in its ticket worktree.",
		fmt.Sprintf("The ticket worktree is %s on branch %s; work in that worktree and report its directory to Ticketbox with the ticketbox skill so Branch diff can include it.", worktreePath, branch),
		"Rename this opencode session to a short meaningful title that you derive from the ticket (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode).",
		"Commit the verified change on its branch and append a concise handover comment to the ticket. Keep the ticket Followed and stop this turn without calling finish; the Worker keeps the session while the ticket stays Followed and waits for the user's review.",
		fmt.Sprintf(`Only after the code is merged and the user explicitly agrees that the task is done, move the ticket to done with the required remark and call POST /ticket/agent/session/finish with {"id":"%s","sessionId":"%s","reason":"<short reason>"} so the Worker releases this session. Do not move the ticket to done or call finish earlier. Never move a completed ticket back to ready; hand it back to ready only when the user agrees the task is not done (for example wrong, unclear, blocked or already solved), and confirm with the user first. If the ticket leaves Followed, stop without calling finish; the Worker closes the session when the ticket leaves Followed. Do not call finish while still working, and do not change the ticket status only to finish.`, ticketId, sessionId),
		"After finish, the Worker waits for this turn to become idle and then closes the tmux window; the Agent Chat remains viewable.",
	}
	if extraPrompt = strings.TrimSpace(extraPrompt); extraPrompt != "" {
		lines = append(lines, extraPrompt)
	}
	return strings.Join(lines, "\n")
}

func TestWorkerMultiWorkerClaimCreatesSiblingWorktreeFromHeadAndLaunchesThere(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	runWorkerGit(t, repo, "commit", "-q", "--allow-empty", "-m", "second")
	head := runWorkerGit(t, repo, "rev-parse", "HEAD")
	homeBranch := runWorkerGit(t, repo, "rev-parse", "--abbrev-ref", "HEAD")
	opt := createWorkerHomeOptionFull(t, rail, db, "Ticketbox", repo, "  Follow Home rules  ", 2)
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Old title", ticket.StatusReady)

	launcher := newFakeWorkerLauncher()
	svc, oc := newTestWorkerServiceWithOpenCode(launcher, nil)
	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if len(started.CurrentTickets) != 1 || started.CurrentTickets[0].ID != tk.RecordId || started.State != StateRunning {
		t.Fatalf("started entry = %+v, want running on ticket %s", started, tk.RecordId)
	}

	short := tk.RecordId[len(tk.RecordId)-8:]
	wantWorktree := filepath.Join(root, "repo-worker-"+short)
	wantBranch := "ticket-" + short
	info, err := os.Stat(wantWorktree)
	if err != nil || !info.IsDir() {
		t.Fatalf("worktree %s stat = %+v, %v; want directory", wantWorktree, info, err)
	}
	if gotBranch := runWorkerGit(t, wantWorktree, "rev-parse", "--abbrev-ref", "HEAD"); gotBranch != wantBranch {
		t.Fatalf("worktree branch = %q, want %q", gotBranch, wantBranch)
	}
	if gotHead := runWorkerGit(t, wantWorktree, "rev-parse", "HEAD"); gotHead != head {
		t.Fatalf("worktree HEAD = %q, want Home HEAD %q", gotHead, head)
	}
	if gotHomeBranch := runWorkerGit(t, repo, "rev-parse", "--abbrev-ref", "HEAD"); gotHomeBranch != homeBranch {
		t.Fatalf("Home branch = %q, want unchanged %q", gotHomeBranch, homeBranch)
	}
	if gotHomeHead := runWorkerGit(t, repo, "rev-parse", "HEAD"); gotHomeHead != head {
		t.Fatalf("Home HEAD = %q, want unchanged %q", gotHomeHead, head)
	}

	claimed, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("Get claimed ticket: %v", err)
	}
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	if sessionId == "" || claimed.AgentChatSessionId != sessionId {
		t.Fatalf("claimed ticket remark/link = %q/%q, want session %q", claimed.FollowedRemark, claimed.AgentChatSessionId, sessionId)
	}
	attachment, found, err := ticket.FindAgentSpawn(rail, db, tk.RecordId)
	if err != nil || !found {
		t.Fatalf("FindAgentSpawn = %+v, %v, %v; want attachment", attachment, found, err)
	}
	wantSession := "ticketbox-worker-Ticketbox-" + opt.RecordId[len(opt.RecordId)-8:]
	if attachment.TmuxSession != wantSession || attachment.TmuxWindowName != "Ticketbox-Old title" {
		t.Fatalf("attachment = %+v, want session %q and window name %q", attachment, wantSession, "Ticketbox-Old title")
	}

	window := launcher.lastWindow(t)
	if window.Session != wantSession || window.WindowName != "Ticketbox-Old title" {
		t.Fatalf("window session/name = %q/%q, want %q/%q", window.Session, window.WindowName, wantSession, "Ticketbox-Old title")
	}
	if window.WorkDir != wantWorktree {
		t.Fatalf("window workdir = %q, want ticket worktree %q", window.WorkDir, wantWorktree)
	}
	if window.Command != spawn.NewChatWindowCommand {
		t.Fatalf("window command = %q, want %q", window.Command, spawn.NewChatWindowCommand)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + sessionId,
	}
	if !slices.Equal(window.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q without a prompt", window.Env, wantEnv)
	}
	creates, prompts, _ := oc.snapshot()
	if len(creates) != 1 || creates[0].sessionId != sessionId || creates[0].workDir != wantWorktree {
		t.Fatalf("session creates = %+v, want one for %s in %s", creates, sessionId, wantWorktree)
	}
	wantPrompt := expectedWorktreeWorkerPrompt("Ticketbox", tk.RecordId, "Old title", sessionId, "Follow Home rules", wantWorktree, wantBranch)
	if len(prompts) != 1 || prompts[0].sessionId != sessionId || prompts[0].text != wantPrompt {
		t.Fatalf("prompts = %+v, want exact Worker prompt for %s", prompts, sessionId)
	}
	if attachment.TmuxWindowId != "@w1" {
		t.Fatalf("attachment window id = %q, want @w1", attachment.TmuxWindowId)
	}
}

func TestWorkerSingleWorkerKeepsHomePathPromptAndCreatesNoWorktree(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	opt := createWorkerHomeOptionFull(t, rail, db, "ticketbox", repo, "", 1)
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Only ticket", ticket.StatusReady)

	launcher := newFakeWorkerLauncher()
	svc, oc := newTestWorkerServiceWithOpenCode(launcher, nil)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	claimed, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	short := tk.RecordId[len(tk.RecordId)-8:]
	if _, err := os.Stat(filepath.Join(root, "repo-worker-"+short)); !os.IsNotExist(err) {
		t.Fatalf("single-worker worktree stat error = %v, want not exist", err)
	}
	cmd := exec.Command("git", "-C", repo, "rev-parse", "--verify", "refs/heads/ticket-"+short)
	cmd.Env = workerGitTestEnv()
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("single-worker branch exists: %s", out)
	}
	window := launcher.lastWindow(t)
	if window.WorkDir != repo {
		t.Fatalf("single-worker workdir = %q, want Home path %q", window.WorkDir, repo)
	}
	if window.Command != spawn.NewChatWindowCommand {
		t.Fatalf("single-worker window command = %q, want %q", window.Command, spawn.NewChatWindowCommand)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + sessionId,
	}
	if !slices.Equal(window.Env, wantEnv) {
		t.Fatalf("single-worker window env = %q, want %q", window.Env, wantEnv)
	}
	wantPrompt := expectedWorkerPrompt("ticketbox", tk.RecordId, "Only ticket", sessionId, "")
	creates, prompts, _ := oc.snapshot()
	if len(creates) != 1 || creates[0].sessionId != sessionId || creates[0].workDir != repo {
		t.Fatalf("single-worker session creates = %+v, want one for %s in %s", creates, sessionId, repo)
	}
	if len(prompts) != 1 || prompts[0].text != wantPrompt {
		t.Fatalf("single-worker prompts = %+v, want exact prompt %q", prompts, wantPrompt)
	}
}

func TestWorkerMultiWorkerWorktreeFailureUsesLaunchFailurePolicy(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	opt := createWorkerHomeOptionFull(t, rail, db, "ticketbox", repo, "", 2)
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	short := first.RecordId[len(first.RecordId)-8:]
	wantWorktree := filepath.Join(root, "repo-worker-"+short)
	wantBranch := "ticket-" + short
	if err := os.MkdirAll(wantWorktree, 0o755); err != nil {
		t.Fatalf("mkdir blocking worktree path: %v", err)
	}
	if err := os.WriteFile(filepath.Join(wantWorktree, "blocker"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write blocking worktree file: %v", err)
	}

	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	entry, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if entry.Started || entry.State != StateStopped {
		t.Fatalf("entry after worktree failure = %+v, want stopped", entry)
	}
	after, err := ticket.Get(rail, db, first.RecordId)
	if err != nil {
		t.Fatalf("Get first: %v", err)
	}
	if after.Status != ticket.StatusFollowed {
		t.Fatalf("ticket status after worktree failure = %q, want followed", after.Status)
	}
	sessionId := ticket.RemarkSessionId(after.FollowedRemark)
	if sessionId == "" || after.AgentChatSessionId != sessionId {
		t.Fatalf("ticket remark/link after worktree failure = %q/%q, want session", after.FollowedRemark, after.AgentChatSessionId)
	}
	if _, attached, err := ticket.FindAgentSpawn(rail, db, first.RecordId); err != nil || attached {
		t.Fatalf("agent attachment after worktree failure = %v, %v; want none", attached, err)
	}
	comments, err := ticket.ListComments(rail, db, first.RecordId)
	if err != nil || len(comments) != 1 || comments[0].Content == "" {
		t.Fatalf("failure comments = %+v, %v; want one", comments, err)
	}
	var session WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
		t.Fatalf("load Worker Session: %v", err)
	}
	if session.State != SessionStateFinished || session.FinishedAt == nil {
		t.Fatalf("session after worktree failure = %+v, want finished", session)
	}
	secondAfter, err := ticket.Get(rail, db, second.RecordId)
	if err != nil || secondAfter.Status != ticket.StatusReady {
		t.Fatalf("second ticket after worktree failure = %+v, %v; want still ready", secondAfter, err)
	}
	cmd := exec.Command("git", "-C", repo, "rev-parse", "--verify", "refs/heads/"+wantBranch)
	cmd.Env = workerGitTestEnv()
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("branch created despite failing worktree add: %s", out)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	commentsAgain, err := ticket.ListComments(rail, db, first.RecordId)
	if err != nil || len(commentsAgain) != 1 {
		t.Fatalf("comments after reconcile = %+v, %v; want no retry", commentsAgain, err)
	}
	launcher.mu.Lock()
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 0 {
		t.Fatalf("windows = %d, want none launched", windowCount)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || list.Workers[0].State != StateStopped || list.Workers[0].Started ||
		list.Workers[0].NextTicket == nil || list.Workers[0].NextTicket.ID != second.RecordId {
		t.Fatalf("worker after worktree failure = %+v, %v; want stopped with second queued", list.Workers, err)
	}
}

func TestWorkerMultiWorkerNeverDeletesWorktreeOrBranch(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	opt := createWorkerHomeOptionFull(t, rail, db, "ticketbox", repo, "", 2)
	tk := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc := newTestWorkerService(launcher, status.get)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	claimed, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	short := tk.RecordId[len(tk.RecordId)-8:]
	wantWorktree := filepath.Join(root, "repo-worker-"+short)
	wantBranch := "ticket-" + short

	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusDone, "done"); err != nil {
		t.Fatalf("transition done: %v", err)
	}
	if _, err := svc.Finish(rail, db, FinishParam{TicketId: tk.RecordId, SessionId: sessionId}); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	status.set(sessionId, spawn.SessionStatusIdle)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile finish: %v", err)
	}
	if _, err := svc.Stop(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := DeleteHomeOption(rail, db, opt.RecordId); err != nil {
		t.Fatalf("DeleteHomeOption: %v", err)
	}

	info, err := os.Stat(wantWorktree)
	if err != nil || !info.IsDir() {
		t.Fatalf("worktree %s after finish and Home Option delete = %+v, %v; want retained", wantWorktree, info, err)
	}
	if gotBranch := runWorkerGit(t, wantWorktree, "rev-parse", "--abbrev-ref", "HEAD"); gotBranch != wantBranch {
		t.Fatalf("worktree branch = %q, want retained %q", gotBranch, wantBranch)
	}
	worktrees := runWorkerGit(t, repo, "worktree", "list", "--porcelain")
	if !strings.Contains(worktrees, wantWorktree) {
		t.Fatalf("worktree list = %q, want retained %s", worktrees, wantWorktree)
	}
	if got := runWorkerGit(t, repo, "rev-parse", "--verify", "refs/heads/"+wantBranch); got == "" {
		t.Fatalf("branch %s missing after finish and Home Option delete", wantBranch)
	}
}
