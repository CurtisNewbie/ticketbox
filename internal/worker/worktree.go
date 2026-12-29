package worker

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/curtisnewbie/miso/errs"
)

const (
	homeNotGitReason  = "Home Option path is not a Git repository root"
	gitInsideWorkTree = "true"
)

type ticketWorktree struct {
	path   string
	branch string
}

func workerGitCommand(directory string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", append([]string{"-C", directory}, args...)...)
	cmd.Env = spawn.GitCommandEnv(os.Environ())
	return cmd
}

func gitCommandOutput(directory string, args ...string) (string, error) {
	out, err := workerGitCommand(directory, args...).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func isGitWorktreeRoot(path string) bool {
	inside, err := gitCommandOutput(path, "rev-parse", "--is-inside-work-tree")
	if err != nil || inside != gitInsideWorkTree {
		return false
	}
	top, err := gitCommandOutput(path, "rev-parse", "--path-format=absolute", "--show-toplevel")
	if err != nil || top == "" {
		return false
	}
	want, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false
	}
	got, err := filepath.EvalSymlinks(top)
	if err != nil {
		return false
	}
	return filepath.Clean(want) == filepath.Clean(got)
}

func ticketShortId(ticketId string) string {
	if len(ticketId) > 8 {
		return ticketId[len(ticketId)-8:]
	}
	return ticketId
}

func ticketWorktreeFor(homePath, ticketId string) ticketWorktree {
	homePath = filepath.Clean(strings.TrimSpace(homePath))
	shortId := ticketShortId(ticketId)
	return ticketWorktree{
		path:   filepath.Join(filepath.Dir(homePath), filepath.Base(homePath)+"-worker-"+shortId),
		branch: "ticket-" + shortId,
	}
}

func createTicketWorktree(opt homeoption.HomeOption, ticketId string) (ticketWorktree, error) {
	homePath := strings.TrimSpace(opt.AbsolutePath)
	worktree := ticketWorktreeFor(homePath, ticketId)
	if _, err := os.Stat(worktree.path); err == nil {
		return ticketWorktree{}, errs.NewErrf("ticket worktree path %s already exists", worktree.path)
	} else if !os.IsNotExist(err) {
		return ticketWorktree{}, errs.Wrapf(err, "failed to check ticket worktree path %s", worktree.path)
	}
	out, err := workerGitCommand(homePath, "worktree", "add", "-b", worktree.branch, worktree.path, "HEAD").CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return ticketWorktree{}, errs.Wrapf(err, "failed to create ticket worktree %s on branch %s: %s", worktree.path, worktree.branch, detail)
		}
		return ticketWorktree{}, errs.Wrapf(err, "failed to create ticket worktree %s on branch %s", worktree.path, worktree.branch)
	}
	return worktree, nil
}
