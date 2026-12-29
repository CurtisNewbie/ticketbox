package spawn

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const SessionStatusCheckInterval = 2 * time.Second

const (
	openCodeRequestTimeout    = 2 * time.Second
	openCodeServicePath       = ".local/state/opencode/service.json"
	sessionOutcomeFailed      = "failed"
	sessionOutcomeInterrupted = "interrupted"
)

const (
	SessionStatusWaiting = "waiting"
	SessionStatusWorking = "working"
	SessionStatusIdle    = "idle"
	SessionStatusError   = "error"
)

type sessionStatusMeta struct {
	value string
	label string
}

var sessionStatusMetadata = []sessionStatusMeta{
	{SessionStatusWaiting, "Waiting"},
	{SessionStatusWorking, "Working"},
	{SessionStatusIdle, "Idle"},
	{SessionStatusError, "Error"},
}

func sessionStatusLabel(status string) string {
	for _, meta := range sessionStatusMetadata {
		if meta.value == status {
			return meta.label
		}
	}
	return ""
}

type AgentSummaryState struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type AgentSummary struct {
	Attached int                 `json:"attached"`
	States   []AgentSummaryState `json:"states"`
}

type runningAttachmentSession struct {
	ticketIds []string
	spawnIds  []string
}

type openCodeEndpoint struct {
	baseURL  string
	password string
}

type openCodeClient struct {
	ctx      context.Context
	rail     miso.Rail
	endpoint openCodeEndpoint
}

func newOpenCodeClient(rail miso.Rail, endpoint openCodeEndpoint) openCodeClient {
	return openCodeClient{ctx: rail, rail: rail, endpoint: endpoint}
}

var openCodeHTTPClient = &http.Client{}

func (c *Checker) CheckSessionStatus(rail miso.Rail, db *gorm.DB) error {
	return c.checkSessionStatus(rail, rail, db)
}

func (c *Checker) checkSessionStatus(ctx context.Context, rail miso.Rail, db *gorm.DB) error {
	if ctx.Err() != nil {
		return nil
	}
	running, err := c.runningAttachedAgents(rail, db, runningAgentsForSessionStatus)
	if err != nil {
		return err
	}
	if len(running) == 0 {
		changed, changedSessions := c.applySessionStatusSnapshot(newSessionStatusSnapshot(), nil)
		if len(changed) > 0 {
			ticket.NotifyAgentAttachmentStateChanges(changed)
		}
		if len(changedSessions) > 0 {
			ticket.NotifyAgentChatsChanged(changedSessions)
		}
		return nil
	}

	next := newSessionStatusSnapshot()
	if endpoint, ok := readOpenCodeEndpoint(rail); ok {
		next = deriveSessionStatusSnapshot(openCodeClient{ctx: ctx, rail: rail, endpoint: endpoint}, running)
	}
	if ctx.Err() != nil {
		return nil
	}

	for sessionId, status := range next.statuses {
		if status == "" {
			continue
		}
		if info := running[sessionId]; info != nil {
			for _, spawnId := range info.spawnIds {
				next.spawnStatuses[spawnId] = status
			}
		}
	}
	changed, changedSessions := c.applySessionStatusSnapshot(next, running)
	if len(changed) > 0 {
		ticket.NotifyAgentAttachmentStateChanges(changed)
	}
	if len(changedSessions) > 0 {
		ticket.NotifyAgentChatsChanged(changedSessions)
	}
	return nil
}

func listLinkedClearedGroups(rail miso.Rail, db *gorm.DB, attached []ticket.AttachedAgent, remarkGroups map[string][]string) (map[string][]string, error) {
	linkedTickets, err := ticket.ListLinkedClearedAgentTickets(rail, db)
	if err != nil {
		return nil, err
	}
	linkedGroups := groupLinkedClearedTickets(linkedTickets)
	activeSessions := make(map[string]bool)
	for _, agent := range attached {
		if agent.SessionId != "" {
			activeSessions[agent.SessionId] = true
		}
	}
	for sessionId := range remarkGroups {
		activeSessions[sessionId] = true
	}
	for sessionId := range activeSessions {
		delete(linkedGroups, sessionId)
	}
	return linkedGroups, nil
}

type runningAgentsMode int

const (
	runningAgentsForSessionStatus runningAgentsMode = iota
	runningAgentsForSummary
)

func (c *Checker) runningAttachedAgents(rail miso.Rail, db *gorm.DB, mode runningAgentsMode) (map[string]*runningAttachmentSession, error) {
	var attached []ticket.AttachedAgent
	var err error
	if mode == runningAgentsForSummary {
		attached, err = ticket.ListAttachedAgentsNonDeleted(rail, db)
	} else {
		attached, err = ticket.ListAttachedAgents(rail, db)
	}
	if err != nil {
		return nil, errs.Wrapf(err, "failed to list attached agents for session status")
	}
	remarkTickets, err := ticket.ListRemarkAgentTickets(rail, db)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to list remark agent tickets for session status")
	}
	running := make(map[string]*runningAttachmentSession)
	add := func(sessionId string, ticketIds []string, spawnId string) {
		sessionId = strings.TrimSpace(sessionId)
		if sessionId == "" {
			return
		}
		info := running[sessionId]
		if info == nil {
			info = &runningAttachmentSession{}
			running[sessionId] = info
		}
		for _, id := range ticketIds {
			if id != "" && !slices.Contains(info.ticketIds, id) {
				info.ticketIds = append(info.ticketIds, id)
			}
		}
		if spawnId != "" && !slices.Contains(info.spawnIds, spawnId) {
			info.spawnIds = append(info.spawnIds, spawnId)
		}
	}
	for _, agent := range attached {
		if !c.Running(agent.RecordId) {
			continue
		}
		add(agent.SessionId, agent.TicketIds, agent.RecordId)
	}
	remarkGroups := groupRemarkTickets(remarkTickets)
	sessionIds := make([]string, 0, len(remarkGroups))
	for sessionId := range remarkGroups {
		sessionIds = append(sessionIds, sessionId)
	}
	sort.Strings(sessionIds)
	for _, sessionId := range sessionIds {
		state, ok := c.remarkSession(sessionId)
		if !ok || !state.Running {
			continue
		}
		add(sessionId, remarkGroups[sessionId], "")
	}
	homeChats, err := ticket.ListHomeAttachedAgentChats(rail, db)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to list home-attached Agent Chats for session status")
	}
	for _, chat := range homeChats {
		if !c.homeChatRunning(chat.SessionId) {
			continue
		}
		add(chat.SessionId, nil, "")
	}
	linkedGroups, err := listLinkedClearedGroups(rail, db, attached, remarkGroups)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to list linked cleared Agent Chats for session status")
	}
	linkedSessionIds := make([]string, 0, len(linkedGroups))
	for sessionId := range linkedGroups {
		linkedSessionIds = append(linkedSessionIds, sessionId)
	}
	sort.Strings(linkedSessionIds)
	for _, sessionId := range linkedSessionIds {
		state, ok := c.trackedSession(sessionId)
		if !ok {
			continue
		}
		if mode == runningAgentsForSummary {
			if !linkedClearedSessionRunning(state, c.sessionStatus(sessionId)) {
				continue
			}
		} else if !state.LinkedCleared || !state.Running {
			continue
		}
		add(sessionId, nil, "")
	}
	return running, nil
}

type sessionStatusSnapshot struct {
	statuses       map[string]string
	spawnStatuses  map[string]string
	tickets        map[string][]string
	subagentCounts map[string]int
	subagentNames  map[string][]string
}

func newSessionStatusSnapshot() sessionStatusSnapshot {
	return sessionStatusSnapshot{
		statuses:       map[string]string{},
		spawnStatuses:  map[string]string{},
		tickets:        map[string][]string{},
		subagentCounts: map[string]int{},
		subagentNames:  map[string][]string{},
	}
}

func (c *Checker) applySessionStatusSnapshot(next sessionStatusSnapshot, running map[string]*runningAttachmentSession) ([]string, []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	previous := c.sessionSnapshot
	previousCounts := previous.subagentCounts
	previousNames := previous.subagentNames
	seenIds := make(map[string]bool, len(previous.statuses)+len(next.statuses))
	for sessionId := range previous.statuses {
		seenIds[sessionId] = true
	}
	for sessionId := range next.statuses {
		seenIds[sessionId] = true
	}
	for sessionId := range previousCounts {
		seenIds[sessionId] = true
	}
	for sessionId := range next.subagentCounts {
		seenIds[sessionId] = true
	}
	for sessionId := range previousNames {
		seenIds[sessionId] = true
	}
	for sessionId := range next.subagentNames {
		seenIds[sessionId] = true
	}
	sessionIds := make([]string, 0, len(seenIds))
	for sessionId := range seenIds {
		sessionIds = append(sessionIds, sessionId)
	}
	sort.Strings(sessionIds)
	changed := make([]string, 0)
	changedSessions := make([]string, 0)
	added := make(map[string]bool)
	addTickets := func(ids []string) {
		for _, id := range ids {
			if id == "" || added[id] {
				continue
			}
			added[id] = true
			changed = append(changed, id)
		}
	}
	for _, sessionId := range sessionIds {
		statusChanged := previous.statuses[sessionId] != next.statuses[sessionId]
		namesChanged := !slices.Equal(previousNames[sessionId], next.subagentNames[sessionId])
		if !statusChanged && previousCounts[sessionId] == next.subagentCounts[sessionId] && !namesChanged {
			continue
		}
		changedSessions = append(changedSessions, sessionId)
		if !statusChanged {
			continue
		}
		if info := running[sessionId]; info != nil {
			addTickets(info.ticketIds)
		}
		addTickets(previous.tickets[sessionId])
	}
	nextTickets := make(map[string][]string, len(next.statuses))
	for sessionId := range next.statuses {
		if info := running[sessionId]; info != nil {
			nextTickets[sessionId] = append([]string(nil), info.ticketIds...)
		}
	}
	next.tickets = nextTickets
	c.sessionSnapshot = next
	return changed, changedSessions
}

func readOpenCodeEndpoint(rail miso.Rail) (openCodeEndpoint, bool) {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		rail.Warnf("OpenCode service unavailable: cannot resolve home directory")
		return openCodeEndpoint{}, false
	}
	data, err := os.ReadFile(filepath.Join(home, filepath.FromSlash(openCodeServicePath)))
	if err != nil {
		rail.Warnf("OpenCode service file unavailable: %v", err)
		return openCodeEndpoint{}, false
	}
	var raw struct {
		URL      string `json:"url"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		rail.Warnf("OpenCode service file invalid: %v", err)
		return openCodeEndpoint{}, false
	}
	if strings.TrimSpace(raw.URL) == "" {
		rail.Warnf("OpenCode service file has empty url")
		return openCodeEndpoint{}, false
	}
	u, err := url.Parse(strings.TrimSpace(raw.URL))
	if err != nil {
		rail.Warnf("OpenCode service url invalid: %v", err)
		return openCodeEndpoint{}, false
	}
	host := u.Hostname()
	if host == "" || host == "0.0.0.0" || host == "::" {
		if u.Host == "" && u.Port() == "" {
			rail.Warnf("OpenCode service url has no host or port: %q", raw.URL)
			return openCodeEndpoint{}, false
		}
		if port := u.Port(); port != "" {
			u.Host = net.JoinHostPort("127.0.0.1", port)
		} else {
			u.Host = "127.0.0.1"
		}
	}
	if u.Scheme == "" {
		u.Scheme = "http"
	}
	return openCodeEndpoint{baseURL: strings.TrimRight(u.String(), "/"), password: raw.Password}, true
}

type sessionStatusNode struct {
	outcome   string
	directory string
	title     string
}

type sessionStatusTree struct {
	nodes       map[string]sessionStatusNode
	subtrees    map[string][]string
	directories []string
}

func buildSessionStatusTree(sessions []openCodeSessionSummary, roots []string, rail miso.Rail, warnMissing bool) sessionStatusTree {
	nodes := make(map[string]sessionStatusNode, len(sessions))
	children := make(map[string][]string, len(sessions))
	for _, session := range sessions {
		id := strings.TrimSpace(session.ID)
		if id == "" {
			continue
		}
		nodes[id] = sessionStatusNode{
			outcome:   strings.TrimSpace(session.Outcome),
			directory: session.Location.Directory,
			title:     strings.TrimSpace(session.Title),
		}
		if parent := strings.TrimSpace(session.ParentID); parent != "" {
			children[parent] = append(children[parent], id)
		}
	}
	subtrees := make(map[string][]string, len(roots))
	directorySet := map[string]bool{}
	for _, root := range roots {
		root = strings.TrimSpace(root)
		if _, ok := nodes[root]; !ok {
			if warnMissing {
				rail.Warnf("OpenCode session %s not found in session list; session status unavailable", root)
			}
			continue
		}
		tree := descendantSessionIds(root, children)
		subtrees[root] = tree
		for _, id := range tree {
			if dir := nodes[id].directory; dir != "" {
				directorySet[dir] = true
			}
		}
	}
	directories := make([]string, 0, len(directorySet))
	for dir := range directorySet {
		directories = append(directories, dir)
	}
	sort.Strings(directories)
	return sessionStatusTree{nodes: nodes, subtrees: subtrees, directories: directories}
}

func fetchActiveSessionIds(oc openCodeClient) (map[string]bool, bool) {
	var activeEnvelope struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if !oc.getJSON("/api/session/active", nil, &activeEnvelope) {
		return nil, false
	}
	if activeEnvelope.Data == nil {
		oc.rail.Warnf("OpenCode /api/session/active returned no data; session status unavailable")
		return nil, false
	}
	active := make(map[string]bool, len(activeEnvelope.Data))
	for id := range activeEnvelope.Data {
		active[id] = true
	}
	return active, true
}

func fetchSessionWaitingIds(oc openCodeClient, directories []string) map[string]bool {
	waiting := map[string]bool{}
	for _, dir := range directories {
		forms, formsOk := fetchPendingSessions(oc, "/api/form", dir)
		permissions, permissionsOk := fetchPendingSessions(oc, "/api/permission/request", dir)
		if !formsOk || !permissionsOk {
			continue
		}
		for id := range forms {
			waiting[id] = true
		}
		for id := range permissions {
			waiting[id] = true
		}
	}
	return waiting
}

func evaluateSessionSubtree(root string, tree []string, nodes map[string]sessionStatusNode, waiting, active map[string]bool, outcome string) (string, int, []string) {
	waitingInTree := false
	activeInTree := false
	activeDescendants := 0
	var names []string
	for _, id := range tree {
		if waiting[id] {
			waitingInTree = true
		}
		if active[id] {
			activeInTree = true
			if id != root && !waiting[id] {
				activeDescendants++
				if title := nodes[id].title; title != "" {
					names = append(names, title)
				}
			}
		}
	}
	status := SessionStatusIdle
	switch {
	case waitingInTree:
		status = SessionStatusWaiting
	case activeInTree:
		status = SessionStatusWorking
	case outcome == sessionOutcomeFailed:
		status = SessionStatusError
	}
	return status, activeDescendants, names
}

func deriveSessionStatusSnapshot(oc openCodeClient, running map[string]*runningAttachmentSession) sessionStatusSnapshot {
	next := newSessionStatusSnapshot()
	var info map[string]json.RawMessage
	if !oc.getJSON("/api/info", nil, &info) {
		return next
	}
	if info == nil {
		oc.rail.Warnf("OpenCode /api/info returned no data; session status unavailable")
		return next
	}
	var sessionsEnvelope struct {
		Data *[]openCodeSessionSummary `json:"data"`
	}
	if !oc.getJSON("/api/session", url.Values{"limit": {"100"}, "order": {"desc"}}, &sessionsEnvelope) {
		return next
	}
	if sessionsEnvelope.Data == nil {
		oc.rail.Warnf("OpenCode /api/session returned no data; session status unavailable")
		return next
	}
	active, activeOK := fetchActiveSessionIds(oc)
	if !activeOK {
		return next
	}
	roots := make([]string, 0, len(running))
	for sessionId := range running {
		roots = append(roots, sessionId)
	}
	tree := buildSessionStatusTree(*sessionsEnvelope.Data, roots, oc.rail, true)
	waiting := fetchSessionWaitingIds(oc, tree.directories)
	for sessionId, subtree := range tree.subtrees {
		status, count, names := evaluateSessionSubtree(sessionId, subtree, tree.nodes, waiting, active, tree.nodes[sessionId].outcome)
		if count > 0 {
			next.subagentCounts[sessionId] = count
		}
		if len(names) > 0 {
			next.subagentNames[sessionId] = names
		}
		next.statuses[sessionId] = status
	}
	return next
}
func descendantSessionIds(root string, children map[string][]string) []string {
	result := []string{root}
	visited := map[string]bool{root: true}
	for index := 0; index < len(result); index++ {
		for _, child := range children[result[index]] {
			if visited[child] {
				continue
			}
			visited[child] = true
			result = append(result, child)
		}
	}
	return result
}

func fetchPendingSessions(oc openCodeClient, path, directory string) (map[string]bool, bool) {
	var envelope struct {
		Data *[]struct {
			SessionID string `json:"sessionID"`
		} `json:"data"`
	}
	if !oc.getJSON(path, url.Values{"location[directory]": {directory}}, &envelope) {
		return nil, false
	}
	if envelope.Data == nil {
		oc.rail.Warnf("OpenCode %s returned no data for %s; treating directory as having no pending input", path, directory)
		return nil, false
	}
	result := make(map[string]bool, len(*envelope.Data))
	for _, item := range *envelope.Data {
		if item.SessionID != "" {
			result[item.SessionID] = true
		}
	}
	return result, true
}

func openCodeResponseIsLocationNotFound(resp *http.Response) bool {
	if resp.StatusCode != http.StatusNotFound {
		return false
	}
	return readOpenCodeErrorResponse(resp).Tag == openCodeErrorTagLocationNotFound
}

func (oc openCodeClient) getJSON(path string, query url.Values, out any) bool {
	_, ok := oc.getJSONStatus(path, query, out)
	return ok
}

func (oc openCodeClient) getJSONStatus(path string, query url.Values, out any) (int, bool) {
	requestCtx, cancel := context.WithTimeout(oc.ctx, openCodeRequestTimeout)
	defer cancel()
	target := oc.endpoint.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, target, nil)
	if err != nil {
		oc.rail.Warnf("OpenCode request %s failed: %v", path, err)
		return 0, false
	}
	req.SetBasicAuth("opencode", oc.endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		if oc.ctx.Err() == nil {
			oc.rail.Warnf("OpenCode request %s failed: %v", path, err)
		}
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if !openCodeResponseIsLocationNotFound(resp) {
			oc.rail.Warnf("OpenCode request %s returned status %d", path, resp.StatusCode)
		}
		return resp.StatusCode, false
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		oc.rail.Warnf("OpenCode request %s decode failed: %v", path, err)
		return resp.StatusCode, false
	}
	return resp.StatusCode, true
}

func (c *Checker) sessionStatus(sessionId string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sessionSnapshot.statuses[sessionId]
}

func (c *Checker) SessionStatus(sessionId string) string {
	if c == nil {
		return ""
	}
	return c.sessionStatus(sessionId)
}

func (c *Checker) spawnStatus(spawnId string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sessionSnapshot.spawnStatuses[spawnId]
}

func (c *Checker) subagentCount(sessionId string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sessionSnapshot.subagentCounts[sessionId]
}

func (c *Checker) subagentNames(sessionId string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	names := c.sessionSnapshot.subagentNames[sessionId]
	if len(names) == 0 {
		return nil
	}
	return append([]string(nil), names...)
}

func applyAttachmentSessionStatus(attachment *ticket.AgentAttachment, status string) {
	if attachment == nil {
		return
	}
	if !attachment.Running {
		status = ""
	}
	if sessionStatusLabel(status) == "" {
		status = ""
	}
	attachment.SessionStatus = status
	attachment.SessionStatusLabel = sessionStatusLabel(status)
}

func (c *Checker) Summarize(rail miso.Rail, db *gorm.DB) (AgentSummary, error) {
	if c == nil {
		return AgentSummary{Attached: 0, States: sessionSummaryStates(nil)}, nil
	}
	running, err := c.runningAttachedAgents(rail, db, runningAgentsForSummary)
	if err != nil {
		return AgentSummary{}, err
	}
	sessionIds := make([]string, 0, len(running))
	for sessionId := range running {
		sessionIds = append(sessionIds, sessionId)
	}
	sort.Strings(sessionIds)
	counts := make(map[string]int, len(sessionStatusMetadata))
	attached := 0
	for _, sessionId := range sessionIds {
		status := c.runningSessionStatus(sessionId, running[sessionId])
		if status == "" {
			continue
		}
		attached++
		counts[status]++
	}
	return AgentSummary{Attached: attached, States: sessionSummaryStates(counts)}, nil
}

func (c *Checker) runningSessionStatus(sessionId string, info *runningAttachmentSession) string {
	if info == nil {
		return ""
	}
	for _, spawnId := range info.spawnIds {
		if status := c.spawnStatus(spawnId); status != "" {
			return status
		}
	}
	if len(info.spawnIds) > 0 {
		return ""
	}
	return c.sessionStatus(sessionId)
}

func sessionSummaryStates(counts map[string]int) []AgentSummaryState {
	states := make([]AgentSummaryState, 0, len(sessionStatusMetadata))
	for _, meta := range sessionStatusMetadata {
		states = append(states, AgentSummaryState{
			Value: meta.value,
			Label: meta.label,
			Count: counts[meta.value],
		})
	}
	return states
}
