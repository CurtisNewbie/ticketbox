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

func gitCommonDir(directory string) (string, error) {
	out, err := gitCommandOutput(directory, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	if out == "" {
		return "", errs.NewErrf("git repository %s has no common directory", directory)
	}
	resolved, err := filepath.EvalSymlinks(out)
	if err != nil {
		return "", err
	}
	return filepath.Clean(resolved), nil
}

func matchingTicketWorktree(homePath string, worktree ticketWorktree) bool {
	if !isGitWorktreeRoot(worktree.path) {
		return false
	}
	homeCommon, err := gitCommonDir(homePath)
	if err != nil {
		return false
	}
	worktreeCommon, err := gitCommonDir(worktree.path)
	if err != nil || worktreeCommon != homeCommon {
		return false
	}
	branch, err := gitCommandOutput(worktree.path, "symbolic-ref", "--short", "-q", "HEAD")
	if err != nil || branch != worktree.branch {
		return false
	}
	return true
}

func localBranchExists(homePath, branch string) bool {
	return workerGitCommand(homePath, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch).Run() == nil
}

func addTicketWorktree(homePath string, worktree ticketWorktree, args ...string) (ticketWorktree, error) {
	out, err := workerGitCommand(homePath, append([]string{"worktree", "add"}, args...)...).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return ticketWorktree{}, errs.Wrapf(err, "failed to create ticket worktree %s on branch %s: %s", worktree.path, worktree.branch, detail)
		}
		return ticketWorktree{}, errs.Wrapf(err, "failed to create ticket worktree %s on branch %s", worktree.path, worktree.branch)
	}
	return worktree, nil
}

func createTicketWorktree(opt homeoption.HomeOption, ticketId string) (ticketWorktree, error) {
	homePath := strings.TrimSpace(opt.AbsolutePath)
	worktree := ticketWorktreeFor(homePath, ticketId)
	if _, err := os.Stat(worktree.path); err == nil {
		if !matchingTicketWorktree(homePath, worktree) {
			return ticketWorktree{}, errs.NewErrf("ticket worktree path %s already exists", worktree.path)
		}
		return worktree, nil
	} else if !os.IsNotExist(err) {
		return ticketWorktree{}, errs.Wrapf(err, "failed to check ticket worktree path %s", worktree.path)
	}
	if localBranchExists(homePath, worktree.branch) {
		return addTicketWorktree(homePath, worktree, worktree.path, worktree.branch)
	}
	return addTicketWorktree(homePath, worktree, "-b", worktree.branch, worktree.path, "HEAD")
}
