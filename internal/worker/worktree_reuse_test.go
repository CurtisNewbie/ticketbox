// Seam: Worker domain/service — per-ticket worktree reuse rules against temporary SQLite, real
// temporary Git repositories and a fake launcher.
package worker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestWorkerMultiWorkerReusesMatchingWorktreeAndPreservesWork(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	opt := createWorkerHomeOptionFull(t, rail, db, "ticketbox", repo, "", 2)
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Reuse", ticket.StatusReady)
	short := ticketShortId(tk.RecordId)
	wantWorktree := filepath.Join(root, "repo-worker-"+short)
	wantBranch := "ticket-" + short
	runWorkerGit(t, repo, "worktree", "add", "-q", "-b", wantBranch, wantWorktree)
	runWorkerGit(t, wantWorktree, "commit", "-q", "--allow-empty", "-m", "earlier work")
	earlierHead := runWorkerGit(t, wantWorktree, "rev-parse", "HEAD")
	trackedFile := filepath.Join(wantWorktree, "in-progress.txt")
	if err := os.WriteFile(trackedFile, []byte("keep me"), 0o644); err != nil {
		t.Fatalf("write worktree file: %v", err)
	}

	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	window := launcher.lastWindow(t)
	if window.WorkDir != wantWorktree {
		t.Fatalf("window workdir = %q, want reused worktree %q", window.WorkDir, wantWorktree)
	}
	if got := runWorkerGit(t, wantWorktree, "rev-parse", "--abbrev-ref", "HEAD"); got != wantBranch {
		t.Fatalf("worktree branch = %q, want %q", got, wantBranch)
	}
	if got := runWorkerGit(t, wantWorktree, "rev-parse", "HEAD"); got != earlierHead {
		t.Fatalf("worktree HEAD = %q, want preserved %q", got, earlierHead)
	}
	if data, err := os.ReadFile(trackedFile); err != nil || string(data) != "keep me" {
		t.Fatalf("worktree file after reuse = %q, %v; want preserved", data, err)
	}
	claimed, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil || claimed.Status != ticket.StatusFollowed {
		t.Fatalf("claimed ticket = %+v, %v; want followed", claimed, err)
	}
}

func TestWorkerMultiWorkerReusesExistingBranchWhenWorktreePathMissing(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	runWorkerGit(t, repo, "commit", "-q", "--allow-empty", "-m", "branch base")
	opt := createWorkerHomeOptionFull(t, rail, db, "ticketbox", repo, "", 2)
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Reuse branch", ticket.StatusReady)
	short := ticketShortId(tk.RecordId)
	wantWorktree := filepath.Join(root, "repo-worker-"+short)
	wantBranch := "ticket-" + short
	runWorkerGit(t, repo, "branch", wantBranch)
	branchHead := runWorkerGit(t, repo, "rev-parse", wantBranch)

	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	info, err := os.Stat(wantWorktree)
	if err != nil || !info.IsDir() {
		t.Fatalf("reused worktree %s stat = %+v, %v; want directory", wantWorktree, info, err)
	}
	if got := runWorkerGit(t, wantWorktree, "rev-parse", "--abbrev-ref", "HEAD"); got != wantBranch {
		t.Fatalf("worktree branch = %q, want %q", got, wantBranch)
	}
	if got := runWorkerGit(t, wantWorktree, "rev-parse", "HEAD"); got != branchHead {
		t.Fatalf("worktree HEAD = %q, want existing branch tip %q", got, branchHead)
	}
	if window := launcher.lastWindow(t); window.WorkDir != wantWorktree {
		t.Fatalf("window workdir = %q, want %q", window.WorkDir, wantWorktree)
	}
}

func TestWorkerMultiWorkerInvalidExistingWorktreePathFailsLaunch(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, repo, worktreePath, branch string)
		check func(t *testing.T, repo, worktreePath, branch string)
	}{
		{
			name: "blocker path",
			setup: func(t *testing.T, repo, worktreePath, branch string) {
				if err := os.MkdirAll(worktreePath, 0o755); err != nil {
					t.Fatalf("mkdir blocker path: %v", err)
				}
				if err := os.WriteFile(filepath.Join(worktreePath, "blocker"), []byte("x"), 0o644); err != nil {
					t.Fatalf("write blocker: %v", err)
				}
			},
			check: func(t *testing.T, repo, worktreePath, branch string) {
				if data, err := os.ReadFile(filepath.Join(worktreePath, "blocker")); err != nil || string(data) != "x" {
					t.Fatalf("blocker after failed launch = %q, %v; want preserved", data, err)
				}
			},
		},
		{
			name: "wrong branch",
			setup: func(t *testing.T, repo, worktreePath, branch string) {
				runWorkerGit(t, repo, "worktree", "add", "-q", "-b", "wrong-branch", worktreePath)
			},
			check: func(t *testing.T, repo, worktreePath, branch string) {
				if got := runWorkerGit(t, worktreePath, "rev-parse", "--abbrev-ref", "HEAD"); got != "wrong-branch" {
					t.Fatalf("wrong-branch worktree branch = %q, want unchanged wrong-branch", got)
				}
			},
		},
		{
			name: "detached worktree",
			setup: func(t *testing.T, repo, worktreePath, branch string) {
				runWorkerGit(t, repo, "worktree", "add", "-q", "-b", branch, worktreePath)
				runWorkerGit(t, worktreePath, "checkout", "-q", "--detach")
			},
			check: func(t *testing.T, repo, worktreePath, branch string) {
				if got := runWorkerGit(t, worktreePath, "rev-parse", "--abbrev-ref", "HEAD"); got != "HEAD" {
					t.Fatalf("detached worktree branch = %q, want detached HEAD", got)
				}
			},
		},
		{
			name: "foreign repository",
			setup: func(t *testing.T, repo, worktreePath, branch string) {
				foreign := filepath.Join(filepath.Dir(repo), "foreign")
				initWorkerGitRepo(t, foreign)
				runWorkerGit(t, foreign, "branch", branch)
				runWorkerGit(t, foreign, "worktree", "add", "-q", worktreePath, branch)
			},
			check: func(t *testing.T, repo, worktreePath, branch string) {
				if got := runWorkerGit(t, worktreePath, "rev-parse", "--abbrev-ref", "HEAD"); got != branch {
					t.Fatalf("foreign worktree branch = %q, want preserved %q", got, branch)
				}
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newWorkerTestDB(t)
			rail := miso.EmptyRail()
			root := t.TempDir()
			repo := filepath.Join(root, "repo")
			initWorkerGitRepo(t, repo)
			opt := createWorkerHomeOptionFull(t, rail, db, "ticketbox", repo, "", 2)
			tk := createWorkerTicket(t, rail, db, "ticketbox", "Invalid path", ticket.StatusReady)
			short := ticketShortId(tk.RecordId)
			worktreePath := filepath.Join(root, "repo-worker-"+short)
			branch := "ticket-" + short
			c.setup(t, repo, worktreePath, branch)

			launcher := newFakeWorkerLauncher()
			svc := newTestWorkerService(launcher, nil)
			entry, err := svc.Start(rail, db, opt.RecordId)
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			if entry.Started || entry.State != StateStopped {
				t.Fatalf("entry after invalid path = %+v, want stopped", entry)
			}
			launcher.mu.Lock()
			windowCount := len(launcher.windows)
			launcher.mu.Unlock()
			if windowCount != 0 {
				t.Fatalf("windows = %d, want none launched into invalid worktree", windowCount)
			}
			after, err := ticket.Get(rail, db, tk.RecordId)
			if err != nil || after.Status != ticket.StatusFollowed {
				t.Fatalf("ticket after invalid path = %+v, %v; want followed", after, err)
			}
			comments, err := ticket.ListComments(rail, db, tk.RecordId)
			if err != nil || len(comments) != 1 || !strings.Contains(comments[0].Content, worktreePath) {
				t.Fatalf("comments after invalid path = %+v, %v; want one naming %s", comments, err, worktreePath)
			}
			if _, attached, err := ticket.FindAgentSpawn(rail, db, tk.RecordId); err != nil || attached {
				t.Fatalf("agent attachment after invalid path = %v, %v; want none", attached, err)
			}
			c.check(t, repo, worktreePath, branch)
		})
	}
}

func TestWorkerMultiWorkerBranchCheckedOutElsewhereFailsLaunch(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	opt := createWorkerHomeOptionFull(t, rail, db, "ticketbox", repo, "", 2)
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Checked out", ticket.StatusReady)
	short := ticketShortId(tk.RecordId)
	wantWorktree := filepath.Join(root, "repo-worker-"+short)
	wantBranch := "ticket-" + short
	runWorkerGit(t, repo, "branch", wantBranch)
	elsewhere := filepath.Join(root, "elsewhere")
	runWorkerGit(t, repo, "worktree", "add", "-q", elsewhere, wantBranch)

	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	entry, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if entry.Started || entry.State != StateStopped {
		t.Fatalf("entry = %+v, want stopped after checked-out branch failure", entry)
	}
	if _, err := os.Stat(wantWorktree); !os.IsNotExist(err) {
		t.Fatalf("expected worktree path stat error = %v, want not exist", err)
	}
	if _, err := os.Stat(elsewhere); err != nil {
		t.Fatalf("existing worktree elsewhere after failure = %v, want retained", err)
	}
	if got := runWorkerGit(t, elsewhere, "rev-parse", "--abbrev-ref", "HEAD"); got != wantBranch {
		t.Fatalf("existing worktree branch = %q, want retained %q", got, wantBranch)
	}
	comments, err := ticket.ListComments(rail, db, tk.RecordId)
	if err != nil || len(comments) != 1 || !strings.Contains(comments[0].Content, wantWorktree) {
		t.Fatalf("comments after checked-out branch failure = %+v, %v; want failure naming %s", comments, err, wantWorktree)
	}
	launcher.mu.Lock()
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 0 {
		t.Fatalf("windows = %d, want none", windowCount)
	}
}
