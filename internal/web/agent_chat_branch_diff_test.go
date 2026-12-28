// Seam: web HTTP handlers — GET /ticket/agent-chats/diff/repositories and
// GET /ticket/agent-chats/diff/branch through the miso gin router with temporary SQLite and real
// temporary Git repositories.
package web

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

type agentChatDiffRepositoriesData struct {
	Repositories []struct {
		Directory     string   `json:"directory"`
		Name          string   `json:"name"`
		CurrentBranch string   `json:"currentBranch"`
		Branches      []string `json:"branches"`
	} `json:"repositories"`
}

func TestAgentChatDiffRepositoriesEndpointReturnsHomeAndReportedRepositoriesAndValidates(t *testing.T) {
	db := prepare(t)
	t.Setenv("HOME", t.TempDir())
	engine := newRouter()
	rail := miso.EmptyRail()
	root := t.TempDir()
	home := root + "/z-home"
	reported := root + "/beta"
	webInitGitRepo(t, home)
	webRunGit(t, home, "branch", "-M", "main")
	webInitGitRepo(t, reported)
	webRunGit(t, reported, "branch", "-M", "main")
	for _, branch := range []string{"zeta", "alpha"} {
		webRunGit(t, home, "branch", branch)
	}
	webRunGit(t, home, "tag", "v1")
	webRunGit(t, home, "update-ref", "refs/remotes/origin/remote-only", "HEAD")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: home}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_web_branch_list", Home: "workspace"}); err != nil {
		t.Fatalf("create home chat: %v", err)
	}
	if err := db.Create(&ticket.AgentChatRepo{
		SessionId: "ses_web_branch_list",
		Directory: webEvalPath(t, reported),
		CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed reported repository: %v", err)
	}
	seedWebAgentChat(t, "ses_web_branch_empty")

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff/repositories?sessionId=ses_web_branch_list", "")
	resp := decodeResp[agentChatDiffRepositoriesData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/diff/repositories: %+v", resp)
	}
	if len(resp.Data.Repositories) != 2 {
		t.Fatalf("repositories = %+v, want home and reported", resp.Data.Repositories)
	}
	first := resp.Data.Repositories[0]
	if first.Directory != webEvalPath(t, home) || first.Name != "z-home" || first.CurrentBranch != "main" ||
		!slices.Equal(first.Branches, []string{"alpha", "main", "zeta"}) {
		t.Fatalf("repositories[0] = %+v, want home z-home on main with sorted local branches", first)
	}
	second := resp.Data.Repositories[1]
	if second.Directory != webEvalPath(t, reported) || second.Name != "beta" || second.CurrentBranch != "main" ||
		!slices.Equal(second.Branches, []string{"main"}) {
		t.Fatalf("repositories[1] = %+v, want reported beta on main", second)
	}
	body := raw.Body.String()
	for _, want := range []string{`"repositories":[`, `"directory":"`, `"name":"z-home"`, `"currentBranch":"main"`, `"branches":["alpha","main","zeta"]`} {
		if !strings.Contains(body, want) {
			t.Fatalf("response body = %s, want %s", body, want)
		}
	}

	emptyRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff/repositories?sessionId=ses_web_branch_empty", "")
	empty := decodeResp[agentChatDiffRepositoriesData](t, emptyRaw)
	if empty.Error {
		t.Fatalf("empty GET /ticket/agent-chats/diff/repositories: %+v", empty)
	}
	if empty.Data.Repositories == nil || len(empty.Data.Repositories) != 0 {
		t.Fatalf("empty repositories = %#v, want empty array", empty.Data.Repositories)
	}
	if !strings.Contains(emptyRaw.Body.String(), `"repositories":[]`) {
		t.Fatalf("empty response body = %s, want repositories empty array", emptyRaw.Body.String())
	}

	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff/repositories", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("missing sessionId = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff/repositories?sessionId=%20%20", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank sessionId = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff/repositories?sessionId=ses_unknown", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}
}

func TestAgentChatDiffRepositoriesEndpointIncludesAttachedTicketHomeWithoutReport(t *testing.T) {
	db := prepare(t)
	t.Setenv("HOME", t.TempDir())
	engine := newRouter()
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "ticket-repo")
	webInitGitRepo(t, repo)
	webRunGit(t, repo, "branch", "-M", "main")
	webRunGit(t, repo, "branch", "feature")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: repo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	sessionId := "ses_web_attached_home"
	if err := ticket.CreateAttachedAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: sessionId}); err != nil {
		t.Fatalf("create attached chat: %v", err)
	}
	attached, err := ticket.Create(rail, db, ticket.CreateParam{Title: "attached", Home: "workspace", Description: "d", Status: ticket.StatusReady})
	if err != nil {
		t.Fatalf("create attached ticket: %v", err)
	}
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{attached.RecordId}, Agent: spawn.AgentOpencode, SessionId: sessionId,
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff/repositories?sessionId="+sessionId, "")
	resp := decodeResp[agentChatDiffRepositoriesData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/diff/repositories: %+v", resp)
	}
	dir := webEvalPath(t, repo)
	if len(resp.Data.Repositories) != 1 {
		t.Fatalf("repositories = %+v, want attached ticket Home repository only", resp.Data.Repositories)
	}
	first := resp.Data.Repositories[0]
	if first.Directory != dir || first.Name != "ticket-repo" || !slices.Equal(first.Branches, []string{"feature", "main"}) {
		t.Fatalf("repositories[0] = %+v, want canonical attached ticket Home repository", first)
	}
	branchPath := webBranchDiffPath("/ticket/agent-chats/diff/branch", map[string]string{
		"sessionId": sessionId,
		"directory": dir,
		"base":      "main",
		"target":    "feature",
	})
	branchResp := decodeResp[agentChatDiffData](t, serve(t, engine, http.MethodGet, branchPath, ""))
	if branchResp.Error {
		t.Fatalf("GET /ticket/agent-chats/diff/branch on attached ticket Home repository: %+v", branchResp)
	}
}

func TestAgentChatDiffRepositoriesEndpointFallsBackToOpenCodeSessionLocation(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "opencode-repo")
	webInitGitRepo(t, repo)
	webRunGit(t, repo, "branch", "-M", "main")
	webRunGit(t, repo, "branch", "feature")
	sessionId := "ses_web_opencode_location"
	if err := ticket.CreateAttachedAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: sessionId}); err != nil {
		t.Fatalf("create attached chat: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: repo}}
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff/repositories?sessionId="+sessionId, "")
	resp := decodeResp[agentChatDiffRepositoriesData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/diff/repositories: %+v", resp)
	}
	dir := webEvalPath(t, repo)
	if len(resp.Data.Repositories) != 1 {
		t.Fatalf("repositories = %+v, want OpenCode session location repository only", resp.Data.Repositories)
	}
	first := resp.Data.Repositories[0]
	if first.Directory != dir || first.Name != "opencode-repo" || !slices.Equal(first.Branches, []string{"feature", "main"}) {
		t.Fatalf("repositories[0] = %+v, want canonical OpenCode session location repository", first)
	}
	branchPath := webBranchDiffPath("/ticket/agent-chats/diff/branch", map[string]string{
		"sessionId": sessionId,
		"directory": dir,
		"base":      "main",
		"target":    "feature",
	})
	branchResp := decodeResp[agentChatDiffData](t, serve(t, engine, http.MethodGet, branchPath, ""))
	if branchResp.Error {
		t.Fatalf("GET /ticket/agent-chats/diff/branch on OpenCode session location repository: %+v", branchResp)
	}
}

func writeWebBranchDiffFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func webBranchDiffPath(base string, params map[string]string) string {
	query := url.Values{}
	for key, value := range params {
		query.Set(key, value)
	}
	if len(query) == 0 {
		return base
	}
	return base + "?" + query.Encode()
}

func TestAgentChatBranchDiffEndpointReturnsCommittedFilesAndValidates(t *testing.T) {
	db := prepare(t)
	t.Setenv("HOME", t.TempDir())
	engine := newRouter()
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "project")
	webInitGitRepo(t, repo)
	webRunGit(t, repo, "branch", "-M", "main")
	writeWebBranchDiffFile(t, repo, "a.txt", "base\n")
	webRunGit(t, repo, "add", "-A")
	webRunGit(t, repo, "commit", "-q", "-m", "base")
	webRunGit(t, repo, "checkout", "-q", "-b", "feature")
	writeWebBranchDiffFile(t, repo, "a.txt", "changed\n")
	writeWebBranchDiffFile(t, repo, "new file.txt", "new\n")
	webRunGit(t, repo, "add", "-A")
	webRunGit(t, repo, "commit", "-q", "-m", "feature")
	webRunGit(t, repo, "checkout", "-q", "main")
	writeWebBranchDiffFile(t, repo, "a.txt", "working tree\n")
	writeWebBranchDiffFile(t, repo, "untracked.txt", "untracked\n")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: repo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_web_branch_diff", Home: "workspace"}); err != nil {
		t.Fatalf("create home chat: %v", err)
	}
	unassociated := filepath.Join(root, "other")
	webInitGitRepo(t, unassociated)
	webRunGit(t, unassociated, "branch", "-M", "main")
	webRunGit(t, unassociated, "branch", "feature")
	dir := webEvalPath(t, repo)

	path := webBranchDiffPath("/ticket/agent-chats/diff/branch", map[string]string{
		"sessionId": "ses_web_branch_diff",
		"directory": dir,
		"base":      "main",
		"target":    "feature",
	})
	raw := serve(t, engine, http.MethodGet, path, "")
	resp := decodeResp[agentChatDiffData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/diff/branch: %+v", resp)
	}
	if len(resp.Data.Files) != 2 {
		t.Fatalf("files = %+v, want 2", resp.Data.Files)
	}
	first := resp.Data.Files[0]
	if first.File != "a.txt" || first.Additions != 1 || first.Deletions != 1 || first.Status != "modified" || first.StatusLabel != "Modified" ||
		!strings.Contains(first.Patch, "-base") || !strings.Contains(first.Patch, "+changed") || strings.Contains(first.Patch, "working tree") {
		t.Fatalf("files[0] = %+v, want modified a.txt patch", first)
	}
	second := resp.Data.Files[1]
	if second.File != "new file.txt" || second.Additions != 1 || second.Deletions != 0 || second.Status != "added" || second.StatusLabel != "Added" {
		t.Fatalf("files[1] = %+v, want added new file.txt", second)
	}
	body := raw.Body.String()
	for _, want := range []string{`"files":[`, `"file":"a.txt"`, `"file":"new file.txt"`, `"additions":1`, `"deletions":1`, `"status":"modified"`, `"statusLabel":"Modified"`, `"statusLabel":"Added"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("response body = %s, want %s", body, want)
		}
	}

	emptyPath := webBranchDiffPath("/ticket/agent-chats/diff/branch", map[string]string{
		"sessionId": "ses_web_branch_diff",
		"directory": dir,
		"base":      "main",
		"target":    "main",
	})
	emptyRaw := serve(t, engine, http.MethodGet, emptyPath, "")
	empty := decodeResp[agentChatDiffData](t, emptyRaw)
	if empty.Error || empty.Data.Files == nil || len(empty.Data.Files) != 0 {
		t.Fatalf("base==target files = %+v, want non-null empty array", empty)
	}
	if !strings.Contains(emptyRaw.Body.String(), `"files":[]`) {
		t.Fatalf("base==target body = %s, want files empty array", emptyRaw.Body.String())
	}

	errorCases := []struct {
		name     string
		params   map[string]string
		wantCode string
	}{
		{name: "blank sessionId", params: map[string]string{"sessionId": "  ", "directory": dir, "base": "main", "target": "feature"}, wantCode: ticket.ErrCodeValidationFailed},
		{name: "unknown chat", params: map[string]string{"sessionId": "ses_unknown", "directory": dir, "base": "main", "target": "feature"}, wantCode: ticket.ErrCodeAgentChatNotFound},
		{name: "blank directory", params: map[string]string{"sessionId": "ses_web_branch_diff", "directory": "  ", "base": "main", "target": "feature"}, wantCode: ticket.ErrCodeValidationFailed},
		{name: "blank base", params: map[string]string{"sessionId": "ses_web_branch_diff", "directory": dir, "base": "  ", "target": "feature"}, wantCode: ticket.ErrCodeValidationFailed},
		{name: "blank target", params: map[string]string{"sessionId": "ses_web_branch_diff", "directory": dir, "base": "main", "target": "  "}, wantCode: ticket.ErrCodeValidationFailed},
		{name: "unassociated directory", params: map[string]string{"sessionId": "ses_web_branch_diff", "directory": webEvalPath(t, unassociated), "base": "main", "target": "feature"}, wantCode: ticket.ErrCodeValidationFailed},
		{name: "missing branch", params: map[string]string{"sessionId": "ses_web_branch_diff", "directory": dir, "base": "main", "target": "missing"}, wantCode: ticket.ErrCodeValidationFailed},
	}
	for _, c := range errorCases {
		t.Run(c.name, func(t *testing.T) {
			rec := serve(t, engine, http.MethodGet, webBranchDiffPath("/ticket/agent-chats/diff/branch", c.params), "")
			resp := decodeResp[any](t, rec)
			if !resp.Error || resp.ErrorCode != c.wantCode {
				t.Fatalf("response = %+v, want %s", resp, c.wantCode)
			}
		})
	}
	t.Run("missing all parameters", func(t *testing.T) {
		resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/diff/branch", ""))
		if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
			t.Fatalf("response = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
		}
	})
}

func TestAgentChatBranchDiffEndpointsFollowRemoteAccessGate(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	db := testDB
	engine := newRouter()
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "project")
	webInitGitRepo(t, repo)
	webRunGit(t, repo, "branch", "-M", "main")
	writeWebBranchDiffFile(t, repo, "a.txt", "base\n")
	webRunGit(t, repo, "add", "-A")
	webRunGit(t, repo, "commit", "-q", "-m", "base")
	webRunGit(t, repo, "checkout", "-q", "-b", "feature")
	writeWebBranchDiffFile(t, repo, "a.txt", "remote\n")
	webRunGit(t, repo, "add", "-A")
	webRunGit(t, repo, "commit", "-q", "-m", "feature")
	webRunGit(t, repo, "checkout", "-q", "main")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: repo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_web_branch_remote", Home: "workspace"}); err != nil {
		t.Fatalf("create home chat: %v", err)
	}
	dir := webEvalPath(t, repo)
	reposPath := "/ticket/agent-chats/diff/repositories?sessionId=ses_web_branch_remote"
	branchPath := webBranchDiffPath("/ticket/agent-chats/diff/branch", map[string]string{
		"sessionId": "ses_web_branch_remote",
		"directory": dir,
		"base":      "main",
		"target":    "feature",
	})

	for _, path := range []string{reposPath, branchPath} {
		unauthorized := serveRemote(t, engine, http.MethodGet, path, "192.168.1.50:5555", "", nil)
		if unauthorized.Code != http.StatusUnauthorized {
			t.Fatalf("remote GET %s without session status = %d body %q, want 401", path, unauthorized.Code, unauthorized.Body.String())
		}
	}
	cookie := remoteSessionCookie(t, engine)
	reposRec := serveRemote(t, engine, http.MethodGet, reposPath, "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if reposRec.Code != http.StatusOK {
		t.Fatalf("remote GET repositories with session status = %d body %q, want 200", reposRec.Code, reposRec.Body.String())
	}
	reposResp := decodeRemoteResp[agentChatDiffRepositoriesData](t, reposRec)
	if reposResp.Error || len(reposResp.Data.Repositories) != 1 || reposResp.Data.Repositories[0].Name != "project" ||
		!slices.Equal(reposResp.Data.Repositories[0].Branches, []string{"feature", "main"}) {
		t.Fatalf("remote repositories = %+v, want project with feature/main branches", reposResp)
	}
	branchRec := serveRemote(t, engine, http.MethodGet, branchPath, "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if branchRec.Code != http.StatusOK {
		t.Fatalf("remote GET branch with session status = %d body %q, want 200", branchRec.Code, branchRec.Body.String())
	}
	branchResp := decodeRemoteResp[agentChatDiffData](t, branchRec)
	if branchResp.Error || len(branchResp.Data.Files) != 1 || branchResp.Data.Files[0].File != "a.txt" ||
		branchResp.Data.Files[0].StatusLabel != "Modified" || branchResp.Data.Files[0].Additions != 1 || branchResp.Data.Files[0].Deletions != 1 {
		t.Fatalf("remote files = %+v, want modified a.txt", branchResp)
	}
}
