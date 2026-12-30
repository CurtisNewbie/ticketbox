// Seam: domain branch diff service — exported ListAgentChatRepositories and GetAgentChatBranchDiff
// against temporary SQLite, real temporary Git repositories and linked worktrees, and Home Options.
package spawn

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func newBranchDiffFixture(t *testing.T) (miso.Rail, *gorm.DB) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	rail, db, _, _ := newAgentSpawnFixture(t)
	return rail, db
}

func initBranchDiffRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir repo %s: %v", dir, err)
	}
	runGit(t, dir, "init", "-q", "-b", "main")
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
}

func TestListAgentChatRepositoriesValidatesSessionAndReturnsEmptyList(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	seedAgentChatRow(t, db, "ses_branch_chat")

	if _, err := ListAgentChatRepositories(rail, db, "  "); spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank session err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
	if _, err := ListAgentChatRepositories(rail, db, "ses_unknown"); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat err = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
	}

	got, err := ListAgentChatRepositories(rail, db, "ses_branch_chat")
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	if got.Repositories == nil || len(got.Repositories) != 0 {
		t.Fatalf("repositories = %#v, want non-nil empty array", got.Repositories)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal repositories: %v", err)
	}
	if string(raw) != `{"repositories":[]}` {
		t.Fatalf("repositories JSON = %s, want {\"repositories\":[]}", raw)
	}
}

func recordBranchDiffAttachments(t *testing.T, rail miso.Rail, db *gorm.DB, sessionId string, ticketIds ...string) {
	t.Helper()
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: ticketIds, Agent: AgentOpencode, SessionId: sessionId,
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
}

func seedBranchDiffChat(t *testing.T, db *gorm.DB, sessionId, home string) {
	t.Helper()
	if err := db.Create(&ticket.AgentChat{
		RecordId:  idutil.New(),
		SessionId: sessionId,
		Agent:     AgentOpencode,
		Home:      home,
		CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed Agent Chat %s: %v", sessionId, err)
	}
}

func attachBranchDiffTicket(t *testing.T, rail miso.Rail, db *gorm.DB, sessionId, home string) ticket.Entry {
	t.Helper()
	created := createPagingHomeTicket(t, rail, db, "attached", home)
	recordBranchDiffAttachments(t, rail, db, sessionId, created.RecordId)
	return created
}

func TestListAgentChatRepositoriesUsesAttachedTicketHomeWithoutReport(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	repo := filepath.Join(t.TempDir(), "ticket-repo")
	initBranchDiffRepo(t, repo)
	runGit(t, repo, "branch", "feature")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "ticketbox", AbsolutePath: repo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	sessionId := "ses_attached_home"
	if err := ticket.CreateAttachedAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: sessionId}); err != nil {
		t.Fatalf("create attached chat: %v", err)
	}
	attachBranchDiffTicket(t, rail, db, sessionId, "ticketbox")

	got, err := ListAgentChatRepositories(rail, db, sessionId)
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	want := []AgentChatBranchRepository{
		{Directory: evalPath(t, repo), Name: "ticket-repo", Branches: []string{"feature", "main"}},
	}
	if len(got.Repositories) != len(want) || got.Repositories[0].Directory != want[0].Directory ||
		got.Repositories[0].Name != want[0].Name || !slices.Equal(got.Repositories[0].Branches, want[0].Branches) {
		t.Fatalf("repositories = %+v, want %+v", got.Repositories, want)
	}

	if _, err := GetAgentChatBranchDiff(rail, db, sessionId, evalPath(t, repo), "main", "feature"); err != nil {
		t.Fatalf("GetAgentChatBranchDiff on attached ticket Home repository: %v", err)
	}
}

func newBranchDiffOpenCode(t *testing.T) *fakeAgentChatOpenCode {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	oc := newFakeAgentChatOpenCode(t)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	return oc
}

func TestListAgentChatRepositoriesFallsBackToOpenCodeSessionLocationWhenNoHomeResolves(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	oc := newBranchDiffOpenCode(t)
	root := t.TempDir()
	plain := filepath.Join(root, "plain")
	plainTwo := filepath.Join(root, "plain-two")
	for _, dir := range []string{plain, plainTwo} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	for _, param := range []homeoption.CreateParam{
		{Name: "broken", AbsolutePath: plain},
		{Name: "broken-two", AbsolutePath: plainTwo},
	} {
		if _, err := homeoption.Create(rail, db, param); err != nil {
			t.Fatalf("create home option %s: %v", param.Name, err)
		}
	}
	repo := filepath.Join(root, "fallback")
	initBranchDiffRepo(t, repo)
	runGit(t, repo, "branch", "feature")
	linked := filepath.Join(root, "fallback-linked")
	runGit(t, repo, "worktree", "add", "-q", linked, "-b", "linked")
	sub := filepath.Join(linked, "pkg", "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	oc.set(func(f *fakeAgentChatOpenCode) { f.sessionDir = sub })
	sessionId := "ses_fallback_location"
	seedBranchDiffChat(t, db, sessionId, "broken")
	brokenTicket := createPagingHomeTicket(t, rail, db, "broken", "broken")
	brokenTwoTicket := createPagingHomeTicket(t, rail, db, "broken-two", "broken-two")
	recordBranchDiffAttachments(t, rail, db, sessionId, brokenTicket.RecordId, brokenTwoTicket.RecordId)
	fallbackDir := evalPath(t, repo)
	reported := filepath.Join(root, "reported")
	initBranchDiffRepo(t, reported)
	for i, directory := range []string{fallbackDir, evalPath(t, reported)} {
		if err := db.Create(&ticket.AgentChatRepo{
			SessionId: sessionId,
			Directory: directory,
			CreatedAt: atom.WrapTime(time.Now().Add(time.Duration(i) * time.Second)),
		}).Error; err != nil {
			t.Fatalf("seed reported repository %s: %v", directory, err)
		}
	}

	got, err := ListAgentChatRepositories(rail, db, sessionId)
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	want := []AgentChatBranchRepository{
		{Directory: evalPath(t, repo), Name: "fallback", Branches: []string{"feature", "linked", "main"}},
		{Directory: evalPath(t, reported), Name: "reported", Branches: []string{"main"}},
	}
	if len(got.Repositories) != len(want) {
		t.Fatalf("repositories = %+v, want fallback then reported", got.Repositories)
	}
	for i := range want {
		if got.Repositories[i].Directory != want[i].Directory || got.Repositories[i].Name != want[i].Name ||
			!slices.Equal(got.Repositories[i].Branches, want[i].Branches) {
			t.Fatalf("repositories[%d] = %+v, want %+v", i, got.Repositories[i], want[i])
		}
	}
	if _, err := GetAgentChatBranchDiff(rail, db, sessionId, evalPath(t, repo), "main", "feature"); err != nil {
		t.Fatalf("GetAgentChatBranchDiff on OpenCode location fallback repository: %v", err)
	}
}

func TestListAgentChatRepositoriesResolvesCurrentRepositoryFromHomeCandidatesBeforeOpenCode(t *testing.T) {
	t.Run("Home snapshot wins over attached tickets and OpenCode", func(t *testing.T) {
		rail, db := newBranchDiffFixture(t)
		oc := newBranchDiffOpenCode(t)
		root := t.TempDir()
		snapshotRepo := filepath.Join(root, "snapshot")
		attachedRepo := filepath.Join(root, "attached")
		opencodeRepo := filepath.Join(root, "opencode-location")
		for _, dir := range []string{snapshotRepo, attachedRepo, opencodeRepo} {
			initBranchDiffRepo(t, dir)
		}
		oc.set(func(f *fakeAgentChatOpenCode) { f.sessionDir = opencodeRepo })
		for _, param := range []homeoption.CreateParam{
			{Name: "snapshot", AbsolutePath: snapshotRepo},
			{Name: "attached", AbsolutePath: attachedRepo},
		} {
			if _, err := homeoption.Create(rail, db, param); err != nil {
				t.Fatalf("create home option %s: %v", param.Name, err)
			}
		}
		sessionId := "ses_home_snapshot_first"
		if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: sessionId, Home: "snapshot"}); err != nil {
			t.Fatalf("create home chat: %v", err)
		}
		attachBranchDiffTicket(t, rail, db, sessionId, "attached")

		got, err := ListAgentChatRepositories(rail, db, sessionId)
		if err != nil {
			t.Fatalf("ListAgentChatRepositories: %v", err)
		}
		if len(got.Repositories) != 1 || got.Repositories[0].Directory != evalPath(t, snapshotRepo) {
			t.Fatalf("repositories = %+v, want only Home snapshot repository", got.Repositories)
		}
		if requests := oc.snapshotRequests(); len(requests) != 0 {
			t.Fatalf("OpenCode requests = %+v, want none when a Home resolves", requests)
		}
	})

	t.Run("invalid Home candidates fall through to attached ticket Home", func(t *testing.T) {
		rail, db := newBranchDiffFixture(t)
		oc := newBranchDiffOpenCode(t)
		root := t.TempDir()
		plain := filepath.Join(root, "plain")
		if err := os.MkdirAll(plain, 0o755); err != nil {
			t.Fatalf("mkdir plain: %v", err)
		}
		validRepo := filepath.Join(root, "valid")
		initBranchDiffRepo(t, validRepo)
		opencodeRepo := filepath.Join(root, "opencode-location")
		initBranchDiffRepo(t, opencodeRepo)
		oc.set(func(f *fakeAgentChatOpenCode) { f.sessionDir = opencodeRepo })
		if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "plain", AbsolutePath: plain}); err != nil {
			t.Fatalf("create plain home option: %v", err)
		}
		inactive, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "inactive", AbsolutePath: validRepo})
		if err != nil {
			t.Fatalf("create inactive home option: %v", err)
		}
		if _, err := homeoption.Delete(rail, db, inactive.RecordId); err != nil {
			t.Fatalf("delete inactive home option: %v", err)
		}
		if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: validRepo}); err != nil {
			t.Fatalf("create workspace home option: %v", err)
		}
		sessionId := "ses_home_fallthrough"
		seedBranchDiffChat(t, db, sessionId, "plain")
		inactiveTicket := createPagingHomeTicket(t, rail, db, "inactive", "inactive")
		validTicket := createPagingHomeTicket(t, rail, db, "valid", "workspace")
		recordBranchDiffAttachments(t, rail, db, sessionId, inactiveTicket.RecordId, validTicket.RecordId)

		got, err := ListAgentChatRepositories(rail, db, sessionId)
		if err != nil {
			t.Fatalf("ListAgentChatRepositories: %v", err)
		}
		if len(got.Repositories) != 1 || got.Repositories[0].Directory != evalPath(t, validRepo) {
			t.Fatalf("repositories = %+v, want attached ticket Home repository", got.Repositories)
		}
		if requests := oc.snapshotRequests(); len(requests) != 0 {
			t.Fatalf("OpenCode requests = %+v, want none when an attached ticket Home resolves", requests)
		}
	})
}

func TestListAgentChatRepositoriesUsesAgentChatAttachedTicketOrderForHomeCandidates(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	root := t.TempDir()
	repos := map[string]string{
		"first-home":  filepath.Join(root, "first-home"),
		"second-home": filepath.Join(root, "second-home"),
	}
	for name, dir := range repos {
		initBranchDiffRepo(t, dir)
		if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: name, AbsolutePath: dir}); err != nil {
			t.Fatalf("create home option %s: %v", name, err)
		}
	}
	sessionId := "ses_attached_order"
	if err := ticket.CreateAttachedAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: sessionId}); err != nil {
		t.Fatalf("create attached chat: %v", err)
	}
	firstTicket := createPagingHomeTicket(t, rail, db, "first", "first-home")
	secondTicket := createPagingHomeTicket(t, rail, db, "second", "second-home")
	recordBranchDiffAttachments(t, rail, db, sessionId, secondTicket.RecordId, firstTicket.RecordId)
	wantHome := "first-home"
	if secondTicket.RecordId < firstTicket.RecordId {
		wantHome = "second-home"
	}

	got, err := ListAgentChatRepositories(rail, db, sessionId)
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	if len(got.Repositories) != 1 || got.Repositories[0].Directory != evalPath(t, repos[wantHome]) {
		t.Fatalf("repositories = %+v, want first attached ticket Home %q repository", got.Repositories, wantHome)
	}
}

func TestListAgentChatRepositoriesOmitsOpenCodeFallbackFailuresAndKeepsReportedRepositories(t *testing.T) {
	cases := []struct {
		name       string
		service    bool
		status     int
		body       string
		sessionDir func(t *testing.T, root string) string
	}{
		{name: "OpenCode unavailable"},
		{name: "OpenCode server error", service: true, status: http.StatusInternalServerError, body: `{"_tag":"InternalError"}`},
		{name: "OpenCode rejects authentication", service: true, status: http.StatusUnauthorized},
		{name: "OpenCode missing session", service: true, status: http.StatusNotFound, body: `{"_tag":"SessionNotFoundError"}`},
		{name: "blank location", service: true, sessionDir: func(t *testing.T, root string) string { return "" }},
		{name: "relative location", service: true, sessionDir: func(t *testing.T, root string) string { return "relative/path" }},
		{name: "missing location", service: true, sessionDir: func(t *testing.T, root string) string { return filepath.Join(root, "missing") }},
		{name: "file location", service: true, sessionDir: func(t *testing.T, root string) string {
			file := filepath.Join(root, "file.txt")
			if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
				t.Fatalf("write file: %v", err)
			}
			return file
		}},
		{name: "non-Git location", service: true, sessionDir: func(t *testing.T, root string) string {
			plain := filepath.Join(root, "plain")
			if err := os.MkdirAll(plain, 0o755); err != nil {
				t.Fatalf("mkdir plain: %v", err)
			}
			return plain
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db := newBranchDiffFixture(t)
			root := t.TempDir()
			reported := filepath.Join(root, "reported")
			initBranchDiffRepo(t, reported)
			sessionId := "ses_fallback_failure"
			seedAgentChatRow(t, db, sessionId)
			if err := db.Create(&ticket.AgentChatRepo{
				SessionId: sessionId,
				Directory: evalPath(t, reported),
				CreatedAt: atom.Now(),
			}).Error; err != nil {
				t.Fatalf("seed reported repository: %v", err)
			}
			if c.service {
				oc := newBranchDiffOpenCode(t)
				oc.set(func(f *fakeAgentChatOpenCode) {
					f.status = c.status
					f.body = c.body
					if c.sessionDir != nil {
						f.sessionDir = c.sessionDir(t, root)
					}
				})
			}

			got, err := ListAgentChatRepositories(rail, db, sessionId)
			if err != nil {
				t.Fatalf("ListAgentChatRepositories: %v", err)
			}
			if len(got.Repositories) != 1 || got.Repositories[0].Directory != evalPath(t, reported) {
				t.Fatalf("repositories = %+v, want only reported repository", got.Repositories)
			}
		})
	}
}

func TestListAgentChatRepositoriesMapsOpenCodeLocationGitFailureToAgentChatFailed(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	root := t.TempDir()
	repo := filepath.Join(root, "location")
	initBranchDiffRepo(t, repo)
	oc := newBranchDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) { f.sessionDir = repo })
	seedAgentChatRow(t, db, "ses_opencode_git_fail")
	t.Setenv("PATH", t.TempDir())

	_, err := ListAgentChatRepositories(rail, db, "ses_opencode_git_fail")
	if spawnErrorCode(err) != ErrCodeAgentChatFailed {
		t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFailed)
	}
}

func TestListAgentChatRepositoriesListsHomeRepositoryFirstWithSortedLocalBranches(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	repo := filepath.Join(t.TempDir(), "home-repo")
	initBranchDiffRepo(t, repo)
	sub := filepath.Join(repo, "pkg", "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	for _, branch := range []string{"zeta", "alpha", "feature/x"} {
		runGit(t, repo, "branch", branch)
	}
	runGit(t, repo, "tag", "v1")
	runGit(t, repo, "update-ref", "refs/remotes/origin/remote-only", "HEAD")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: sub}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_home_list", Home: "workspace"}); err != nil {
		t.Fatalf("create home chat: %v", err)
	}

	got, err := ListAgentChatRepositories(rail, db, "ses_home_list")
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	if len(got.Repositories) != 1 {
		t.Fatalf("repositories = %+v, want home repository only", got.Repositories)
	}
	want := AgentChatBranchRepository{
		Directory:     evalPath(t, repo),
		Name:          "home-repo",
		CurrentBranch: "main",
		Branches:      []string{"alpha", "feature/x", "main", "zeta"},
	}
	gotRepo := got.Repositories[0]
	if gotRepo.Directory != want.Directory || gotRepo.Name != want.Name ||
		gotRepo.CurrentBranch != want.CurrentBranch || !slices.Equal(gotRepo.Branches, want.Branches) {
		t.Fatalf("home repository = %+v, want %+v", gotRepo, want)
	}
}

func TestListAgentChatRepositoriesCanonicalizesLinkedWorktreeHomeOption(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	root := t.TempDir()
	repo := filepath.Join(root, "main-repo")
	initBranchDiffRepo(t, repo)
	runGit(t, repo, "branch", "feature")
	linked := filepath.Join(root, "linked-worktree")
	runGit(t, repo, "worktree", "add", "-q", linked, "-b", "linked")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: linked}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_linked_home", Home: "workspace"}); err != nil {
		t.Fatalf("create home chat: %v", err)
	}

	got, err := ListAgentChatRepositories(rail, db, "ses_linked_home")
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	want := AgentChatBranchRepository{
		Directory:     evalPath(t, repo),
		Name:          "main-repo",
		CurrentBranch: "main",
		Branches:      []string{"feature", "linked", "main"},
	}
	if len(got.Repositories) != 1 || got.Repositories[0].Directory != want.Directory ||
		got.Repositories[0].Name != want.Name || got.Repositories[0].CurrentBranch != want.CurrentBranch ||
		!slices.Equal(got.Repositories[0].Branches, want.Branches) {
		t.Fatalf("repositories = %+v, want linked worktree canonicalized to %+v", got.Repositories, want)
	}
}

func TestListAgentChatRepositoriesReportsCurrentBranchAndEmptyWhenDetached(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	repo := filepath.Join(t.TempDir(), "checked-out")
	initBranchDiffRepo(t, repo)
	runGit(t, repo, "branch", "feature")
	runGit(t, repo, "checkout", "-q", "feature")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: repo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_current_branch", Home: "workspace"}); err != nil {
		t.Fatalf("create home chat: %v", err)
	}

	got, err := ListAgentChatRepositories(rail, db, "ses_current_branch")
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	if len(got.Repositories) != 1 || got.Repositories[0].CurrentBranch != "feature" ||
		!slices.Equal(got.Repositories[0].Branches, []string{"feature", "main"}) {
		t.Fatalf("repositories = %+v, want current branch feature", got.Repositories)
	}

	runGit(t, repo, "checkout", "-q", "--detach", "HEAD")
	got, err = ListAgentChatRepositories(rail, db, "ses_current_branch")
	if err != nil {
		t.Fatalf("ListAgentChatRepositories detached: %v", err)
	}
	if len(got.Repositories) != 1 || got.Repositories[0].CurrentBranch != "" ||
		!slices.Equal(got.Repositories[0].Branches, []string{"feature", "main"}) {
		t.Fatalf("detached repositories = %+v, want empty current branch", got.Repositories)
	}
}

func TestListAgentChatRepositoriesOrdersReportedRepositoriesByFirstReportTimeThenDirectory(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	seedAgentChatRow(t, db, "ses_reported_order")
	root := t.TempDir()
	repos := make(map[string]string)
	for _, name := range []string{"alpha", "charlie", "delta"} {
		dir := filepath.Join(root, name)
		initBranchDiffRepo(t, dir)
		repos[name] = evalPath(t, dir)
	}
	base := time.Now()
	rows := []struct {
		name string
		at   time.Time
	}{
		{name: "delta", at: base.Add(1 * time.Second)},
		{name: "charlie", at: base.Add(1 * time.Second)},
		{name: "alpha", at: base.Add(2 * time.Second)},
	}
	for _, row := range rows {
		if err := db.Create(&ticket.AgentChatRepo{
			SessionId: "ses_reported_order",
			Directory: repos[row.name],
			CreatedAt: atom.WrapTime(row.at),
		}).Error; err != nil {
			t.Fatalf("seed reported repository %s: %v", row.name, err)
		}
	}

	got, err := ListAgentChatRepositories(rail, db, "ses_reported_order")
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	wantOrder := []string{"charlie", "delta", "alpha"}
	if len(got.Repositories) != len(wantOrder) {
		t.Fatalf("repositories = %+v, want %v", got.Repositories, wantOrder)
	}
	for i, name := range wantOrder {
		want := AgentChatBranchRepository{
			Directory:     repos[name],
			Name:          name,
			CurrentBranch: "main",
			Branches:      []string{"main"},
		}
		if got.Repositories[i].Directory != want.Directory || got.Repositories[i].Name != want.Name ||
			got.Repositories[i].CurrentBranch != want.CurrentBranch || !slices.Equal(got.Repositories[i].Branches, want.Branches) {
			t.Fatalf("repositories[%d] = %+v, want %+v", i, got.Repositories[i], want)
		}
	}
}

func TestListAgentChatRepositoriesDeduplicatesHomeAndReportedRepositoriesByRepository(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	root := t.TempDir()
	homeRepo := filepath.Join(root, "z-home")
	betaRepo := filepath.Join(root, "beta")
	initBranchDiffRepo(t, homeRepo)
	initBranchDiffRepo(t, betaRepo)
	betaLinked := filepath.Join(root, "beta-linked")
	runGit(t, betaRepo, "worktree", "add", "-q", betaLinked, "-b", "feature")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: homeRepo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_dedupe", Home: "workspace"}); err != nil {
		t.Fatalf("create home chat: %v", err)
	}
	base := time.Now()
	rows := []struct {
		directory string
		at        time.Time
	}{
		{directory: evalPath(t, homeRepo), at: base.Add(1 * time.Second)},
		{directory: evalPath(t, betaRepo), at: base.Add(2 * time.Second)},
		{directory: filepath.Join(root, "beta-linked"), at: base.Add(3 * time.Second)},
	}
	for _, row := range rows {
		if err := db.Create(&ticket.AgentChatRepo{
			SessionId: "ses_dedupe",
			Directory: row.directory,
			CreatedAt: atom.WrapTime(row.at),
		}).Error; err != nil {
			t.Fatalf("seed reported repository %s: %v", row.directory, err)
		}
	}

	got, err := ListAgentChatRepositories(rail, db, "ses_dedupe")
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	want := []AgentChatBranchRepository{
		{Directory: evalPath(t, homeRepo), Name: "z-home", Branches: []string{"main"}},
		{Directory: evalPath(t, betaRepo), Name: "beta", Branches: []string{"feature", "main"}},
	}
	if len(got.Repositories) != len(want) {
		t.Fatalf("repositories = %+v, want %+v", got.Repositories, want)
	}
	for i := range want {
		if got.Repositories[i].Directory != want[i].Directory || got.Repositories[i].Name != want[i].Name ||
			!slices.Equal(got.Repositories[i].Branches, want[i].Branches) {
			t.Fatalf("repositories[%d] = %+v, want %+v", i, got.Repositories[i], want[i])
		}
	}
}

func TestListAgentChatRepositoriesOmitsInvalidHomeAndReportedRepositories(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	root := t.TempDir()
	validRepo := filepath.Join(root, "valid")
	initBranchDiffRepo(t, validRepo)
	disappeared := filepath.Join(root, "vanished")
	initBranchDiffRepo(t, disappeared)
	if err := os.RemoveAll(disappeared); err != nil {
		t.Fatalf("remove disappeared repo: %v", err)
	}
	nonGit := filepath.Join(root, "plain")
	if err := os.MkdirAll(nonGit, 0o755); err != nil {
		t.Fatalf("mkdir plain: %v", err)
	}
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "broken", AbsolutePath: nonGit}); err != nil {
		t.Fatalf("create broken home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_omit_invalid", Home: "broken"}); err != nil {
		t.Fatalf("create chat: %v", err)
	}
	base := time.Now()
	for i, directory := range []string{evalPath(t, validRepo), disappeared, nonGit, filepath.Join(root, "missing")} {
		if err := db.Create(&ticket.AgentChatRepo{
			SessionId: "ses_omit_invalid",
			Directory: directory,
			CreatedAt: atom.WrapTime(base.Add(time.Duration(i) * time.Second)),
		}).Error; err != nil {
			t.Fatalf("seed reported repository %s: %v", directory, err)
		}
	}

	got, err := ListAgentChatRepositories(rail, db, "ses_omit_invalid")
	if err != nil {
		t.Fatalf("ListAgentChatRepositories: %v", err)
	}
	if len(got.Repositories) != 1 {
		t.Fatalf("repositories = %+v, want only valid reported repository", got.Repositories)
	}
	repo := got.Repositories[0]
	if repo.Directory != evalPath(t, validRepo) || repo.Name != "valid" || !slices.Equal(repo.Branches, []string{"main"}) {
		t.Fatalf("repositories[0] = %+v, want valid repo", repo)
	}
}

func TestListAgentChatRepositoriesOmitsUnusableHomeOptions(t *testing.T) {
	root := t.TempDir()
	validRepo := filepath.Join(root, "valid")
	initBranchDiffRepo(t, validRepo)
	nonGit := filepath.Join(root, "plain")
	if err := os.MkdirAll(nonGit, 0o755); err != nil {
		t.Fatalf("mkdir plain: %v", err)
	}
	file := filepath.Join(root, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	cases := []struct {
		name       string
		home       string
		optionName string
		optionPath string
		inactive   bool
	}{
		{name: "missing option", home: "missing-option"},
		{name: "inactive option", home: "inactive", optionName: "inactive", optionPath: validRepo, inactive: true},
		{name: "blank path", home: "blank", optionName: "blank", optionPath: "   "},
		{name: "relative path", home: "relative", optionName: "relative", optionPath: "internal/spawn"},
		{name: "missing path", home: "missing-path", optionName: "missing-path", optionPath: filepath.Join(root, "nope")},
		{name: "file path", home: "file", optionName: "file", optionPath: file},
		{name: "non-git path", home: "non-git", optionName: "non-git", optionPath: nonGit},
		{name: "blank home", home: "   "},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db := newBranchDiffFixture(t)
			sessionId := "ses_home_case"
			if c.optionName != "" {
				now := atom.Now()
				opt := homeoption.HomeOption{
					RecordId:     idutil.New(),
					Name:         c.optionName,
					NameFolded:   strings.ToLower(c.optionName),
					AbsolutePath: c.optionPath,
					MaxWorkers:   homeoption.DefaultMaxWorkers,
					CreatedAt:    now,
					UpdatedAt:    now,
				}
				if err := db.Create(&opt).Error; err != nil {
					t.Fatalf("create home option: %v", err)
				}
				if c.inactive {
					if _, err := homeoption.Delete(rail, db, opt.RecordId); err != nil {
						t.Fatalf("delete home option: %v", err)
					}
				}
			}
			if err := db.Create(&ticket.AgentChat{
				RecordId:  idutil.New(),
				SessionId: sessionId,
				Agent:     AgentOpencode,
				Home:      c.home,
				CreatedAt: atom.Now(),
			}).Error; err != nil {
				t.Fatalf("create chat: %v", err)
			}
			if err := db.Create(&ticket.AgentChatRepo{
				SessionId: sessionId,
				Directory: evalPath(t, validRepo),
				CreatedAt: atom.WrapTime(time.Now().Add(time.Duration(i) * time.Second)),
			}).Error; err != nil {
				t.Fatalf("seed reported repository: %v", err)
			}
			got, err := ListAgentChatRepositories(rail, db, sessionId)
			if err != nil {
				t.Fatalf("ListAgentChatRepositories: %v", err)
			}
			if len(got.Repositories) != 1 || got.Repositories[0].Directory != evalPath(t, validRepo) {
				t.Fatalf("repositories = %+v, want only valid reported repository", got.Repositories)
			}
		})
	}
}

func writeBranchDiffFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func TestAgentChatBranchDiffComparesCommittedBaseAndTargetBranchesWithExistingFileShape(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	repo := filepath.Join(t.TempDir(), "project")
	initBranchDiffRepo(t, repo)
	var mod strings.Builder
	for i := 1; i <= 40; i++ {
		mod.WriteString("line-")
		if i < 10 {
			mod.WriteString("0")
		}
		mod.WriteString(strconv.Itoa(i))
		mod.WriteString("\n")
	}
	writeBranchDiffFile(t, repo, "pkg/mod.txt", mod.String())
	writeBranchDiffFile(t, repo, "gone.txt", "gone\n")
	writeBranchDiffFile(t, repo, "old-name.txt", "same content\n")
	writeBranchDiffFile(t, repo, "bin.dat", "\x00\x01\x02")
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "base")

	runGit(t, repo, "checkout", "-q", "-b", "feature")
	var featureMod strings.Builder
	for i := 1; i <= 40; i++ {
		if i == 20 {
			featureMod.WriteString("changed-20\n")
			continue
		}
		featureMod.WriteString("line-")
		if i < 10 {
			featureMod.WriteString("0")
		}
		featureMod.WriteString(strconv.Itoa(i))
		featureMod.WriteString("\n")
	}
	writeBranchDiffFile(t, repo, "pkg/mod.txt", featureMod.String())
	if err := os.Remove(filepath.Join(repo, "gone.txt")); err != nil {
		t.Fatalf("remove gone.txt: %v", err)
	}
	writeBranchDiffFile(t, repo, "bin.dat", "\x00\x09\x08")
	runGit(t, repo, "mv", "old-name.txt", "new-name.txt")
	writeBranchDiffFile(t, repo, "new file 文件.txt", "new\n")
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "feature changes")

	runGit(t, repo, "checkout", "-q", "main")
	writeBranchDiffFile(t, repo, "base-only.txt", "base only\n")
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "unrelated main change")
	tagTarget := runGit(t, repo, "rev-parse", "HEAD")
	runGit(t, repo, "update-ref", "refs/remotes/origin/feature", tagTarget)
	runGit(t, repo, "tag", "v-main")
	writeBranchDiffFile(t, repo, "pkg/mod.txt", "working tree edit\n")
	writeBranchDiffFile(t, repo, "untracked.txt", "untracked\n")

	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: repo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_branch_diff", Home: "workspace"}); err != nil {
		t.Fatalf("create chat: %v", err)
	}
	dir := evalPath(t, repo)

	got, err := GetAgentChatBranchDiff(rail, db, "ses_branch_diff", "  "+dir+"  ", "  main  ", "  feature  ")
	if err != nil {
		t.Fatalf("GetAgentChatBranchDiff: %v", err)
	}
	wantOrder := []string{
		"base-only.txt",
		"bin.dat",
		"gone.txt",
		"new file 文件.txt",
		"new-name.txt",
		"old-name.txt",
		"pkg/mod.txt",
	}
	if len(got.Files) != len(wantOrder) {
		t.Fatalf("files = %+v, want %d files %v", got.Files, len(wantOrder), wantOrder)
	}
	byFile := make(map[string]AgentChatDiffFile, len(got.Files))
	for i, file := range got.Files {
		if file.File != wantOrder[i] {
			t.Fatalf("files[%d].file = %q, want %q (files=%+v)", i, file.File, wantOrder[i], got.Files)
		}
		byFile[file.File] = file
	}

	baseOnly := byFile["base-only.txt"]
	if baseOnly.Additions != 0 || baseOnly.Deletions != 1 || baseOnly.Status != "deleted" || baseOnly.StatusLabel != "Deleted" || !strings.Contains(baseOnly.Patch, "-base only") {
		t.Fatalf("base-only.txt = %+v, want deleted with deletions 1 and patch", baseOnly)
	}
	bin := byFile["bin.dat"]
	if bin.Patch != "" || bin.Additions != 0 || bin.Deletions != 0 || bin.Status != "modified" || bin.StatusLabel != "Modified" {
		t.Fatalf("bin.dat = %+v, want empty patch, zero counts and Modified", bin)
	}
	gone := byFile["gone.txt"]
	if gone.Additions != 0 || gone.Deletions != 1 || gone.Status != "deleted" || gone.StatusLabel != "Deleted" || !strings.Contains(gone.Patch, "-gone") {
		t.Fatalf("gone.txt = %+v, want deleted with deletions 1 and patch", gone)
	}
	added := byFile["new file 文件.txt"]
	if added.Additions != 1 || added.Deletions != 0 || added.Status != "added" || added.StatusLabel != "Added" || !strings.Contains(added.Patch, "+new") {
		t.Fatalf("new file = %+v, want added with additions 1 and patch", added)
	}
	renamedNew := byFile["new-name.txt"]
	if renamedNew.Additions != 1 || renamedNew.Deletions != 0 || renamedNew.Status != "added" || renamedNew.StatusLabel != "Added" {
		t.Fatalf("new-name.txt = %+v, want added with no rename detection", renamedNew)
	}
	renamedOld := byFile["old-name.txt"]
	if renamedOld.Additions != 0 || renamedOld.Deletions != 1 || renamedOld.Status != "deleted" || renamedOld.StatusLabel != "Deleted" {
		t.Fatalf("old-name.txt = %+v, want deleted with no rename detection", renamedOld)
	}
	modFile := byFile["pkg/mod.txt"]
	if modFile.Additions != 1 || modFile.Deletions != 1 || modFile.Status != "modified" || modFile.StatusLabel != "Modified" {
		t.Fatalf("pkg/mod.txt = %+v, want modified with 1/1 counts", modFile)
	}
	for _, want := range []string{"@@ -8,25 +8,25 @@", "-line-20", "+changed-20", " line-08", " line-32"} {
		if !strings.Contains(modFile.Patch, want) {
			t.Fatalf("pkg/mod.txt patch = %q, want %q", modFile.Patch, want)
		}
	}
	for _, unwanted := range []string{"\n line-07\n", "\n line-33\n", "working tree edit"} {
		if strings.Contains(modFile.Patch, unwanted) {
			t.Fatalf("pkg/mod.txt patch = %q, must not contain %q", modFile.Patch, unwanted)
		}
	}
	if _, ok := byFile["untracked.txt"]; ok {
		t.Fatalf("files = %+v, must not contain untracked.txt", got.Files)
	}

	swapped, err := GetAgentChatBranchDiff(rail, db, "ses_branch_diff", dir, "feature", "main")
	if err != nil {
		t.Fatalf("GetAgentChatBranchDiff swapped: %v", err)
	}
	if len(swapped.Files) != len(wantOrder) {
		t.Fatalf("swapped files = %+v, want %d files %v", swapped.Files, len(wantOrder), wantOrder)
	}
	swappedByFile := make(map[string]AgentChatDiffFile, len(swapped.Files))
	for i, file := range swapped.Files {
		if file.File != wantOrder[i] {
			t.Fatalf("swapped files[%d].file = %q, want %q (files=%+v)", i, file.File, wantOrder[i], swapped.Files)
		}
		swappedByFile[file.File] = file
	}
	if f := swappedByFile["base-only.txt"]; f.Additions != 1 || f.Deletions != 0 || f.Status != "added" || !strings.Contains(f.Patch, "+base only") {
		t.Fatalf("swapped base-only.txt = %+v, want added with additions 1 and patch", f)
	}
	if f := swappedByFile["gone.txt"]; f.Additions != 1 || f.Deletions != 0 || f.Status != "added" || !strings.Contains(f.Patch, "+gone") {
		t.Fatalf("swapped gone.txt = %+v, want added with additions 1 and patch", f)
	}
	if f := swappedByFile["new file 文件.txt"]; f.Additions != 0 || f.Deletions != 1 || f.Status != "deleted" || !strings.Contains(f.Patch, "-new") {
		t.Fatalf("swapped new file = %+v, want deleted with deletions 1 and patch", f)
	}
	swappedMod := swappedByFile["pkg/mod.txt"]
	if swappedMod.Additions != 1 || swappedMod.Deletions != 1 || swappedMod.Status != "modified" {
		t.Fatalf("swapped pkg/mod.txt = %+v, want modified with 1/1 counts", swappedMod)
	}
	for _, want := range []string{"@@ -8,25 +8,25 @@", "+line-20", "-changed-20", " line-08", " line-32"} {
		if !strings.Contains(swappedMod.Patch, want) {
			t.Fatalf("swapped pkg/mod.txt patch = %q, want %q", swappedMod.Patch, want)
		}
	}

	same, err := GetAgentChatBranchDiff(rail, db, "ses_branch_diff", dir, "main", "main")
	if err != nil {
		t.Fatalf("GetAgentChatBranchDiff base==target: %v", err)
	}
	if same.Files == nil || len(same.Files) != 0 {
		t.Fatalf("base==target files = %#v, want non-nil empty array", same.Files)
	}
	sameRaw, err := json.Marshal(same)
	if err != nil {
		t.Fatalf("marshal base==target: %v", err)
	}
	if string(sameRaw) != `{"files":[]}` {
		t.Fatalf("base==target JSON = %s, want {\"files\":[]}", sameRaw)
	}
}

func TestAgentChatBranchDiffMapsGitExecutionFailureToAgentChatFailed(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	repo := filepath.Join(t.TempDir(), "alpha")
	initBranchDiffRepo(t, repo)
	runGit(t, repo, "branch", "feature")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: repo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_branch_diff_git_fail", Home: "workspace"}); err != nil {
		t.Fatalf("create chat: %v", err)
	}
	t.Setenv("PATH", t.TempDir())

	_, err := GetAgentChatBranchDiff(rail, db, "ses_branch_diff_git_fail", evalPath(t, repo), "main", "feature")
	if spawnErrorCode(err) != ErrCodeAgentChatFailed {
		t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFailed)
	}
}

func TestAgentChatBranchDiffValidatesChatRepositoryAndLocalBranches(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	repo := filepath.Join(t.TempDir(), "alpha")
	initBranchDiffRepo(t, repo)
	runGit(t, repo, "branch", "feature")
	runGit(t, repo, "tag", "v1")
	runGit(t, repo, "update-ref", "refs/remotes/origin/remote-only", "HEAD")
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: repo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_branch_validate", Home: "workspace"}); err != nil {
		t.Fatalf("create chat: %v", err)
	}
	unassociated := filepath.Join(filepath.Dir(repo), "other")
	initBranchDiffRepo(t, unassociated)
	gone := filepath.Join(filepath.Dir(repo), "gone")
	initBranchDiffRepo(t, gone)
	goneCanonical := evalPath(t, gone)
	if err := db.Create(&ticket.AgentChatRepo{
		SessionId: "ses_branch_validate",
		Directory: goneCanonical,
		CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed gone repo: %v", err)
	}
	if err := os.RemoveAll(gone); err != nil {
		t.Fatalf("remove gone repo: %v", err)
	}
	dir := evalPath(t, repo)

	cases := []struct {
		name                               string
		sessionId, directory, base, target string
	}{
		{name: "blank session", sessionId: "  ", directory: dir, base: "main", target: "feature"},
		{name: "unknown chat", sessionId: "ses_missing", directory: dir, base: "main", target: "feature"},
		{name: "blank directory", sessionId: "ses_branch_validate", directory: "  ", base: "main", target: "feature"},
		{name: "blank base", sessionId: "ses_branch_validate", directory: dir, base: "  ", target: "feature"},
		{name: "blank target", sessionId: "ses_branch_validate", directory: dir, base: "main", target: "  "},
		{name: "unassociated directory", sessionId: "ses_branch_validate", directory: evalPath(t, unassociated), base: "main", target: "feature"},
		{name: "disappeared reported directory", sessionId: "ses_branch_validate", directory: goneCanonical, base: "main", target: "feature"},
		{name: "missing base", sessionId: "ses_branch_validate", directory: dir, base: "missing", target: "feature"},
		{name: "missing target", sessionId: "ses_branch_validate", directory: dir, base: "main", target: "missing"},
		{name: "remote-only branch", sessionId: "ses_branch_validate", directory: dir, base: "origin/remote-only", target: "main"},
		{name: "tag as branch", sessionId: "ses_branch_validate", directory: dir, base: "v1", target: "main"},
		{name: "revision range", sessionId: "ses_branch_validate", directory: dir, base: "main..feature", target: "main"},
		{name: "head revision", sessionId: "ses_branch_validate", directory: dir, base: "HEAD", target: "main"},
		{name: "option-like branch", sessionId: "ses_branch_validate", directory: dir, base: "--output=/tmp/out", target: "main"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := GetAgentChatBranchDiff(rail, db, c.sessionId, c.directory, c.base, c.target)
			wantCode := ErrCodeValidationFailed
			if c.name == "unknown chat" {
				wantCode = ticket.ErrCodeAgentChatNotFound
			}
			if spawnErrorCode(err) != wantCode {
				t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), wantCode)
			}
		})
	}
}

func TestListAgentChatRepositoriesMapsGitExecutionFailureToAgentChatFailed(t *testing.T) {
	rail, db := newBranchDiffFixture(t)
	repo := filepath.Join(t.TempDir(), "home")
	initBranchDiffRepo(t, repo)
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "workspace", AbsolutePath: repo}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{SessionId: "ses_branch_git_fail", Home: "workspace"}); err != nil {
		t.Fatalf("create chat: %v", err)
	}
	t.Setenv("PATH", t.TempDir())

	_, err := ListAgentChatRepositories(rail, db, "ses_branch_git_fail")
	if spawnErrorCode(err) != ErrCodeAgentChatFailed {
		t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFailed)
	}
}
