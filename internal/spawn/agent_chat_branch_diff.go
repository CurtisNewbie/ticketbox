package spawn

import (
	"errors"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	refsHeadsPrefix          = "refs/heads/"
	gitDiffStatusCodeAdded   = "A"
	gitDiffStatusCodeDeleted = "D"
	gitNumstatBinaryValue    = "-"
)

type AgentChatBranchRepository struct {
	Directory     string   `json:"directory"`
	Name          string   `json:"name"`
	CurrentBranch string   `json:"currentBranch"`
	Branches      []string `json:"branches"`
}

type AgentChatBranchRepositories struct {
	Repositories []AgentChatBranchRepository `json:"repositories"`
}

func requireAgentChatSessionId(sessionId string) (string, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return "", codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	return id, nil
}

func agentChatRepositoryDirectoriesForSession(rail miso.Rail, db *gorm.DB, id string) ([]string, error) {
	entry, err := ticket.LoadAgentChatEntry(rail, db, id)
	if err != nil {
		return nil, err
	}
	rows, err := ticket.ListAgentChatRepos(rail, db, id)
	if err != nil {
		return nil, err
	}
	return agentChatRepositoryDirectories(rail, db, entry, rows)
}

func ListAgentChatRepositories(rail miso.Rail, db *gorm.DB, sessionId string) (AgentChatBranchRepositories, error) {
	id, err := requireAgentChatSessionId(sessionId)
	if err != nil {
		return AgentChatBranchRepositories{}, err
	}
	directories, err := agentChatRepositoryDirectoriesForSession(rail, db, id)
	if err != nil {
		return AgentChatBranchRepositories{}, err
	}
	repositories := make([]AgentChatBranchRepository, 0, len(directories))
	for _, directory := range directories {
		branches, available, err := listLocalBranches(rail, directory)
		if err != nil {
			return AgentChatBranchRepositories{}, err
		}
		if !available {
			continue
		}
		currentBranch, err := currentLocalBranch(rail, directory, branches)
		if err != nil {
			return AgentChatBranchRepositories{}, err
		}
		repositories = append(repositories, AgentChatBranchRepository{
			Directory:     directory,
			Name:          filepath.Base(directory),
			CurrentBranch: currentBranch,
			Branches:      branches,
		})
	}
	return AgentChatBranchRepositories{Repositories: repositories}, nil
}

func GetAgentChatBranchDiff(rail miso.Rail, db *gorm.DB, sessionId, directory, base, target string) (AgentChatDiff, error) {
	id, err := requireAgentChatSessionId(sessionId)
	if err != nil {
		return AgentChatDiff{}, err
	}
	dir := strings.TrimSpace(directory)
	if dir == "" {
		return AgentChatDiff{}, codedErr(ErrCodeValidationFailed, "Directory is required")
	}
	baseBranch := strings.TrimSpace(base)
	if baseBranch == "" {
		return AgentChatDiff{}, codedErr(ErrCodeValidationFailed, "Base branch is required")
	}
	targetBranch := strings.TrimSpace(target)
	if targetBranch == "" {
		return AgentChatDiff{}, codedErr(ErrCodeValidationFailed, "Target branch is required")
	}
	directories, err := agentChatRepositoryDirectoriesForSession(rail, db, id)
	if err != nil {
		return AgentChatDiff{}, err
	}
	if !slices.Contains(directories, dir) {
		return AgentChatDiff{}, codedErr(ErrCodeValidationFailed, "Directory %q is not associated with Agent Chat %s", dir, id)
	}
	branches, available, err := listLocalBranches(rail, dir)
	if err != nil {
		return AgentChatDiff{}, err
	}
	if !available || !slices.Contains(branches, baseBranch) {
		return AgentChatDiff{}, codedErr(ErrCodeValidationFailed, "Branch %q is not a local branch", baseBranch)
	}
	if !slices.Contains(branches, targetBranch) {
		return AgentChatDiff{}, codedErr(ErrCodeValidationFailed, "Branch %q is not a local branch", targetBranch)
	}
	if baseBranch == targetBranch {
		return AgentChatDiff{Files: make([]AgentChatDiffFile, 0)}, nil
	}
	files, err := gitBranchDiffFiles(dir, refsHeadsPrefix+baseBranch, refsHeadsPrefix+targetBranch)
	if err != nil {
		return AgentChatDiff{}, err
	}
	return AgentChatDiff{Files: files}, nil
}

func gitBranchDiffFiles(root, baseRef, targetRef string) ([]AgentChatDiffFile, error) {
	rangeSpec := baseRef + ".." + targetRef
	baseArgs := []string{"-c", "core.quotePath=false", "--literal-pathspecs", "diff", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv", "--src-prefix=a/", "--dst-prefix=b/"}
	diffArgs := func(extra ...string) []string {
		return append(append([]string{}, baseArgs...), extra...)
	}
	statusOut, err := gitRawOutput(root, diffArgs("--name-status", "-z", rangeSpec)...)
	if err != nil {
		return nil, err
	}
	numstatOut, err := gitRawOutput(root, diffArgs("--numstat", "-z", rangeSpec)...)
	if err != nil {
		return nil, err
	}
	stats, err := parseGitNumstat(numstatOut)
	if err != nil {
		return nil, err
	}
	statusTokens := splitNullFields(statusOut)
	if len(statusTokens)%2 != 0 {
		return nil, codedErr(ErrCodeAgentChatFailed, "Malformed git diff name-status output")
	}
	files := make([]AgentChatDiffFile, 0, len(statusTokens)/2)
	for i := 0; i < len(statusTokens); i += 2 {
		status := branchDiffStatus(statusTokens[i])
		path := statusTokens[i+1]
		stat := stats[path]
		patch := ""
		if !stat.binary {
			patch, err = gitRawOutput(root, diffArgs("--unified="+agentChatDiffContextLines, rangeSpec, "--", path)...)
			if err != nil {
				return nil, err
			}
		}
		files = append(files, AgentChatDiffFile{
			File:        path,
			Patch:       patch,
			Additions:   stat.additions,
			Deletions:   stat.deletions,
			Status:      status,
			StatusLabel: agentChatDiffStatusLabel(status),
		})
	}
	return files, nil
}

type gitNumstat struct {
	additions int
	deletions int
	binary    bool
}

func parseGitNumstat(out string) (map[string]gitNumstat, error) {
	stats := make(map[string]gitNumstat)
	for _, token := range splitNullFields(out) {
		parts := strings.SplitN(token, "\t", 3)
		if len(parts) != 3 {
			return nil, codedErr(ErrCodeAgentChatFailed, "Malformed git diff numstat output")
		}
		if parts[0] == gitNumstatBinaryValue || parts[1] == gitNumstatBinaryValue {
			stats[parts[2]] = gitNumstat{binary: true}
			continue
		}
		additions, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Malformed git diff numstat additions")
		}
		deletions, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Malformed git diff numstat deletions")
		}
		stats[parts[2]] = gitNumstat{additions: additions, deletions: deletions}
	}
	return stats, nil
}

func splitNullFields(out string) []string {
	if out == "" {
		return nil
	}
	fields := strings.Split(out, "\x00")
	if len(fields) > 0 && fields[len(fields)-1] == "" {
		fields = fields[:len(fields)-1]
	}
	return fields
}

func branchDiffStatus(code string) string {
	switch code {
	case gitDiffStatusCodeAdded:
		return openCodeDiffStatusAdded
	case gitDiffStatusCodeDeleted:
		return openCodeDiffStatusDeleted
	default:
		return openCodeDiffStatusModified
	}
}

func agentChatRepositoryDirectories(rail miso.Rail, db *gorm.DB, entry ticket.AgentChatEntry, rows []ticket.AgentChatRepo) ([]string, error) {
	directories := make([]string, 0)
	seen := make(map[string]bool)
	add := func(directory string) {
		if seen[directory] {
			return
		}
		seen[directory] = true
		directories = append(directories, directory)
	}
	current, ok, err := resolveCurrentRepository(rail, db, entry)
	if err != nil {
		return nil, err
	}
	if ok {
		add(current)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if !rows[i].CreatedAt.Time.Equal(rows[j].CreatedAt.Time) {
			return rows[i].CreatedAt.Time.Before(rows[j].CreatedAt.Time)
		}
		return rows[i].Directory < rows[j].Directory
	})
	for _, row := range rows {
		directory, ok, err := resolveRepositoryOrOmit(rail, row.Directory, "reported repository for Agent Chat "+entry.SessionId)
		if err != nil {
			return nil, err
		}
		if ok {
			add(directory)
		}
	}
	return directories, nil
}

func resolveCurrentRepository(rail miso.Rail, db *gorm.DB, entry ticket.AgentChatEntry) (string, bool, error) {
	directory, ok, err := resolveCurrentHomeRepository(rail, db, entry)
	if err != nil || ok {
		return directory, ok, err
	}
	return resolveOpenCodeSessionRepository(rail, entry.SessionId)
}

func resolveCurrentHomeRepository(rail miso.Rail, db *gorm.DB, entry ticket.AgentChatEntry) (string, bool, error) {
	for _, name := range agentChatHomeCandidates(entry) {
		directory, ok, err := resolveHomeRepository(rail, db, name)
		if err != nil {
			return "", false, err
		}
		if ok {
			return directory, true, nil
		}
	}
	return "", false, nil
}

func resolveOpenCodeSessionRepository(rail miso.Rail, sessionId string) (string, bool, error) {
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return "", false, nil
	}
	session, err := fetchOpenCodeSession(endpoint, sessionId)
	if err != nil {
		rail.Warnf("Omitting OpenCode session location repository for Agent Chat %s: %v", sessionId, err)
		return "", false, nil
	}
	directory, ok, err := resolveRepositoryOrOmit(rail, session.Location.Directory, "OpenCode session location repository for Agent Chat "+sessionId)
	if err != nil || !ok {
		return "", false, err
	}
	return directory, true, nil
}

func resolveRepositoryOrOmit(rail miso.Rail, directory, label string) (string, bool, error) {
	root, _, err := resolveReportedRepository(strings.TrimSpace(directory))
	if err == nil {
		return root, true, nil
	}
	if errorCode(err) == ErrCodeAgentChatFailed {
		return "", false, err
	}
	rail.Warnf("Omitting %s %q: %v", label, directory, err)
	return "", false, nil
}

func resolveHomeRepository(rail miso.Rail, db *gorm.DB, home string) (string, bool, error) {
	name := strings.TrimSpace(home)
	if name == "" {
		return "", false, nil
	}
	option, found, err := homeoption.FindActiveByName(rail, db, name)
	if err != nil {
		rail.Warnf("Failed to find Home Option %q while resolving Home repository: %v", name, err)
		return "", false, nil
	}
	if !found {
		return "", false, nil
	}
	directory, ok, err := resolveRepositoryOrOmit(rail, option.AbsolutePath, "Home repository for Home Option "+name)
	if err != nil || !ok {
		return "", false, err
	}
	return directory, true, nil
}

func listLocalBranches(rail miso.Rail, root string) ([]string, bool, error) {
	out, err := gitRawOutput(root, "for-each-ref", "--format=%(refname)", refsHeadsPrefix)
	if err != nil {
		if errorCode(err) == ErrCodeAgentChatFailed {
			return nil, false, err
		}
		rail.Warnf("Failed to list local branches in %q: %v", root, err)
		return nil, false, nil
	}
	branches := make([]string, 0)
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if strings.HasPrefix(name, refsHeadsPrefix) {
			branches = append(branches, strings.TrimPrefix(name, refsHeadsPrefix))
		}
	}
	sort.Strings(branches)
	return branches, true, nil
}

func currentLocalBranch(rail miso.Rail, root string, branches []string) (string, error) {
	out, err := gitRawOutput(root, "branch", "--show-current")
	if err != nil {
		if errorCode(err) == ErrCodeAgentChatFailed {
			return "", err
		}
		rail.Warnf("Failed to read current branch in %q: %v", root, err)
		return "", nil
	}
	name := strings.TrimSpace(out)
	if !slices.Contains(branches, name) {
		return "", nil
	}
	return name, nil
}

func errorCode(err error) string {
	var me *errs.MisoErr
	if errors.As(err, &me) {
		return me.Code()
	}
	return ""
}
