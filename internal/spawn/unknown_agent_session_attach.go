package spawn

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type AttachUnknownAgentSessionResult struct {
	SessionId string `json:"sessionId"`
}

func AttachUnknownAgentSession(rail miso.Rail, db *gorm.DB, sessionId string, launcher Launcher) (AttachUnknownAgentSessionResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AttachUnknownAgentSessionResult{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	_, exists, err := ticket.FindAgentChatRow(rail, db, id)
	if err != nil {
		return AttachUnknownAgentSessionResult{}, codedWrapErr(ErrCodeFailed, err, "Failed to load Agent Chat %s: %v", id, err)
	}
	if exists {
		return AttachUnknownAgentSessionResult{}, codedErr(ticket.ErrCodeAgentChatExists, "Agent Chat %s already exists", id)
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AttachUnknownAgentSessionResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	sessions, err := fetchOpenCodeSessionList(endpoint)
	if err != nil {
		return AttachUnknownAgentSessionResult{}, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to list OpenCode sessions")
	}
	session, found := findRootUnknownSession(sessions, id)
	if !found {
		return AttachUnknownAgentSessionResult{}, codedErr(ErrCodeAgentSessionNotFound, "Session %s is not a root OpenCode session", id)
	}
	home, dir, err := resolveUnknownSessionHome(rail, db, session.Location.Directory)
	if err != nil {
		return AttachUnknownAgentSessionResult{}, err
	}
	if launcher == nil {
		return AttachUnknownAgentSessionResult{}, codedErr(ErrCodeTmuxUnavailable, "tmux is unavailable")
	}
	listing, err := liveAgentChatTmuxListing(launcher, nil)
	if err != nil {
		return AttachUnknownAgentSessionResult{}, mapTmuxListingError(err, ErrCodeFailed, ErrCodeTmuxUnavailable)
	}
	processes, processErr := launcher.ListProcesses()
	if processErr != nil {
		rail.Warnf("Unknown Session attach could not list processes: %v", processErr)
		processes = nil
	}
	tmuxSession, windowId, windowName := "", "", ""
	spawned := false
	spawnTmuxPath := ""
	process, processFound := findOpencodeProcess(processes, id)
	switch {
	case processFound:
		if window, matched := findAgentWindowForProcess(liveWindowsFromListing(listing), process); matched {
			tmuxSession, windowId, windowName = window.Session, window.WindowId, window.WindowName
		}
	case !unknownSessionActive(rail, endpoint, id):
		target, err := spawnUnknownSessionWindow(launcher, id, home, dir)
		if err != nil {
			return AttachUnknownAgentSessionResult{}, err
		}
		tmuxSession, windowId, windowName = target.tmuxSession, target.windowId, target.windowName
		spawned = true
		spawnTmuxPath = target.tmuxPath
	}
	if err := recordUnknownAgentChat(rail, db, id, home, tmuxSession, windowId, windowName); err != nil {
		if spawned {
			rollbackAgentWindow(rail, launcher, spawnTmuxPath, windowId, "Agent Chat")
		}
		return AttachUnknownAgentSessionResult{}, err
	}
	return AttachUnknownAgentSessionResult{SessionId: id}, nil
}

type unknownSessionSpawnTarget struct {
	tmuxSession string
	windowId    string
	windowName  string
	tmuxPath    string
}

func spawnUnknownSessionWindow(launcher Launcher, sessionId, home, dir string) (unknownSessionSpawnTarget, error) {
	if err := validateUnknownSessionDirectory(dir); err != nil {
		return unknownSessionSpawnTarget{}, err
	}
	tmuxPath, opencodePath, sessionName, err := resolveLaunchTools(launcher)
	if err != nil {
		return unknownSessionSpawnTarget{}, err
	}
	windowName := fmt.Sprintf("%s-%s", home, shortId(sessionId))
	plan := homeLaunchPlan{
		workDir:      dir,
		tmuxPath:     tmuxPath,
		opencodePath: opencodePath,
		sessionName:  sessionName,
		sessionId:    sessionId,
	}
	windowId, err := plan.createWindow(launcher, windowName, nil, NewChatWindowCommand)
	if err != nil {
		return unknownSessionSpawnTarget{}, err
	}
	return unknownSessionSpawnTarget{
		tmuxSession: sessionName,
		windowId:    windowId,
		windowName:  windowName,
		tmuxPath:    tmuxPath,
	}, nil
}

func validateUnknownSessionDirectory(dir string) error {
	if dir == "" {
		return codedErr(ErrCodePathInvalid, "Session directory is required to spawn a tmux window")
	}
	if !filepath.IsAbs(dir) {
		return codedErr(ErrCodePathInvalid, "Session directory %q is not absolute", dir)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return codedWrapErr(ErrCodePathInvalid, err, "Session directory %q is invalid: %v", dir, err)
	}
	if !info.IsDir() {
		return codedErr(ErrCodePathInvalid, "Session directory %q is not a directory", dir)
	}
	return nil
}

func recordUnknownAgentChat(rail miso.Rail, db *gorm.DB, sessionId, home, tmuxSession, windowId, windowName string) error {
	if err := ticket.CreateAttachedAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
		SessionId:      sessionId,
		Agent:          AgentOpencode,
		Home:           home,
		TmuxSession:    tmuxSession,
		TmuxWindowId:   windowId,
		TmuxWindowName: windowName,
	}); err != nil {
		return mapAttachAgentChatError(err, sessionId)
	}
	return nil
}

func unknownSessionActive(rail miso.Rail, endpoint openCodeEndpoint, sessionId string) bool {
	oc := newOpenCodeClient(rail, endpoint)
	active, ok := fetchActiveSessionIds(oc)
	if !ok {
		rail.Warnf("Unknown Session attach could not read active sessions for %s", sessionId)
		return false
	}
	return active[sessionId]
}

func findRootUnknownSession(sessions []openCodeSessionSummary, sessionId string) (openCodeSessionSummary, bool) {
	for _, session := range sessions {
		if strings.TrimSpace(session.ID) != sessionId {
			continue
		}
		if strings.TrimSpace(session.ParentID) != "" {
			return openCodeSessionSummary{}, false
		}
		return session, true
	}
	return openCodeSessionSummary{}, false
}

func resolveUnknownSessionHome(rail miso.Rail, db *gorm.DB, directory string) (string, string, error) {
	dir := strings.TrimSpace(directory)
	if dir != "" {
		dir = filepath.Clean(dir)
	}
	if dir == "" {
		return "", "", nil
	}
	opt, found, err := homeoption.FindActiveByAbsolutePath(rail, db, dir)
	if err != nil {
		return "", "", codedWrapErr(ErrCodeFailed, err, "Failed to resolve Home for %q: %v", dir, err)
	}
	if found {
		return strings.TrimSpace(opt.Name), dir, nil
	}
	return filepath.Base(dir), dir, nil
}

func liveWindowsFromListing(listing agentChatTmuxListing) []AgentWindow {
	result := make([]AgentWindow, 0, len(listing.windows))
	for _, window := range listing.windows {
		if listing.live[windowKey(window.Session, window.WindowId)] {
			result = append(result, window)
		}
	}
	return result
}

func mapAttachAgentChatError(err error, sessionId string) error {
	var misoErr *errs.MisoErr
	if errors.As(err, &misoErr) && misoErr.Code() == ticket.ErrCodeAgentChatExists {
		return codedWrapErr(ticket.ErrCodeAgentChatExists, err, "Agent Chat %s already exists", sessionId)
	}
	return codedWrapErr(ErrCodeFailed, err, "Failed to record Agent Chat %s: %v", sessionId, err)
}
