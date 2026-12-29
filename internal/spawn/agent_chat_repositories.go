package spawn

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	gitBooleanTrue        = "true"
	gitWorktreeListPrefix = "worktree "
)

var gitRepositoryEnvVars = map[string]bool{
	"GIT_DIR":                          true,
	"GIT_WORK_TREE":                    true,
	"GIT_INDEX_FILE":                   true,
	"GIT_COMMON_DIR":                   true,
	"GIT_OBJECT_DIRECTORY":             true,
	"GIT_ALTERNATE_OBJECT_DIRECTORIES": true,
	"GIT_NAMESPACE":                    true,
	"GIT_CEILING_DIRECTORIES":          true,
	"GIT_PREFIX":                       true,
	"GIT_SHALLOW_FILE":                 true,
	"GIT_GRAFT_FILE":                   true,
	"GIT_QUARANTINE_PATH":              true,
	"GIT_REPLACE_REF_BASE":             true,
}

func gitCommandEnv(env []string) []string {
	return GitCommandEnv(env)
}

func GitCommandEnv(env []string) []string {
	cleaned := make([]string, 0, len(env))
	for _, pair := range env {
		name, _, ok := strings.Cut(pair, "=")
		if ok && gitRepositoryEnvVars[name] {
			continue
		}
		cleaned = append(cleaned, pair)
	}
	return cleaned
}

type AgentChatRepository struct {
	Directory string `json:"directory"`
	Name      string `json:"name"`
}

type AgentChatRepositoriesResult struct {
	SessionId    string                `json:"sessionId"`
	Repositories []AgentChatRepository `json:"repositories"`
}

func ReportAgentChatRepositories(rail miso.Rail, db *gorm.DB, sessionId string, directories []string) (AgentChatRepositoriesResult, error) {
	id, err := requireAgentChatSessionId(sessionId)
	if err != nil {
		return AgentChatRepositoriesResult{}, err
	}
	if len(directories) == 0 {
		return AgentChatRepositoriesResult{}, codedErr(ErrCodeValidationFailed, "At least one directory is required")
	}
	canonical := make([]string, 0, len(directories))
	seen := make(map[string]bool)
	for _, raw := range directories {
		directory, commonDir, err := resolveReportedRepository(strings.TrimSpace(raw))
		if err != nil {
			return AgentChatRepositoriesResult{}, err
		}
		if seen[commonDir] {
			continue
		}
		seen[commonDir] = true
		canonical = append(canonical, directory)
	}
	rows, err := ticket.AddAgentChatRepositories(rail, db, id, canonical)
	if err != nil {
		return AgentChatRepositoriesResult{}, err
	}
	repositories := make([]AgentChatRepository, 0, len(rows))
	for _, row := range rows {
		repositories = append(repositories, AgentChatRepository{
			Directory: row.Directory,
			Name:      filepath.Base(row.Directory),
		})
	}
	return AgentChatRepositoriesResult{SessionId: id, Repositories: repositories}, nil
}

func resolveReportedRepository(directory string) (string, string, error) {
	if directory == "" {
		return "", "", codedErr(ErrCodeValidationFailed, "Directory is required")
	}
	if !filepath.IsAbs(directory) {
		return "", "", codedErr(ErrCodeValidationFailed, "Directory %q is not absolute", directory)
	}
	info, err := os.Stat(directory)
	if err != nil {
		return "", "", codedWrapErr(ErrCodeValidationFailed, err, "Directory %q is invalid: %v", directory, err)
	}
	if !info.IsDir() {
		return "", "", codedErr(ErrCodeValidationFailed, "Directory %q is not a directory", directory)
	}
	isWorkTree, err := gitOutput(directory, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return "", "", err
	}
	if isWorkTree != gitBooleanTrue {
		return "", "", codedErr(ErrCodeValidationFailed, "Directory %q is not inside a Git worktree", directory)
	}
	commonDir, err := gitOutput(directory, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", "", err
	}
	list, err := gitOutput(directory, "worktree", "list", "--porcelain")
	if err != nil {
		return "", "", err
	}
	root := ""
	for _, line := range strings.Split(list, "\n") {
		if strings.HasPrefix(line, gitWorktreeListPrefix) {
			root = strings.TrimSpace(strings.TrimPrefix(line, gitWorktreeListPrefix))
			break
		}
	}
	if root == "" {
		return "", "", codedErr(ErrCodeValidationFailed, "Directory %q has no Git worktree root", directory)
	}
	return filepath.Clean(root), filepath.Clean(commonDir), nil
}

func gitOutput(directory string, args ...string) (string, error) {
	out, err := gitRawOutput(directory, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func gitRawOutput(directory string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", directory}, args...)...)
	cmd.Env = gitCommandEnv(os.Environ())
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && gitDirectoryError(string(exitErr.Stderr)) {
			return "", codedErr(ErrCodeValidationFailed, "Directory %q is not inside a Git repository", directory)
		}
		return "", codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to run git in %q", directory)
	}
	return string(out), nil
}

func gitDirectoryError(stderr string) bool {
	lower := strings.ToLower(stderr)
	return strings.Contains(lower, "not a git repository") ||
		strings.Contains(lower, "cannot change to") ||
		strings.Contains(lower, "no such file or directory")
}
