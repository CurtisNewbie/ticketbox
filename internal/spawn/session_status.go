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
	openCodeRequestTimeout = 2 * time.Second
	openCodeServicePath    = ".local/state/opencode/service.json"
	sessionOutcomeFailed   = "failed"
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

var openCodeHTTPClient = &http.Client{}

func (c *Checker) CheckSessionStatus(rail miso.Rail, db *gorm.DB) error {
	return c.checkSessionStatus(rail, rail, db)
}

func (c *Checker) checkSessionStatus(ctx context.Context, rail miso.Rail, db *gorm.DB) error {
	if ctx.Err() != nil {
		return nil
	}
	running, err := c.runningAttachedAgents(rail, db, false)
	if err != nil {
		return err
	}
	if len(running) == 0 {
		changed, changedSessions, activated := c.applySessionStatuses(nil, nil, nil)
		if len(changed) > 0 {
			ticket.NotifyAgentAttachmentStateChanges(changed)
		}
		if len(changedSessions) > 0 {
			ticket.NotifyAgentChatsChanged(changedSessions)
		}
		for _, sessionId := range activated {
			if err := ticket.MarkAgentChatUnread(rail, db, sessionId); err != nil {
				return err
			}
		}
		return nil
	}

	derived := map[string]string{}
	if endpoint, ok := readOpenCodeEndpoint(rail); ok {
		derived = deriveSessionStatuses(openCodeClient{ctx: ctx, rail: rail, endpoint: endpoint}, running)
	}
	if ctx.Err() != nil {
		return nil
	}

	nextSession := make(map[string]string, len(derived))
	nextSpawn := map[string]string{}
	for sessionId, status := range derived {
		if status == "" {
			continue
		}
		nextSession[sessionId] = status
		if info := running[sessionId]; info != nil {
			for _, spawnId := range info.spawnIds {
				nextSpawn[spawnId] = status
			}
		}
	}
	changed, changedSessions, activated := c.applySessionStatuses(nextSession, nextSpawn, running)
	if len(changed) > 0 {
		ticket.NotifyAgentAttachmentStateChanges(changed)
	}
	if len(changedSessions) > 0 {
		ticket.NotifyAgentChatsChanged(changedSessions)
	}
	for _, sessionId := range activated {
		if err := ticket.MarkAgentChatUnread(rail, db, sessionId); err != nil {
			return err
		}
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

func (c *Checker) runningAttachedAgents(rail miso.Rail, db *gorm.DB, nonDeletedOnly bool) (map[string]*runningAttachmentSession, error) {
	var attached []ticket.AttachedAgent
	var err error
	if nonDeletedOnly {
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
	if !nonDeletedOnly {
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
			if !ok || !state.LinkedCleared || !state.Running {
				continue
			}
			add(sessionId, nil, "")
		}
	}
	return running, nil
}

func (c *Checker) applySessionStatuses(nextSession, nextSpawn map[string]string, running map[string]*runningAttachmentSession) ([]string, []string, []string) {
	if nextSession == nil {
		nextSession = map[string]string{}
	}
	if nextSpawn == nil {
		nextSpawn = map[string]string{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	previousSession := c.sessionStatuses
	previousTickets := c.sessionStatusTickets
	seenIds := make(map[string]bool, len(previousSession)+len(nextSession))
	for sessionId := range previousSession {
		seenIds[sessionId] = true
	}
	for sessionId := range nextSession {
		seenIds[sessionId] = true
	}
	sessionIds := make([]string, 0, len(seenIds))
	for sessionId := range seenIds {
		sessionIds = append(sessionIds, sessionId)
	}
	sort.Strings(sessionIds)
	changed := make([]string, 0)
	changedSessions := make([]string, 0)
	activatedSessions := make([]string, 0)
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
		if previousSession[sessionId] == nextSession[sessionId] {
			continue
		}
		changedSessions = append(changedSessions, sessionId)
		if nextSession[sessionId] == SessionStatusWorking || nextSession[sessionId] == SessionStatusWaiting {
			activatedSessions = append(activatedSessions, sessionId)
		}
		if info := running[sessionId]; info != nil {
			addTickets(info.ticketIds)
		}
		addTickets(previousTickets[sessionId])
	}
	nextTickets := make(map[string][]string, len(nextSession))
	for sessionId := range nextSession {
		if info := running[sessionId]; info != nil {
			nextTickets[sessionId] = append([]string(nil), info.ticketIds...)
		}
	}
	c.sessionStatuses = nextSession
	c.spawnStatuses = nextSpawn
	c.sessionStatusTickets = nextTickets
	return changed, changedSessions, activatedSessions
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

func deriveSessionStatuses(oc openCodeClient, running map[string]*runningAttachmentSession) map[string]string {
	result := map[string]string{}
	var info map[string]json.RawMessage
	if !oc.getJSON("/api/info", nil, &info) {
		return result
	}
	if info == nil {
		oc.rail.Warnf("OpenCode /api/info returned no data; session status unavailable")
		return result
	}
	var sessionsEnvelope struct {
		Data *[]struct {
			ID       string `json:"id"`
			ParentID string `json:"parentID"`
			Outcome  string `json:"outcome"`
			Location struct {
				Directory string `json:"directory"`
			} `json:"location"`
		} `json:"data"`
	}
	if !oc.getJSON("/api/session", url.Values{"limit": {"100"}, "order": {"desc"}}, &sessionsEnvelope) {
		return result
	}
	if sessionsEnvelope.Data == nil {
		oc.rail.Warnf("OpenCode /api/session returned no data; session status unavailable")
		return result
	}
	sessions := *sessionsEnvelope.Data
	var activeEnvelope struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if !oc.getJSON("/api/session/active", nil, &activeEnvelope) {
		return result
	}
	if activeEnvelope.Data == nil {
		oc.rail.Warnf("OpenCode /api/session/active returned no data; session status unavailable")
		return result
	}
	active := make(map[string]bool, len(activeEnvelope.Data))
	for id := range activeEnvelope.Data {
		active[id] = true
	}

	type sessionInfo struct {
		outcome   string
		directory string
	}
	byID := make(map[string]sessionInfo, len(sessions))
	children := make(map[string][]string)
	for _, s := range sessions {
		if s.ID == "" {
			continue
		}
		byID[s.ID] = sessionInfo{outcome: s.Outcome, directory: s.Location.Directory}
		if s.ParentID != "" {
			children[s.ParentID] = append(children[s.ParentID], s.ID)
		}
	}

	subtrees := make(map[string][]string, len(running))
	directorySet := map[string]bool{}
	for sessionId := range running {
		if _, ok := byID[sessionId]; !ok {
			oc.rail.Warnf("OpenCode session %s not found in session list; session status unavailable", sessionId)
			continue
		}
		tree := descendantSessionIds(sessionId, children)
		subtrees[sessionId] = tree
		for _, id := range tree {
			if dir := byID[id].directory; dir != "" {
				directorySet[dir] = true
			}
		}
	}
	directories := make([]string, 0, len(directorySet))
	for dir := range directorySet {
		directories = append(directories, dir)
	}
	sort.Strings(directories)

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

	for sessionId, tree := range subtrees {
		waitingInTree := false
		activeInTree := false
		for _, id := range tree {
			if waiting[id] {
				waitingInTree = true
			}
			if active[id] {
				activeInTree = true
			}
		}
		switch {
		case waitingInTree:
			result[sessionId] = SessionStatusWaiting
		case activeInTree:
			result[sessionId] = SessionStatusWorking
		case byID[sessionId].outcome == sessionOutcomeFailed:
			result[sessionId] = SessionStatusError
		default:
			result[sessionId] = SessionStatusIdle
		}
	}
	return result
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
		oc.rail.Warnf("OpenCode request %s returned status %d", path, resp.StatusCode)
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
	return c.sessionStatuses[sessionId]
}

func (c *Checker) spawnStatus(spawnId string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.spawnStatuses[spawnId]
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
	running, err := c.runningAttachedAgents(rail, db, true)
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
