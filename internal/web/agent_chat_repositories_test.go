// Seam: web HTTP handlers — POST /ticket/agent-chats/repositories through the miso gin router
// with a temporary SQLite database and real temporary Git repositories.
package web

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type agentChatRepositoriesData struct {
	SessionId    string `json:"sessionId"`
	Repositories []struct {
		Directory string `json:"directory"`
		Name      string `json:"name"`
	} `json:"repositories"`
}

var webGitRepositoryEnvVars = map[string]bool{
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

func webGitCommandEnv(env []string) []string {
	cleaned := make([]string, 0, len(env))
	for _, pair := range env {
		name, _, ok := strings.Cut(pair, "=")
		if ok && webGitRepositoryEnvVars[name] {
			continue
		}
		cleaned = append(cleaned, pair)
	}
	return cleaned
}

func webRunGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(webGitCommandEnv(os.Environ()),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func webInitGitRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir repo %s: %v", dir, err)
	}
	webRunGit(t, dir, "init", "-q")
	webRunGit(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
}

func webEvalPath(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("eval symlinks %s: %v", path, err)
	}
	return resolved
}

func TestAgentChatRepositoriesEndpointReportsCanonicalRepositoriesAndValidates(t *testing.T) {
	prepare(t)
	engine := newRouter()
	seedWebAgentChat(t, "ses_web_repositories")
	root := t.TempDir()
	repoA := filepath.Join(root, "alpha")
	repoB := filepath.Join(root, "beta")
	webInitGitRepo(t, repoA)
	webInitGitRepo(t, repoB)
	linkedA := filepath.Join(root, "alpha-linked")
	webRunGit(t, repoA, "worktree", "add", "-q", linkedA, "-b", "feature")
	nonGit := filepath.Join(root, "plain")
	if err := os.MkdirAll(nonGit, 0o755); err != nil {
		t.Fatalf("mkdir plain: %v", err)
	}

	body := fmt.Sprintf(`{"sessionId":"  ses_web_repositories  ","directories":[%q,%q]}`, repoB, linkedA)
	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/repositories", body)
	resp := decodeResp[agentChatRepositoriesData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/repositories: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_repositories" {
		t.Fatalf("sessionId = %q, want trimmed ses_web_repositories", resp.Data.SessionId)
	}
	want := []struct {
		directory string
		name      string
	}{
		{webEvalPath(t, repoA), "alpha"},
		{webEvalPath(t, repoB), "beta"},
	}
	if len(resp.Data.Repositories) != len(want) {
		t.Fatalf("repositories = %+v, want %+v", resp.Data.Repositories, want)
	}
	for i := range want {
		got := resp.Data.Repositories[i]
		if got.Directory != want[i].directory || got.Name != want[i].name {
			t.Fatalf("repositories[%d] = %+v, want directory %q name %q", i, got, want[i].directory, want[i].name)
		}
	}
	if !strings.Contains(raw.Body.String(), `"repositories":[`) {
		t.Fatalf("response body = %s, want non-null repositories array", raw.Body.String())
	}

	repeatRaw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/repositories",
		fmt.Sprintf(`{"sessionId":"ses_web_repositories","directories":[%q]}`, repoA))
	repeat := decodeResp[agentChatRepositoriesData](t, repeatRaw)
	if repeat.Error || len(repeat.Data.Repositories) != 2 {
		t.Fatalf("repeat response = %+v, want both stored repositories kept", repeat)
	}

	errorCases := []struct {
		name     string
		body     string
		wantCode string
	}{
		{"blank session", fmt.Sprintf(`{"sessionId":"  ","directories":[%q]}`, repoA), ticket.ErrCodeValidationFailed},
		{"empty directories", `{"sessionId":"ses_web_repositories","directories":[]}`, ticket.ErrCodeValidationFailed},
		{"relative directory", `{"sessionId":"ses_web_repositories","directories":["internal/web"]}`, ticket.ErrCodeValidationFailed},
		{"non-git directory", fmt.Sprintf(`{"sessionId":"ses_web_repositories","directories":[%q]}`, nonGit), ticket.ErrCodeValidationFailed},
		{"unknown session", fmt.Sprintf(`{"sessionId":"ses_web_unknown","directories":[%q]}`, repoA), ticket.ErrCodeAgentChatNotFound},
	}
	for _, c := range errorCases {
		t.Run(c.name, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/repositories", c.body))
			if !resp.Error || resp.ErrorCode != c.wantCode {
				t.Fatalf("response = %+v, want %s", resp, c.wantCode)
			}
		})
	}
	t.Run("git execution failure", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/repositories",
			fmt.Sprintf(`{"sessionId":"ses_web_repositories","directories":[%q]}`, repoA)))
		if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentChatFailed {
			t.Fatalf("response = %+v, want %s", resp, spawn.ErrCodeAgentChatFailed)
		}
	})

	unknownRows, err := ticket.ListAgentChatRepos(miso.EmptyRail(), testDB, "ses_web_unknown")
	if err != nil {
		t.Fatalf("ListAgentChatRepos unknown: %v", err)
	}
	if len(unknownRows) != 0 {
		t.Fatalf("unknown session rows = %+v, want none", unknownRows)
	}
}

func TestAgentChatRepositoriesEndpointFollowsRemoteAccessGate(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	seedWebAgentChat(t, "ses_web_repositories_remote")
	repo := filepath.Join(t.TempDir(), "remote")
	webInitGitRepo(t, repo)
	body := fmt.Sprintf(`{"sessionId":"ses_web_repositories_remote","directories":[%q]}`, repo)

	unauthorized := serveRemote(t, engine, http.MethodPost, "/ticket/agent-chats/repositories", "192.168.1.50:5555", body, nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("remote POST without session status = %d body %q, want 401", unauthorized.Code, unauthorized.Body.String())
	}

	cookie := remoteSessionCookie(t, engine)
	rec := serveRemote(t, engine, http.MethodPost, "/ticket/agent-chats/repositories", "192.168.1.50:5555", body, map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("remote POST with session status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	resp := decodeRemoteResp[agentChatRepositoriesData](t, rec)
	if resp.Error || resp.Data.SessionId != "ses_web_repositories_remote" || len(resp.Data.Repositories) != 1 ||
		resp.Data.Repositories[0].Directory != webEvalPath(t, repo) || resp.Data.Repositories[0].Name != "remote" {
		t.Fatalf("remote response = %+v, want remote repository", resp)
	}
}
