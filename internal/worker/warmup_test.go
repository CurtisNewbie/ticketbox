// Seam: Worker domain/service — OpenCode location warm-up ordering before tmux/opencode launch
// against temporary SQLite, temporary Git repositories and a fake launcher.
package worker

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestWorkerWarmsOpenCodeLocationBeforeLaunchingSession(t *testing.T) {
	cases := []struct {
		name       string
		maxWorkers int
		worktree   bool
	}{
		{"home path", 1, false},
		{"ticket worktree", 2, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newWorkerTestDB(t)
			rail := miso.EmptyRail()
			root := t.TempDir()
			repo := filepath.Join(root, "repo")
			if c.worktree {
				initWorkerGitRepo(t, repo)
			} else if err := os.MkdirAll(repo, 0o755); err != nil {
				t.Fatalf("mkdir repo: %v", err)
			}
			opt := createWorkerHomeOptionFull(t, rail, db, "ticketbox", repo, "", c.maxWorkers)
			tk := createWorkerTicket(t, rail, db, "ticketbox", "Warm", ticket.StatusReady)
			wantDir := repo
			if c.worktree {
				wantDir = filepath.Join(root, "repo-worker-"+tk.RecordId[len(tk.RecordId)-8:])
			}

			launcher := newFakeWorkerLauncher()
			warmupEntered := make(chan string, 1)
			warmupRelease := make(chan struct{})
			released := false
			release := func() {
				if !released {
					released = true
					close(warmupRelease)
				}
			}
			t.Cleanup(release)
			svc := newTestWorkerService(launcher, nil, WithOpenCodeLocationWarmup(func(_ miso.Rail, dir string) {
				warmupEntered <- dir
				<-warmupRelease
			}))

			startErr := make(chan error, 1)
			go func() {
				_, err := svc.Start(rail, db, opt.RecordId)
				startErr <- err
			}()

			var gotDir string
			select {
			case gotDir = <-warmupEntered:
			case <-time.After(time.Second):
				t.Fatal("worker did not call OpenCode location warm-up")
			}
			if gotDir != wantDir {
				t.Fatalf("warm-up directory = %q, want %q", gotDir, wantDir)
			}
			launcher.mu.Lock()
			windowsBeforeRelease := len(launcher.windows)
			launcher.mu.Unlock()
			if windowsBeforeRelease != 0 {
				t.Fatalf("windows before warm-up finished = %d, want 0", windowsBeforeRelease)
			}
			select {
			case err := <-startErr:
				t.Fatalf("Start returned before warm-up finished: %v", err)
			case <-time.After(50 * time.Millisecond):
			}

			release()
			select {
			case err := <-startErr:
				if err != nil {
					t.Fatalf("Start: %v", err)
				}
			case <-time.After(time.Second):
				t.Fatal("Start did not finish after warm-up release")
			}
			window := launcher.lastWindow(t)
			if window.WorkDir != wantDir {
				t.Fatalf("window workdir = %q, want %q", window.WorkDir, wantDir)
			}
		})
	}
}
