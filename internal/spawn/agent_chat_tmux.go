package spawn

import (
	"errors"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

type tmuxCloseTarget struct {
	session  string
	windowId string
}

type agentChatTmuxListing struct {
	tmuxPath    string
	windows     []AgentWindow
	live        map[string]bool
	liveTargets []tmuxCloseTarget
}

type tmuxListingError struct {
	resolve bool
	err     error
}

func (e *tmuxListingError) Error() string {
	return e.err.Error()
}

func (e *tmuxListingError) Unwrap() error {
	return e.err
}

func agentChatTmuxTargets(spawns []ticket.AgentSpawn, row *ticket.AgentChat, checker *Checker, sessionId string) ([]tmuxCloseTarget, bool) {
	targets := make([]tmuxCloseTarget, 0, len(spawns)+2)
	seen := make(map[string]bool, len(spawns)+2)
	addTarget := func(session, windowId string) {
		key, ok := tmuxWindowTargetKey(session, windowId)
		if !ok || seen[key] {
			return
		}
		seen[key] = true
		targets = append(targets, tmuxCloseTarget{session: session, windowId: windowId})
	}
	for _, spawn := range spawns {
		addTarget(spawn.TmuxSession, spawn.TmuxWindowId)
	}
	if row != nil && ticket.AgentChatHomeAttached(*row) {
		addTarget(row.TmuxSession, row.TmuxWindowId)
	}
	hasTrackedState := false
	if checker != nil {
		if state, ok := checker.trackedSession(sessionId); ok {
			hasTrackedState = true
			addTarget(state.TmuxSession, state.TmuxWindowId)
		}
	}
	return targets, hasTrackedState
}

func liveAgentChatTmuxListing(launcher Launcher, targets []tmuxCloseTarget) (agentChatTmuxListing, error) {
	tmuxPath, err := launcher.ResolveBinary("tmux")
	if err != nil {
		return agentChatTmuxListing{}, &tmuxListingError{resolve: true, err: err}
	}
	windows, err := launcher.ListWindows(tmuxPath)
	if err != nil {
		return agentChatTmuxListing{}, &tmuxListingError{err: err}
	}
	live := liveWindowKeys(windows)
	liveTargets := make([]tmuxCloseTarget, 0, len(targets))
	for _, target := range targets {
		if live[windowKey(target.session, target.windowId)] {
			liveTargets = append(liveTargets, target)
		}
	}
	return agentChatTmuxListing{
		tmuxPath:    tmuxPath,
		windows:     windows,
		live:        live,
		liveTargets: liveTargets,
	}, nil
}

func tmuxWindowTargetKey(session, windowId string) (string, bool) {
	if session == "" || windowId == "" {
		return "", false
	}
	return windowKey(session, windowId), true
}

func mapTmuxListingError(err error, failureCode, unavailableCode string) error {
	var listingErr *tmuxListingError
	if !errors.As(err, &listingErr) {
		return codedWrapErr(failureCode, err, "Failed to list tmux windows: %v", err)
	}
	if listingErr.resolve {
		return codedWrapErr(unavailableCode, listingErr.err, "tmux is unavailable: %v", listingErr.err)
	}
	if errors.Is(listingErr.err, ErrToolUnavailable) {
		return codedWrapErr(unavailableCode, listingErr.err, "Failed to list tmux windows: %v", listingErr.err)
	}
	return codedWrapErr(failureCode, listingErr.err, "Failed to list tmux windows: %v", listingErr.err)
}
