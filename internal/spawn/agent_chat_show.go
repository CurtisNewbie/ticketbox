package spawn

import (
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func ShowAgentChat(rail miso.Rail, db *gorm.DB, sessionId string, launcher Launcher, terminal TerminalLauncher, checker *Checker) (ShowResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return ShowResult{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, id)
	if err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to load Agent Chat %s: %v", id, err)
	}
	if !found {
		return ShowResult{}, codedErr(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	if checker == nil {
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent status is unavailable")
	}
	if terminal == nil {
		return ShowResult{}, codedErr(ErrCodeAgentShowFailed, "Terminal is unavailable")
	}
	if launcher == nil {
		return ShowResult{}, codedErr(ErrCodeAgentShowFailed, "tmux is unavailable")
	}
	spawns, err := agentChatSpawnRecords(rail, db, id)
	if err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to load Agent Chat %s spawn records: %v", id, err)
	}
	targets, hasTrackedState := agentChatTmuxTargets(spawns, &row, checker, id)
	if len(targets) == 0 {
		markAgentChatShowStopped(rail, db, checker, spawns, hasTrackedState, id)
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent Chat %s is not running", id)
	}
	listing, err := liveAgentChatTmuxListing(launcher, targets)
	if err != nil {
		return ShowResult{}, mapTmuxListingError(err, ErrCodeAgentShowFailed, ErrCodeAgentShowFailed)
	}
	if len(listing.liveTargets) == 0 {
		markAgentChatShowStopped(rail, db, checker, spawns, hasTrackedState, id)
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent Chat %s is not running", id)
	}
	target := listing.liveTargets[0]
	return showTmuxTarget(listing.tmuxPath, target.session, target.windowId, launcher, terminal)
}

func markAgentChatShowStopped(rail miso.Rail, db *gorm.DB, checker *Checker, spawns []ticket.AgentSpawn, hasTrackedState bool, sessionId string) {
	if err := markAgentChatStopped(rail, db, checker, spawns, hasTrackedState, sessionId); err != nil {
		rail.Warnf("Failed to mark Agent Chat %s stopped: %v", sessionId, err)
	}
	checker.markHomeChatStopped(sessionId)
	ticket.NotifyAgentChatsChanged([]string{sessionId})
}
