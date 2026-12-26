// Seam: domain report service — exported ReportAgentChatRepositories against temporary SQLite
// and real temporary Git repositories and linked worktrees.
package spawn

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(gitCommandEnv(os.Environ()),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir repo %s: %v", dir, err)
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
}

func evalPath(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("eval symlinks %s: %v", path, err)
	}
	return resolved
}

func seedReportAgentChat(t *testing.T, rail miso.Rail, db *gorm.DB, sessionId string) {
	t.Helper()
	if err := ticket.CreateAttachedAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: sessionId}); err != nil {
		t.Fatalf("create Agent Chat %s: %v", sessionId, err)
	}
}

func TestReportAgentChatRepositoriesResolvesCanonicalRootsDeduplicatesAndOrdersAscending(t *testing.T) {
	rail, db, _, _ := newAgentSpawnFixture(t)
	seedReportAgentChat(t, rail, db, "ses_repo_chat")
	root := t.TempDir()
	repoA := filepath.Join(root, "alpha")
	repoB := filepath.Join(root, "beta")
	initGitRepo(t, repoA)
	initGitRepo(t, repoB)
	linkedA := filepath.Join(root, "alpha-linked")
	runGit(t, repoA, "worktree", "add", "-q", linkedA, "-b", "feature")
	subA := filepath.Join(repoA, "sub", "dir")
	if err := os.MkdirAll(subA, 0o755); err != nil {
		t.Fatalf("mkdir subA: %v", err)
	}
	subB := filepath.Join(repoB, "pkg")
	if err := os.MkdirAll(subB, 0o755); err != nil {
		t.Fatalf("mkdir subB: %v", err)
	}

	res, err := ReportAgentChatRepositories(rail, db, "  ses_repo_chat  ", []string{subB, linkedA, subA})
	if err != nil {
		t.Fatalf("ReportAgentChatRepositories: %v", err)
	}
	if res.SessionId != "ses_repo_chat" {
		t.Fatalf("sessionId = %q, want trimmed ses_repo_chat", res.SessionId)
	}
	if len(res.Repositories) != 2 {
		t.Fatalf("repositories = %+v, want 2 deduplicated repositories", res.Repositories)
	}
	want := []AgentChatRepository{
		{Directory: evalPath(t, repoA), Name: "alpha"},
		{Directory: evalPath(t, repoB), Name: "beta"},
	}
	for i := range want {
		if res.Repositories[i] != want[i] {
			t.Fatalf("repositories[%d] = %+v, want %+v", i, res.Repositories[i], want[i])
		}
	}
}

func TestReportAgentChatRepositoriesIgnoresInheritedGitEnvironment(t *testing.T) {
	rail, db, _, _ := newAgentSpawnFixture(t)
	seedReportAgentChat(t, rail, db, "ses_repo_env")
	root := t.TempDir()
	foreign := filepath.Join(root, "foreign")
	target := filepath.Join(root, "target")
	initGitRepo(t, foreign)
	initGitRepo(t, target)
	t.Setenv("GIT_DIR", filepath.Join(foreign, ".git"))
	t.Setenv("GIT_WORK_TREE", foreign)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(foreign, ".git", "index"))

	res, err := ReportAgentChatRepositories(rail, db, "ses_repo_env", []string{target})
	if err != nil {
		t.Fatalf("ReportAgentChatRepositories: %v", err)
	}
	want := AgentChatRepository{Directory: evalPath(t, target), Name: "target"}
	if len(res.Repositories) != 1 || res.Repositories[0] != want {
		t.Fatalf("repositories = %+v, want %+v", res.Repositories, want)
	}
}

func TestReportAgentChatRepositoriesIsAdditiveAndIdempotentKeepingFirstCreatedAt(t *testing.T) {
	rail, db, _, _ := newAgentSpawnFixture(t)
	seedReportAgentChat(t, rail, db, "ses_repo_idempotent")
	root := t.TempDir()
	repoA := filepath.Join(root, "alpha")
	repoB := filepath.Join(root, "beta")
	initGitRepo(t, repoA)
	initGitRepo(t, repoB)
	linkedA := filepath.Join(root, "alpha-linked")
	runGit(t, repoA, "worktree", "add", "-q", linkedA, "-b", "feature")

	first, err := ReportAgentChatRepositories(rail, db, "ses_repo_idempotent", []string{repoA})
	if err != nil {
		t.Fatalf("first ReportAgentChatRepositories: %v", err)
	}
	if len(first.Repositories) != 1 || first.Repositories[0].Directory != evalPath(t, repoA) {
		t.Fatalf("first repositories = %+v, want alpha", first.Repositories)
	}
	rowsBefore, err := ticket.ListAgentChatRepos(rail, db, "ses_repo_idempotent")
	if err != nil || len(rowsBefore) != 1 {
		t.Fatalf("rows before = %+v err=%v, want 1", rowsBefore, err)
	}
	firstCreatedAt := rowsBefore[0].CreatedAt
	time.Sleep(5 * time.Millisecond)

	second, err := ReportAgentChatRepositories(rail, db, "ses_repo_idempotent", []string{linkedA, repoB})
	if err != nil {
		t.Fatalf("second ReportAgentChatRepositories: %v", err)
	}
	wantSecond := []AgentChatRepository{
		{Directory: evalPath(t, repoA), Name: "alpha"},
		{Directory: evalPath(t, repoB), Name: "beta"},
	}
	if len(second.Repositories) != len(wantSecond) {
		t.Fatalf("second repositories = %+v, want %+v", second.Repositories, wantSecond)
	}
	for i := range wantSecond {
		if second.Repositories[i] != wantSecond[i] {
			t.Fatalf("second repositories[%d] = %+v, want %+v", i, second.Repositories[i], wantSecond[i])
		}
	}

	third, err := ReportAgentChatRepositories(rail, db, "ses_repo_idempotent", []string{repoA})
	if err != nil {
		t.Fatalf("third ReportAgentChatRepositories: %v", err)
	}
	if len(third.Repositories) != 2 {
		t.Fatalf("third repositories = %+v, want both stored repositories kept", third.Repositories)
	}
	rowsAfter, err := ticket.ListAgentChatRepos(rail, db, "ses_repo_idempotent")
	if err != nil || len(rowsAfter) != 2 {
		t.Fatalf("rows after = %+v err=%v, want 2", rowsAfter, err)
	}
	if !rowsAfter[0].CreatedAt.Equal(firstCreatedAt.Time) {
		t.Fatalf("alpha createdAt = %v, want preserved %v", rowsAfter[0].CreatedAt, firstCreatedAt)
	}
}

func TestReportAgentChatRepositoriesRejectsInvalidDirectoriesAtomically(t *testing.T) {
	root := t.TempDir()
	validRepo := filepath.Join(root, "valid")
	initGitRepo(t, validRepo)
	file := filepath.Join(root, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	nonGit := filepath.Join(root, "plain")
	if err := os.MkdirAll(nonGit, 0o755); err != nil {
		t.Fatalf("mkdir plain: %v", err)
	}
	missing := filepath.Join(root, "missing")

	cases := []struct {
		name        string
		sessionId   string
		directories []string
	}{
		{"blank session", "   ", []string{validRepo}},
		{"empty directories", "ses_repo_validation", nil},
		{"blank directory", "ses_repo_validation", []string{validRepo, "   "}},
		{"relative directory", "ses_repo_validation", []string{validRepo, "internal/spawn"}},
		{"missing directory", "ses_repo_validation", []string{validRepo, missing}},
		{"file directory", "ses_repo_validation", []string{validRepo, file}},
		{"non-git directory", "ses_repo_validation", []string{validRepo, nonGit}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, _ := newAgentSpawnFixture(t)
			seedReportAgentChat(t, rail, db, "ses_repo_validation")
			_, err := ReportAgentChatRepositories(rail, db, c.sessionId, c.directories)
			if spawnErrorCode(err) != ErrCodeValidationFailed {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
			}
			rows, err := ticket.ListAgentChatRepos(rail, db, "ses_repo_validation")
			if err != nil {
				t.Fatalf("ListAgentChatRepos: %v", err)
			}
			if len(rows) != 0 {
				t.Fatalf("rows = %+v, want no partial rows written", rows)
			}
		})
	}
}

func TestReportAgentChatRepositoriesRejectsUnknownAndSubagentSessions(t *testing.T) {
	rail, db, _, _ := newAgentSpawnFixture(t)
	seedReportAgentChat(t, rail, db, "ses_repo_root")
	root := t.TempDir()
	repo := filepath.Join(root, "alpha")
	initGitRepo(t, repo)

	for _, sessionId := range []string{"ses_repo_subagent", "ses_missing"} {
		_, err := ReportAgentChatRepositories(rail, db, sessionId, []string{repo})
		if spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
			t.Fatalf("session %s error = %v (code %q), want %s", sessionId, err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
		}
		rows, err := ticket.ListAgentChatRepos(rail, db, sessionId)
		if err != nil {
			t.Fatalf("ListAgentChatRepos %s: %v", sessionId, err)
		}
		if len(rows) != 0 {
			t.Fatalf("rows for %s = %+v, want none", sessionId, rows)
		}
	}
	rootRows, err := ticket.ListAgentChatRepos(rail, db, "ses_repo_root")
	if err != nil {
		t.Fatalf("ListAgentChatRepos root: %v", err)
	}
	if len(rootRows) != 0 {
		t.Fatalf("root rows = %+v, want none from rejected child session", rootRows)
	}

	res, err := ReportAgentChatRepositories(rail, db, "ses_repo_root", []string{repo})
	if err != nil || len(res.Repositories) != 1 {
		t.Fatalf("root report = %+v err=%v, want one repository", res, err)
	}
}

func TestReportAgentChatRepositoriesMapsGitExecutionFailureToAgentChatFailed(t *testing.T) {
	rail, db, _, _ := newAgentSpawnFixture(t)
	seedReportAgentChat(t, rail, db, "ses_repo_git_fail")
	repo := filepath.Join(t.TempDir(), "alpha")
	initGitRepo(t, repo)
	t.Setenv("PATH", t.TempDir())

	_, err := ReportAgentChatRepositories(rail, db, "ses_repo_git_fail", []string{repo})
	if spawnErrorCode(err) != ErrCodeAgentChatFailed {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFailed)
	}
	rows, listErr := ticket.ListAgentChatRepos(rail, db, "ses_repo_git_fail")
	if listErr != nil {
		t.Fatalf("ListAgentChatRepos: %v", listErr)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %+v, want none", rows)
	}
}
