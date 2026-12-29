package spawn

import (
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type UnknownAgentSession struct {
	SessionId   string `json:"sessionId"`
	Title       string `json:"title"`
	Directory   string `json:"directory"`
	Status      string `json:"status"`
	StatusLabel string `json:"statusLabel"`
}

func ListUnknownAgentSessions(rail miso.Rail, db *gorm.DB) ([]UnknownAgentSession, error) {
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return nil, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	sessions, err := fetchOpenCodeSessionList(endpoint)
	if err != nil {
		return nil, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to list OpenCode sessions")
	}
	known, err := ticket.ListKnownAgentSessionIds(rail, db)
	if err != nil {
		return nil, codedWrapErr(ErrCodeFailed, err, "Failed to load known agent sessions: %v", err)
	}
	result := make([]UnknownAgentSession, 0, len(sessions))
	roots := make([]string, 0, len(sessions))
	for _, session := range sessions {
		id := strings.TrimSpace(session.ID)
		if id == "" || strings.TrimSpace(session.ParentID) != "" || known[id] {
			continue
		}
		title := strings.TrimSpace(session.Title)
		if title == "" {
			title = id
		}
		result = append(result, UnknownAgentSession{
			SessionId: id,
			Title:     title,
			Directory: session.Location.Directory,
		})
		roots = append(roots, id)
	}
	statuses := deriveUnknownSessionStatuses(rail, endpoint, sessions, roots)
	for i := range result {
		status := statuses[result[i].SessionId]
		if sessionStatusLabel(status) == "" {
			status = ""
		}
		result[i].Status = status
		result[i].StatusLabel = sessionStatusLabel(status)
	}
	return result, nil
}

func deriveUnknownSessionStatuses(rail miso.Rail, endpoint openCodeEndpoint, sessions []openCodeSessionSummary, roots []string) map[string]string {
	result := make(map[string]string, len(roots))
	if len(roots) == 0 {
		return result
	}
	tree := buildSessionStatusTree(sessions, roots, rail, false)
	if len(tree.subtrees) == 0 {
		return result
	}
	oc := newOpenCodeClient(rail, endpoint)
	active, activeOK := fetchActiveSessionIds(oc)
	if !activeOK {
		return result
	}
	waiting := fetchSessionWaitingIds(oc, tree.directories)
	for root, subtree := range tree.subtrees {
		status, _, _ := evaluateSessionSubtree(root, subtree, tree.nodes, waiting, active, tree.nodes[root].outcome)
		result[root] = status
	}
	return result
}
