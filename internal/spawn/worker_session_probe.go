package spawn

import (
	"errors"
	"strings"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
)

type OpenCodeSessionProbe struct {
	Known  bool
	Exists bool
	Status string
}

func ProbeOpenCodeSession(rail miso.Rail, sessionId string) OpenCodeSessionProbe {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return OpenCodeSessionProbe{}
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return OpenCodeSessionProbe{}
	}
	session, err := fetchOpenCodeSession(endpoint, id)
	if err != nil {
		var misoErr *errs.MisoErr
		if errors.As(err, &misoErr) && misoErr.Code() == ErrCodeAgentSessionNotFound {
			return OpenCodeSessionProbe{Known: true}
		}
		return OpenCodeSessionProbe{}
	}
	probe := OpenCodeSessionProbe{Known: true, Exists: true}
	probe.Status = probeOpenCodeSessionStatus(openCodeClient{ctx: rail, rail: rail, endpoint: endpoint}, session)
	return probe
}

func probeOpenCodeSessionStatus(oc openCodeClient, session openCodeSessionSummary) string {
	active, activeOK := fetchActiveSessionIds(oc)
	if !activeOK {
		return ""
	}
	sessionId := strings.TrimSpace(session.ID)
	if sessions, err := fetchOpenCodeSessionList(oc.endpoint); err == nil {
		tree := buildSessionStatusTree(sessions, []string{sessionId}, oc.rail, false)
		if subtree, ok := tree.subtrees[sessionId]; ok {
			waiting := fetchSessionWaitingIds(oc, tree.directories)
			status, _, _ := evaluateSessionSubtree(sessionId, subtree, tree.nodes, waiting, active, tree.nodes[sessionId].outcome)
			return status
		}
	}
	tree := buildSessionStatusTree([]openCodeSessionSummary{session}, []string{sessionId}, oc.rail, false)
	subtree, ok := tree.subtrees[sessionId]
	if !ok {
		return ""
	}
	waiting := fetchSessionWaitingIds(oc, tree.directories)
	status, _, _ := evaluateSessionSubtree(sessionId, subtree, tree.nodes, waiting, active, tree.nodes[sessionId].outcome)
	return status
}
