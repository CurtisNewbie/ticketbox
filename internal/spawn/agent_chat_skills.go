package spawn

import (
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	openCodeToolSkillName      = "skill"
	agentChatSkillTailInterval = 30 * time.Second
)

type agentChatSkillState struct {
	Skills         []string
	Watermark      string
	RevertBoundary string
}

type agentChatSkillCollectedMessage struct {
	message openCodeMessage
	visible bool
}

type agentChatSkillTailResult struct {
	changed bool
	err     error
}

type agentChatSkillTailFlight struct {
	mu         sync.Mutex
	cond       *sync.Cond
	refs       int
	running    bool
	pending    bool
	scanId     uint64
	finishedId uint64
	result     agentChatSkillTailResult
}

var agentChatSkillFlights = struct {
	mu        sync.Mutex
	bySession map[string]*agentChatSkillTailFlight
}{bySession: make(map[string]*agentChatSkillTailFlight)}

func agentChatSkillFlight(sessionId string) *agentChatSkillTailFlight {
	agentChatSkillFlights.mu.Lock()
	defer agentChatSkillFlights.mu.Unlock()
	flight := agentChatSkillFlights.bySession[sessionId]
	if flight == nil {
		flight = &agentChatSkillTailFlight{}
		flight.cond = sync.NewCond(&flight.mu)
		agentChatSkillFlights.bySession[sessionId] = flight
	}
	flight.refs++
	return flight
}

func releaseAgentChatSkillFlight(sessionId string, flight *agentChatSkillTailFlight) {
	agentChatSkillFlights.mu.Lock()
	defer agentChatSkillFlights.mu.Unlock()
	flight.refs--
	if flight.refs == 0 && agentChatSkillFlights.bySession[sessionId] == flight {
		delete(agentChatSkillFlights.bySession, sessionId)
	}
}

func (c *Checker) CheckAgentChatSkills(rail miso.Rail, db *gorm.DB) {
	rows := make([]ticket.AgentChat, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(ticket.TableAgentChat).
		Select("session_id").
		Order("session_id").
		Scan(&rows); err != nil {
		rail.Warnf("Failed to list Agent Chats for loaded skills sweep: %v", err)
		return
	}
	for _, row := range rows {
		sessionId := strings.TrimSpace(row.SessionId)
		if sessionId == "" {
			continue
		}
		changed, err := tailAgentChatSkills(rail, db, sessionId)
		if err != nil {
			rail.Warnf("Loaded skills tail failed for Agent Chat %s: %v", sessionId, err)
			continue
		}
		if changed {
			ticket.NotifyAgentChatRefresh(sessionId)
		}
	}
}

func tailAgentChatSkillsBestEffort(rail miso.Rail, db *gorm.DB, sessionId string) {
	if _, err := tailAgentChatSkills(rail, db, sessionId); err != nil {
		rail.Warnf("Failed to tail loaded skills for Agent Chat %s: %v", sessionId, err)
	}
}

func tailAgentChatSkills(rail miso.Rail, db *gorm.DB, sessionId string) (bool, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return false, nil
	}
	flight := agentChatSkillFlight(id)
	defer releaseAgentChatSkillFlight(id, flight)
	flight.mu.Lock()
	if flight.running {
		flight.pending = true
		target := flight.scanId + 1
		for flight.finishedId < target {
			flight.cond.Wait()
		}
		result := flight.result
		flight.mu.Unlock()
		return result.changed, result.err
	}
	flight.running = true
	completed := false
	defer func() {
		if completed {
			return
		}
		flight.mu.Lock()
		flight.running = false
		flight.pending = false
		flight.cond.Broadcast()
		flight.mu.Unlock()
	}()
	for {
		flight.scanId++
		scanId := flight.scanId
		flight.mu.Unlock()
		result := runAgentChatSkillTail(rail, db, id)
		flight.mu.Lock()
		flight.finishedId = scanId
		flight.result = result
		if flight.pending {
			flight.pending = false
			continue
		}
		flight.running = false
		flight.cond.Broadcast()
		flight.mu.Unlock()
		completed = true
		return result.changed, result.err
	}
}

func runAgentChatSkillTail(rail miso.Rail, db *gorm.DB, id string) agentChatSkillTailResult {
	row, found, err := ticket.FindAgentChatRow(rail, db, id)
	if err != nil {
		return agentChatSkillTailResult{err: err}
	}
	if !found {
		return agentChatSkillTailResult{}
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return agentChatSkillTailResult{err: codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")}
	}
	session, err := fetchOpenCodeSession(endpoint, id)
	if err != nil {
		return agentChatSkillTailResult{err: err}
	}
	activeBoundary := ""
	if session.Revert != nil {
		activeBoundary = strings.TrimSpace(session.Revert.MessageID)
	}
	current := agentChatSkillState{
		Skills:         ticket.ParseAgentChatLoadedSkills(row.LoadedSkills),
		Watermark:      strings.TrimSpace(row.SkillsWatermark),
		RevertBoundary: strings.TrimSpace(row.SkillsRevertBoundary),
	}
	next, err := scanAgentChatSkillState(endpoint, id, current, activeBoundary)
	if err != nil {
		return agentChatSkillTailResult{err: err}
	}
	if agentChatSkillStateEqual(current, next) {
		return agentChatSkillTailResult{}
	}
	if err := ticket.UpdateAgentChatSkills(rail, db, id, next.Skills, next.Watermark, next.RevertBoundary); err != nil {
		return agentChatSkillTailResult{err: err}
	}
	return agentChatSkillTailResult{changed: !reflect.DeepEqual(current.Skills, next.Skills)}
}

func agentChatSkillStateEqual(a, b agentChatSkillState) bool {
	return reflect.DeepEqual(a.Skills, b.Skills) && a.Watermark == b.Watermark && a.RevertBoundary == b.RevertBoundary
}

func scanAgentChatSkillState(endpoint openCodeEndpoint, sessionId string, current agentChatSkillState, activeBoundary string) (agentChatSkillState, error) {
	rebuild := current.Watermark == "" || current.RevertBoundary != activeBoundary
	collected := make([]agentChatSkillCollectedMessage, 0)
	seenCursors := make(map[string]bool)
	cursor := ""
	pastBoundary := activeBoundary == ""
	boundarySeen := activeBoundary == ""
	for {
		if seenCursors[cursor] {
			return agentChatSkillState{}, codedErr(ErrCodeAgentChatFailed, "OpenCode message pages for session %s loop at cursor %q", sessionId, cursor)
		}
		seenCursors[cursor] = true
		page, err := fetchOpenCodeMessagePage(endpoint, sessionId, cursor)
		if err != nil {
			return agentChatSkillState{}, err
		}
		stop := false
		for _, message := range page.Data {
			messageId := strings.TrimSpace(message.ID)
			visible := true
			if !pastBoundary {
				visible = false
				if messageId == activeBoundary {
					pastBoundary = true
					boundarySeen = true
				}
			}
			collected = append(collected, agentChatSkillCollectedMessage{message: message, visible: visible})
			if visible {
				if _, ok := openCodeCompactionMessageText(message); ok {
					stop = true
					break
				}
			}
			if !rebuild && messageId != "" && messageId == current.Watermark {
				if !visible {
					rebuild = true
					continue
				}
				stop = true
				break
			}
		}
		if stop {
			break
		}
		next := strings.TrimSpace(page.Cursor.Next)
		if next == "" {
			break
		}
		cursor = next
	}
	if activeBoundary != "" && !boundarySeen {
		return agentChatSkillState{}, codedErr(ErrCodeAgentChatFailed, "OpenCode revert boundary %s was not found in session %s history", activeBoundary, sessionId)
	}
	visibleMessages := make([]openCodeMessage, 0, len(collected))
	for i := len(collected) - 1; i >= 0; i-- {
		if collected[i].visible {
			visibleMessages = append(visibleMessages, collected[i].message)
		}
	}
	var skills []string
	if !rebuild {
		if watermarkIndex := openCodeMessageIndex(visibleMessages, current.Watermark); watermarkIndex >= 0 {
			skills = applyAgentChatSkillMessages(current.Skills, visibleMessages[watermarkIndex+1:])
		} else {
			skills = applyAgentChatSkillMessages(nil, visibleMessages)
		}
	} else {
		skills = applyAgentChatSkillMessages(nil, visibleMessages)
	}
	if skills == nil {
		skills = make([]string, 0)
	}
	fallbackWatermark := ""
	if !rebuild {
		fallbackWatermark = current.Watermark
	}
	return agentChatSkillState{
		Skills:         skills,
		Watermark:      newestAgentChatSkillWatermark(visibleMessages, fallbackWatermark),
		RevertBoundary: activeBoundary,
	}, nil
}

func openCodeMessageIndex(messages []openCodeMessage, messageId string) int {
	id := strings.TrimSpace(messageId)
	if id == "" {
		return -1
	}
	for i, message := range messages {
		if strings.TrimSpace(message.ID) == id {
			return i
		}
	}
	return -1
}

func isPendingAgentChatSkillMessage(message openCodeMessage) bool {
	switch strings.TrimSpace(message.Status) {
	case openCodeMessageStatusPending, openCodeMessageStatusQueued:
		return true
	}
	return false
}

func newestAgentChatSkillWatermark(messages []openCodeMessage, fallback string) string {
	cutoff := len(messages)
	for i, message := range messages {
		if isPendingAgentChatSkillMessage(message) {
			cutoff = i
			break
		}
	}
	for i := cutoff - 1; i >= 0; i-- {
		if id := strings.TrimSpace(messages[i].ID); id != "" {
			return id
		}
	}
	return fallback
}

func applyAgentChatSkillMessages(base []string, messages []openCodeMessage) []string {
	skills := make([]string, 0, len(base))
	seen := make(map[string]bool, len(base))
	for _, id := range base {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		skills = append(skills, id)
	}
	for _, message := range messages {
		if isPendingAgentChatSkillMessage(message) {
			continue
		}
		if _, ok := openCodeCompactionMessageText(message); ok {
			skills = make([]string, 0)
			seen = make(map[string]bool)
			continue
		}
		if message.Type != openCodeMessageTypeAssistant {
			continue
		}
		for _, part := range message.Content {
			toolPart, ok := openCodeToolPart(part)
			if !ok {
				continue
			}
			if toolPart.Name != openCodeToolSkillName || toolPart.Status != agentChatToolStatusCompleted {
				continue
			}
			rawId, ok := toolPart.Input["id"].(string)
			if !ok {
				continue
			}
			skillId := strings.TrimSpace(rawId)
			if skillId == "" || seen[skillId] {
				continue
			}
			seen[skillId] = true
			skills = append(skills, skillId)
		}
	}
	return skills
}
