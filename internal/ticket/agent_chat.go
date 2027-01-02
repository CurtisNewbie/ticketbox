package ticket

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"github.com/curtisnewbie/miso/util/syncx"
	"gorm.io/gorm"
)

const TableAgentChat = "agent_chat"

const (
	ErrCodeAgentChatNotFound = "AGENT_CHAT_NOT_FOUND"
	ErrCodeAgentChatAttached = "AGENT_CHAT_ATTACHED"
	ErrCodeAgentChatExists   = "AGENT_CHAT_EXISTS"
)

const defaultAgentChatAgent = "opencode"

type AgentChat struct {
	RecordId             string    `json:"-" gorm:"primaryKey;size:27"`
	SessionId            string    `json:"sessionId" gorm:"not null;uniqueIndex"`
	Agent                string    `json:"agent" gorm:"not null;default:'opencode'"`
	Unread               bool      `json:"unread" gorm:"not null;default:false"`
	PrototypeHintSent    bool      `json:"-" gorm:"not null;default:false"`
	Home                 string    `json:"home" gorm:"not null;default:''"`
	TmuxSession          string    `json:"tmuxSession" gorm:"not null;default:''"`
	TmuxWindowId         string    `json:"tmuxWindowId" gorm:"not null;default:''"`
	TmuxWindowName       string    `json:"tmuxWindowName" gorm:"not null;default:''"`
	SessionTitle         string    `json:"sessionTitle" gorm:"not null;default:''"`
	LoadedSkills         string    `json:"-" gorm:"type:json;not null;default:'[]'"`
	SkillsWatermark      string    `json:"-" gorm:"not null;default:''"`
	SkillsRevertBoundary string    `json:"-" gorm:"not null;default:''"`
	CreatedAt            atom.Time `json:"createdAt" gorm:"not null"`
}

func (AgentChat) TableName() string {
	return TableAgentChat
}

type AgentChatAttachedTicket struct {
	Id     string `json:"id"`
	Title  string `json:"title"`
	Home   string `json:"home"`
	Status string `json:"status"`
}

type AgentChatContextUsage struct {
	UsedTokens       int64  `json:"usedTokens"`
	LimitTokens      int64  `json:"limitTokens"`
	InputTokens      *int64 `json:"inputTokens,omitempty"`
	CacheReadTokens  *int64 `json:"cacheReadTokens,omitempty"`
	CacheWriteTokens *int64 `json:"cacheWriteTokens,omitempty"`
}

type AgentChatLastResponse struct {
	ModelId         string `json:"modelId,omitempty"`
	DurationMs      int64  `json:"durationMs,omitempty"`
	OutputTokens    int64  `json:"outputTokens,omitempty"`
	SpeedDurationMs int64  `json:"speedDurationMs,omitempty"`
}

type AgentChatUsage struct {
	Responses        int64 `json:"responses,omitempty"`
	OutputTokens     int64 `json:"outputTokens,omitempty"`
	InputTokens      int64 `json:"inputTokens,omitempty"`
	CacheReadTokens  int64 `json:"cacheReadTokens,omitempty"`
	CacheWriteTokens int64 `json:"cacheWriteTokens,omitempty"`
	DurationMs       int64 `json:"durationMs,omitempty"`
}

type AgentChatEntry struct {
	SessionId            string                    `json:"sessionId"`
	SessionName          string                    `json:"sessionName"`
	StoredSessionTitle   string                    `json:"-"`
	Agent                string                    `json:"agent"`
	Home                 string                    `json:"home"`
	HomeAttached         bool                      `json:"homeAttached"`
	Unread               bool                      `json:"unread"`
	AttachedTicketIds    []string                  `json:"attachedTicketIds"`
	AttachedTickets      []AgentChatAttachedTicket `json:"attachedTickets"`
	CreatedByWorker      bool                      `json:"createdByWorker"`
	WorkerState          string                    `json:"workerState"`
	Running              bool                      `json:"running"`
	CanCloseTmux         bool                      `json:"canCloseTmux"`
	SessionStatus        string                    `json:"sessionStatus"`
	SessionStatusLabel   string                    `json:"sessionStatusLabel"`
	RunningSubagentCount int                       `json:"runningSubagentCount,omitempty"`
	RunningSubagentNames []string                  `json:"runningSubagentNames,omitempty"`
	ContextUsage         *AgentChatContextUsage    `json:"contextUsage,omitempty"`
	ContextUsageError    bool                      `json:"contextUsageError,omitempty"`
	LastResponse         *AgentChatLastResponse    `json:"lastResponse,omitempty"`
	SessionUsage         *AgentChatUsage           `json:"sessionUsage,omitempty"`
	SessionUsageError    bool                      `json:"sessionUsageError,omitempty"`
	LoadedSkills         []string                  `json:"loadedSkills"`
	CreatedAt            atom.Time                 `json:"createdAt"`
}

type agentChatAttachment struct {
	agent     string
	ticketIds []string
}

var agentChatLocks = syncx.NewKeyedLock()

func currentAgentChatAttachments(rail miso.Rail, db *gorm.DB) (map[string]*agentChatAttachment, error) {
	attached, err := ListAttachedAgentsNonDeleted(rail, db)
	if err != nil {
		return nil, err
	}
	remarkTickets, err := ListRemarkAgentTickets(rail, db)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*agentChatAttachment)
	add := func(sessionId, agent string, ticketIds []string) {
		sessionId = strings.TrimSpace(sessionId)
		if sessionId == "" {
			return
		}
		item := result[sessionId]
		if item == nil {
			item = &agentChatAttachment{agent: agent}
			result[sessionId] = item
		}
		if item.agent == "" {
			item.agent = agent
		}
		for _, id := range ticketIds {
			if id != "" && !containsString(item.ticketIds, id) {
				item.ticketIds = append(item.ticketIds, id)
			}
		}
	}
	for _, agent := range attached {
		add(agent.SessionId, agent.Agent, agent.TicketIds)
	}
	for _, remark := range remarkTickets {
		add(remark.SessionId, defaultAgentChatAgent, []string{remark.TicketId})
	}
	links, err := listNonDeletedAgentChatLinks(rail, db)
	if err != nil {
		return nil, err
	}
	for _, link := range links {
		add(link.SessionId, defaultAgentChatAgent, []string{link.TicketId})
	}
	for _, item := range result {
		sort.Strings(item.ticketIds)
	}
	return result, nil
}

func currentAgentChatAttachment(rail miso.Rail, db *gorm.DB, sessionId string) (*agentChatAttachment, error) {
	attachments, err := currentAgentChatAttachments(rail, db)
	if err != nil {
		return nil, err
	}
	attachment := attachments[sessionId]
	if attachment == nil || len(attachment.ticketIds) == 0 {
		return nil, nil
	}
	return attachment, nil
}

func agentChatRowExists(rail miso.Rail, db *gorm.DB, sessionId string) (bool, error) {
	var row struct {
		SessionId string `gorm:"column:session_id"`
	}
	n, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Select("session_id").
		Eq("session_id", sessionId).
		Limit(1).
		Scan(&row)
	if err != nil {
		return false, errs.Wrapf(err, "failed to load Agent Chat %s", sessionId)
	}
	return n > 0, nil
}

func loadAgentChatUnread(rail miso.Rail, db *gorm.DB, sessionId string) (bool, bool, error) {
	var row struct {
		SessionId string `gorm:"column:session_id"`
		Unread    bool   `gorm:"column:unread"`
	}
	n, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Select("session_id, unread").
		Eq("session_id", sessionId).
		Limit(1).
		Scan(&row)
	if err != nil {
		return false, false, errs.Wrapf(err, "failed to load Agent Chat %s", sessionId)
	}
	return row.Unread, n > 0, nil
}

func LockAgentChat(sessionId string) func() {
	return agentChatLocks.Lock(strings.TrimSpace(sessionId))
}

func MarkAgentChatPrototypeHintSent(rail miso.Rail, db *gorm.DB, sessionId string) error {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return nil
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Eq("session_id", id).
		NotInsertModelFields().
		Set("prototype_hint_sent", true).
		UpdateAny(); err != nil {
		return errs.Wrapf(err, "failed to mark Prototype Hint sent for Agent Chat %s", id)
	}
	return nil
}

func ListKnownAgentSessionIds(rail miso.Rail, db *gorm.DB) (map[string]bool, error) {
	known := make(map[string]bool)
	attachments, err := currentAgentChatAttachments(rail, db)
	if err != nil {
		return nil, err
	}
	for sessionId := range attachments {
		known[sessionId] = true
	}
	rows := make([]struct {
		SessionId string `gorm:"column:session_id"`
	}, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Select("session_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Agent Chat session ids")
	}
	for _, row := range rows {
		if id := strings.TrimSpace(row.SessionId); id != "" {
			known[id] = true
		}
	}
	return known, nil
}

type CreateHomeAgentChatParam struct {
	SessionId      string
	Agent          string
	Home           string
	TmuxSession    string
	TmuxWindowId   string
	TmuxWindowName string
}

func AgentChatHomeAttached(row AgentChat) bool {
	return strings.TrimSpace(row.Home) != "" &&
		strings.TrimSpace(row.TmuxSession) != "" &&
		strings.TrimSpace(row.TmuxWindowId) != ""
}

func FindAgentChatRow(rail miso.Rail, db *gorm.DB, sessionId string) (AgentChat, bool, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChat{}, false, nil
	}
	var row AgentChat
	n, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Eq("session_id", id).
		Limit(1).
		Scan(&row)
	if err != nil {
		return AgentChat{}, false, errs.Wrapf(err, "failed to load Agent Chat %s", id)
	}
	return row, n > 0, nil
}

func ListHomeAttachedAgentChats(rail miso.Rail, db *gorm.DB) ([]AgentChat, error) {
	rows := make([]AgentChat, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Where("home <> '' AND tmux_session <> '' AND tmux_window_id <> ''").
		Order("session_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list home-attached Agent Chats")
	}
	return rows, nil
}

type SetHomeAgentChatTargetParam struct {
	SessionId      string
	Home           string
	TmuxSession    string
	TmuxWindowId   string
	TmuxWindowName string
}

func SetHomeAgentChatTarget(rail miso.Rail, db *gorm.DB, p SetHomeAgentChatTargetParam) error {
	id := strings.TrimSpace(p.SessionId)
	if id == "" {
		return validationErr("Session id is required")
	}
	home := strings.TrimSpace(p.Home)
	if home == "" {
		return validationErr("Home is required")
	}
	unlock := agentChatLocks.Lock(id)
	_, found, err := FindAgentChatRow(rail, db, id)
	if err != nil {
		unlock()
		return err
	}
	if !found {
		unlock()
		return errs.NewErrfCode(ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Eq("session_id", id).
		NotInsertModelFields().
		Set("home", home).
		Set("tmux_session", strings.TrimSpace(p.TmuxSession)).
		Set("tmux_window_id", strings.TrimSpace(p.TmuxWindowId)).
		Set("tmux_window_name", strings.TrimSpace(p.TmuxWindowName)).
		UpdateAny(); err != nil {
		unlock()
		return errs.Wrapf(err, "failed to set tmux target for Agent Chat %s", id)
	}
	unlock()
	NotifyAgentChatsChanged([]string{id})
	return nil
}

type SetAgentSpawnTmuxTargetParam struct {
	SessionId      string
	TmuxSession    string
	TmuxWindowId   string
	TmuxWindowName string
}

func SetAgentSpawnTmuxTarget(rail miso.Rail, db *gorm.DB, p SetAgentSpawnTmuxTargetParam) error {
	id := strings.TrimSpace(p.SessionId)
	if id == "" {
		return validationErr("Session id is required")
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableAgentSpawn).
		Eq("session_id", id).
		NotInsertModelFields().
		Set("tmux_session", strings.TrimSpace(p.TmuxSession)).
		Set("tmux_window_id", strings.TrimSpace(p.TmuxWindowId)).
		Set("tmux_window_name", strings.TrimSpace(p.TmuxWindowName)).
		UpdateAny(); err != nil {
		return errs.Wrapf(err, "failed to set tmux target for Agent Spawn rows of session %s", id)
	}
	return nil
}

func UpdateAgentChatSkills(rail miso.Rail, db *gorm.DB, sessionId string, loadedSkills []string, watermark, revertBoundary string) error {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return nil
	}
	if loadedSkills == nil {
		loadedSkills = make([]string, 0)
	}
	encoded, err := json.Marshal(loadedSkills)
	if err != nil {
		return errs.Wrapf(err, "failed to encode loaded skills for Agent Chat %s", id)
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Eq("session_id", id).
		NotInsertModelFields().
		Set("loaded_skills", string(encoded)).
		Set("skills_watermark", strings.TrimSpace(watermark)).
		Set("skills_revert_boundary", strings.TrimSpace(revertBoundary)).
		UpdateAny(); err != nil {
		return errs.Wrapf(err, "failed to update loaded skills for Agent Chat %s", id)
	}
	return nil
}

func UpdateAgentChatSessionTitle(rail miso.Rail, db *gorm.DB, sessionId, title string) error {
	id := strings.TrimSpace(sessionId)
	title = strings.TrimSpace(title)
	if id == "" || title == "" {
		return nil
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Eq("session_id", id).
		NotInsertModelFields().
		Set("session_title", title).
		UpdateAny(); err != nil {
		return errs.Wrapf(err, "failed to update session title for Agent Chat %s", id)
	}
	return nil
}

func ClearHomeAgentChatTarget(rail miso.Rail, db *gorm.DB, sessionId string) error {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return nil
	}
	unlock := agentChatLocks.Lock(id)
	row, found, err := FindAgentChatRow(rail, db, id)
	if err != nil {
		unlock()
		return err
	}
	if !found || !AgentChatHomeAttached(row) {
		unlock()
		return nil
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Eq("session_id", id).
		Set("tmux_session", "").
		Set("tmux_window_id", "").
		Set("tmux_window_name", "").
		UpdateAny(); err != nil {
		unlock()
		return errs.Wrapf(err, "failed to clear tmux target for Agent Chat %s", id)
	}
	unlock()
	NotifyAgentChatsChanged([]string{id})
	return nil
}

func CreateHomeAgentChat(rail miso.Rail, db *gorm.DB, p CreateHomeAgentChatParam) error {
	if strings.TrimSpace(p.SessionId) == "" {
		return validationErr("Session id is required")
	}
	home := strings.TrimSpace(p.Home)
	if home == "" {
		return validationErr("Home is required")
	}
	p.Home = home
	return insertAgentChatRow(rail, db, p, false)
}

func CreateAttachedAgentChat(rail miso.Rail, db *gorm.DB, p CreateHomeAgentChatParam) error {
	return insertAgentChatRow(rail, db, p, true)
}

func insertAgentChatRow(rail miso.Rail, db *gorm.DB, p CreateHomeAgentChatParam, rejectExisting bool) error {
	sessionId := strings.TrimSpace(p.SessionId)
	if sessionId == "" {
		return validationErr("Session id is required")
	}
	agent := strings.TrimSpace(p.Agent)
	if agent == "" {
		agent = defaultAgentChatAgent
	}
	unlock := agentChatLocks.Lock(sessionId)
	if rejectExisting {
		exists, err := agentChatRowExists(rail, db, sessionId)
		if err != nil {
			unlock()
			return err
		}
		if exists {
			unlock()
			return errs.NewErrfCode(ErrCodeAgentChatExists, "Agent Chat %s already exists", sessionId)
		}
	}
	row := AgentChat{
		RecordId:       idutil.New(),
		SessionId:      sessionId,
		Agent:          agent,
		Home:           strings.TrimSpace(p.Home),
		TmuxSession:    strings.TrimSpace(p.TmuxSession),
		TmuxWindowId:   strings.TrimSpace(p.TmuxWindowId),
		TmuxWindowName: strings.TrimSpace(p.TmuxWindowName),
		CreatedAt:      atom.Now(),
	}
	if _, err := dbquery.NewQuery(rail, db).Table(TableAgentChat).Create(&row); err != nil {
		unlock()
		if isAgentChatUniqueViolation(err) {
			return errs.NewErrfCode(ErrCodeAgentChatExists, "Agent Chat %s already exists", sessionId)
		}
		return errs.Wrapf(err, "failed to create Agent Chat %s", sessionId)
	}
	unlock()
	NotifyAgentChatsChanged([]string{sessionId})
	return nil
}

func isAgentChatUniqueViolation(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "unique constraint")
}
func createAgentChatRow(rail miso.Rail, db *gorm.DB, sessionId, agent string, unread bool) error {
	if agent == "" {
		agent = defaultAgentChatAgent
	}
	row := AgentChat{
		RecordId:  idutil.New(),
		SessionId: sessionId,
		Agent:     agent,
		Unread:    unread,
		CreatedAt: atom.Now(),
	}
	if _, err := dbquery.NewQuery(rail, db).Table(TableAgentChat).Create(&row); err != nil {
		return errs.Wrapf(err, "failed to create Agent Chat %s", sessionId)
	}
	return nil
}

func observeAgentChats(rail miso.Rail, db *gorm.DB, attachments map[string]*agentChatAttachment, notify bool) ([]string, error) {
	sessionIds := make([]string, 0, len(attachments))
	for sessionId := range attachments {
		sessionIds = append(sessionIds, sessionId)
	}
	sort.Strings(sessionIds)
	created := make([]string, 0)
	for _, sessionId := range sessionIds {
		unlock := agentChatLocks.Lock(sessionId)
		exists, err := agentChatRowExists(rail, db, sessionId)
		if err != nil {
			unlock()
			return nil, err
		}
		if exists {
			unlock()
			continue
		}
		if err := createAgentChatRow(rail, db, sessionId, attachments[sessionId].agent, false); err != nil {
			unlock()
			return nil, err
		}
		unlock()
		created = append(created, sessionId)
	}
	if notify && len(created) > 0 {
		NotifyAgentChatsChanged(created)
	}
	return created, nil
}

func ObserveAgentChatSession(rail miso.Rail, db *gorm.DB, sessionId string) (bool, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return false, nil
	}
	unlock := agentChatLocks.Lock(id)
	exists, err := agentChatRowExists(rail, db, id)
	if err != nil {
		unlock()
		return false, err
	}
	if exists {
		unlock()
		return true, nil
	}
	attachment, err := currentAgentChatAttachment(rail, db, id)
	if err != nil {
		unlock()
		return false, err
	}
	if attachment == nil {
		unlock()
		return false, nil
	}
	if err := createAgentChatRow(rail, db, id, attachment.agent, false); err != nil {
		unlock()
		return false, err
	}
	unlock()
	NotifyAgentChatsChanged([]string{id})
	return true, nil
}

func AgentChatSessionPresent(rail miso.Rail, db *gorm.DB, sessionId string) (bool, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return false, nil
	}
	exists, err := agentChatRowExists(rail, db, id)
	if err != nil {
		return false, err
	}
	if exists {
		return true, nil
	}
	attachment, err := currentAgentChatAttachment(rail, db, id)
	if err != nil {
		return false, err
	}
	return attachment != nil, nil
}

func AgentSpawnSessionId(rail miso.Rail, db *gorm.DB, spawnId string) (string, error) {
	id := strings.TrimSpace(spawnId)
	if id == "" {
		return "", nil
	}
	var row struct {
		SessionId string `gorm:"column:session_id"`
	}
	n, err := dbquery.NewQuery(rail, db).
		Table(TableAgentSpawn).
		Select("session_id").
		Eq("record_id", id).
		Scan(&row)
	if err != nil {
		return "", errs.Wrapf(err, "failed to load Agent Spawn %s", id)
	}
	if n < 1 {
		return "", nil
	}
	return row.SessionId, nil
}

func storedAgentSessionId(rail miso.Rail, db *gorm.DB, spawnId *string) (string, error) {
	if spawnId == nil {
		return "", nil
	}
	return AgentSpawnSessionId(rail, db, *spawnId)
}

func AgentChatUnreadBySessionIds(rail miso.Rail, db *gorm.DB, sessionIds []string) (map[string]bool, error) {
	result := make(map[string]bool, len(sessionIds))
	ids := make([]string, 0, len(sessionIds))
	for _, raw := range sessionIds {
		id := strings.TrimSpace(raw)
		if id == "" || containsString(ids, id) {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return result, nil
	}
	rows := make([]AgentChat, 0, len(ids))
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Select("session_id, unread").
		In("session_id", ids).
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load Agent Chat unread flags")
	}
	for _, row := range rows {
		result[row.SessionId] = row.Unread
	}
	return result, nil
}

func ListAgentChats(rail miso.Rail, db *gorm.DB) ([]AgentChatEntry, error) {
	attachments, err := currentAgentChatAttachments(rail, db)
	if err != nil {
		return nil, err
	}
	if _, err := observeAgentChats(rail, db, attachments, true); err != nil {
		return nil, err
	}
	rows := make([]AgentChat, 0)
	if _, err := dbquery.NewQuery(rail, db).Table(TableAgentChat).Order("created_at").Order("record_id").Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Agent Chats")
	}
	entries := make([]AgentChatEntry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, buildAgentChatEntry(row, attachments[row.SessionId]))
	}
	if err := applyAgentChatAttachedTicketDetails(rail, db, entries); err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool {
		return AgentChatNewerFirst(entries[i], entries[j])
	})
	return entries, nil
}

// AgentChatNewerFirst orders Agent Chats by created time descending, then session id ascending.
func AgentChatNewerFirst(a, b AgentChatEntry) bool {
	if !a.CreatedAt.Equal(b.CreatedAt.Time) {
		return a.CreatedAt.After(b.CreatedAt)
	}
	return a.SessionId < b.SessionId
}

func ParseAgentChatLoadedSkills(raw string) []string {
	skills := make([]string, 0)
	if strings.TrimSpace(raw) == "" {
		return skills
	}
	if err := json.Unmarshal([]byte(raw), &skills); err != nil || skills == nil {
		return make([]string, 0)
	}
	return skills
}

func buildAgentChatEntry(row AgentChat, attachment *agentChatAttachment) AgentChatEntry {
	ticketIds := make([]string, 0)
	if attachment != nil {
		ticketIds = append(ticketIds, attachment.ticketIds...)
	}
	sessionName := row.SessionId
	if name := strings.TrimSpace(row.TmuxWindowName); name != "" {
		sessionName = name
	}
	home := strings.TrimSpace(row.Home)
	return AgentChatEntry{
		SessionId:          row.SessionId,
		SessionName:        sessionName,
		StoredSessionTitle: strings.TrimSpace(row.SessionTitle),
		Agent:              row.Agent,
		Home:               home,
		HomeAttached:       AgentChatHomeAttached(row),
		Unread:             row.Unread,
		AttachedTicketIds:  ticketIds,
		AttachedTickets:    make([]AgentChatAttachedTicket, 0),
		LoadedSkills:       ParseAgentChatLoadedSkills(row.LoadedSkills),
		CreatedAt:          row.CreatedAt,
	}
}

func GetAgentChat(rail miso.Rail, db *gorm.DB, sessionId string) (AgentChatEntry, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatEntry{}, validationErr("Session id is required")
	}
	exists, err := ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return AgentChatEntry{}, err
	}
	if !exists {
		return AgentChatEntry{}, errs.NewErrfCode(ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	return LoadAgentChatEntry(rail, db, id)
}

func LoadAgentChatEntry(rail miso.Rail, db *gorm.DB, sessionId string) (AgentChatEntry, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatEntry{}, validationErr("Session id is required")
	}
	var row AgentChat
	n, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Eq("session_id", id).
		Limit(1).
		Scan(&row)
	if err != nil {
		return AgentChatEntry{}, errs.Wrapf(err, "failed to load Agent Chat %s", id)
	}
	if n < 1 {
		return AgentChatEntry{}, errs.NewErrfCode(ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	attachments, err := currentAgentChatAttachments(rail, db)
	if err != nil {
		return AgentChatEntry{}, err
	}
	entries := []AgentChatEntry{buildAgentChatEntry(row, attachments[row.SessionId])}
	if err := applyAgentChatAttachedTicketDetails(rail, db, entries); err != nil {
		return AgentChatEntry{}, err
	}
	return entries[0], nil
}

func applyAgentChatAttachedTicketDetails(rail miso.Rail, db *gorm.DB, entries []AgentChatEntry) error {
	ids := make([]string, 0)
	seen := make(map[string]bool)
	for _, entry := range entries {
		for _, id := range entry.AttachedTicketIds {
			if id != "" && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	details := make(map[string]AgentChatAttachedTicket, len(ids))
	if len(ids) > 0 {
		var rows []struct {
			RecordId string `gorm:"column:record_id"`
			Title    string `gorm:"column:title"`
			Home     string `gorm:"column:home"`
			Status   string `gorm:"column:status"`
		}
		if _, err := dbquery.NewQuery(rail, db).
			Table(TableTicket).
			Select("record_id, title, home, status").
			In("record_id", ids).
			Scan(&rows); err != nil {
			return errs.Wrapf(err, "failed to list attached tickets for Agent Chats")
		}
		for _, row := range rows {
			details[row.RecordId] = AgentChatAttachedTicket{Id: row.RecordId, Title: row.Title, Home: row.Home, Status: row.Status}
		}
	}
	for i := range entries {
		entry := &entries[i]
		attached := make([]AgentChatAttachedTicket, 0, len(entry.AttachedTicketIds))
		for _, id := range entry.AttachedTicketIds {
			if detail, ok := details[id]; ok {
				attached = append(attached, detail)
			}
		}
		entry.AttachedTickets = attached
	}
	return nil
}

type AgentChatReadResult struct {
	SessionId string
	Unread    bool
}

func agentChatAttachedTicketIds(rail miso.Rail, db *gorm.DB, sessionId string) ([]string, error) {
	attachment, err := currentAgentChatAttachment(rail, db, sessionId)
	if err != nil || attachment == nil {
		return nil, err
	}
	return append([]string(nil), attachment.ticketIds...), nil
}

func MarkAgentChatUnread(rail miso.Rail, db *gorm.DB, sessionId string) error {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return nil
	}
	unlock := agentChatLocks.Lock(id)
	unread, exists, err := loadAgentChatUnread(rail, db, id)
	if err != nil {
		unlock()
		return err
	}
	if !exists {
		attachment, err := currentAgentChatAttachment(rail, db, id)
		if err != nil {
			unlock()
			return err
		}
		if attachment == nil {
			unlock()
			return nil
		}
		if err := createAgentChatRow(rail, db, id, attachment.agent, true); err != nil {
			unlock()
			return err
		}
		unlock()
		NotifyAgentChatsChanged([]string{id})
		NotifyAgentAttachmentsChanged(attachment.ticketIds)
		return nil
	}
	if unread {
		unlock()
		return nil
	}
	ticketIds, err := agentChatAttachedTicketIds(rail, db, id)
	if err != nil {
		unlock()
		return err
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Eq("session_id", id).
		NotInsertModelFields().
		Set("unread", true).
		UpdateAny(); err != nil {
		unlock()
		return errs.Wrapf(err, "failed to mark Agent Chat %s unread", id)
	}
	unlock()
	NotifyAgentChatsChanged([]string{id})
	if len(ticketIds) > 0 {
		NotifyAgentAttachmentsChanged(ticketIds)
	}
	return nil
}

func MarkAgentChatRead(rail miso.Rail, db *gorm.DB, sessionId string) (AgentChatReadResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatReadResult{}, validationErr("Session id is required")
	}
	if _, err := ObserveAgentChatSession(rail, db, id); err != nil {
		return AgentChatReadResult{}, err
	}
	unlock := agentChatLocks.Lock(id)
	unread, exists, err := loadAgentChatUnread(rail, db, id)
	if err != nil {
		unlock()
		return AgentChatReadResult{}, err
	}
	if !exists {
		unlock()
		return AgentChatReadResult{}, errs.NewErrfCode(ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	if !unread {
		unlock()
		return AgentChatReadResult{SessionId: id, Unread: false}, nil
	}
	ticketIds, err := agentChatAttachedTicketIds(rail, db, id)
	if err != nil {
		unlock()
		return AgentChatReadResult{}, err
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableAgentChat).
		Eq("session_id", id).
		NotInsertModelFields().
		Set("unread", false).
		UpdateAny(); err != nil {
		unlock()
		return AgentChatReadResult{}, errs.Wrapf(err, "failed to mark Agent Chat %s read", id)
	}
	unlock()
	NotifyAgentChatsChanged([]string{id})
	if len(ticketIds) > 0 {
		NotifyAgentAttachmentsChanged(ticketIds)
	}
	return AgentChatReadResult{SessionId: id, Unread: false}, nil
}

type RemoveAgentChatResult struct {
	SessionId string
}

func RemoveAgentChat(rail miso.Rail, db *gorm.DB, sessionId string) (RemoveAgentChatResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return RemoveAgentChatResult{}, validationErr("Session id is required")
	}
	unlock := agentChatLocks.Lock(id)
	row, exists, err := FindAgentChatRow(rail, db, id)
	if err != nil {
		unlock()
		return RemoveAgentChatResult{}, err
	}
	if !exists {
		unlock()
		return RemoveAgentChatResult{}, errs.NewErrfCode(ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	if AgentChatHomeAttached(row) {
		unlock()
		return RemoveAgentChatResult{}, errs.NewErrfCode(ErrCodeAgentChatAttached, "Agent Chat %s is still attached to Home %q", id, strings.TrimSpace(row.Home))
	}
	attachment, err := currentAgentChatAttachment(rail, db, id)
	if err != nil {
		unlock()
		return RemoveAgentChatResult{}, err
	}
	if attachment != nil {
		unlock()
		return RemoveAgentChatResult{}, errs.NewErrfCode(ErrCodeAgentChatAttached, "Agent Chat %s is still attached to tickets", id)
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := dbquery.NewQuery(rail, tx).Table(TableAgentChat).Eq("session_id", id).DeleteAny(); err != nil {
			return errs.Wrapf(err, "failed to remove Agent Chat %s", id)
		}
		if err := deleteAgentChatCommandMessages(rail, tx, id); err != nil {
			return err
		}
		return deleteAgentChatRepositories(rail, tx, id)
	})
	if err != nil {
		unlock()
		return RemoveAgentChatResult{}, err
	}
	unlock()
	NotifyAgentChatsChanged([]string{id})
	return RemoveAgentChatResult{SessionId: id}, nil
}
