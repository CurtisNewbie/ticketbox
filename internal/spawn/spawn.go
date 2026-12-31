package spawn

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	AgentOpencode = "opencode"

	SessionIdPrefix = "ses_"

	EnvOpencode  = "TICKETBOX_OPENCODE"
	EnvSessionId = "TICKETBOX_SESSION_ID"
	EnvPrompt    = "TICKETBOX_PROMPT"
)

const WorkerTmuxSessionPrefix = "ticketbox-worker-"

const (
	WindowCommand = `exec "$TICKETBOX_OPENCODE" --session "$TICKETBOX_SESSION_ID" --prompt "$TICKETBOX_PROMPT"`

	NewChatWindowCommand = `exec "$TICKETBOX_OPENCODE" --session "$TICKETBOX_SESSION_ID"`

	windowTitleMaxRunes        = 30
	windowTitleTruncatedSuffix = " ..."

	builtinTicketboxPrompt = "This session is initiated by Ticketbox. Follow the ticketbox skill to manage the session conversation. When you create or use a worktree, or modify another repository, report its directory to Ticketbox with the ticketbox skill so Branch diff can include it."
	BuiltinTicketboxPrompt = builtinTicketboxPrompt
)

const (
	ErrCodeValidationFailed    = "VALIDATION_FAILED"
	ErrCodeAgentUnsupported    = "SPAWN_AGENT_UNSUPPORTED"
	ErrCodeAgentAttached       = "SPAWN_AGENT_ATTACHED"
	ErrCodeTicketNotFound      = "TICKET_NOT_FOUND"
	ErrCodeTicketNotReady      = "TICKET_NOT_READY"
	ErrCodeMixedHomes          = "SPAWN_MIXED_HOMES"
	ErrCodeHomeNotFound        = "SPAWN_HOME_NOT_FOUND"
	ErrCodePathMissing         = "SPAWN_PATH_MISSING"
	ErrCodePathInvalid         = "SPAWN_PATH_INVALID"
	ErrCodeTmuxUnavailable     = "SPAWN_TMUX_UNAVAILABLE"
	ErrCodeOpencodeUnavailable = "SPAWN_OPENCODE_UNAVAILABLE"
	ErrCodeNoTmuxSession       = "SPAWN_NO_TMUX_SESSION"
	ErrCodeFailed              = "SPAWN_FAILED"
)

type Param struct {
	TicketId  string
	TicketIds []string
	Agent     string
}

type Result struct {
	TicketIds   []string `json:"ticketIds"`
	Agent       string   `json:"agent"`
	SessionId   string   `json:"sessionId"`
	TmuxSession string   `json:"tmuxSession"`
	WindowName  string   `json:"windowName"`
}

type NewChatParam struct {
	Home      string
	Text      string
	ImageIds  []string
	MessageId string
}

type NewChatResult struct {
	SessionId        string `json:"sessionId"`
	Agent            string `json:"agent"`
	Home             string `json:"home"`
	TmuxSession      string `json:"tmuxSession"`
	WindowName       string `json:"windowName"`
	MessageId        string `json:"messageId"`
	MessageText      string `json:"messageText"`
	MessageErrorCode string `json:"messageErrorCode"`
	MessageError     string `json:"messageError"`
}

type Session struct {
	Name         string
	Activity     int64
	LastAttached int64
	Created      int64
}

type WindowRequest struct {
	TmuxBinary string
	Session    string
	WindowName string
	WorkDir    string
	Env        []string
	Command    string
}

type AgentPane struct {
	Pid int
	Tty string
}

type AgentWindow struct {
	Session    string
	WindowId   string
	WindowName string
	Dead       bool
	Panes      []AgentPane
}

type AgentProcess struct {
	Pid  int
	Ppid int
	Tty  string
	Args string
}

type Launcher interface {
	ResolveBinary(tool string) (string, error)
	ListSessions(tmuxPath string) ([]Session, error)
	NewWindow(req WindowRequest) (string, error)
	NewSessionWindow(req WindowRequest) (string, error)
	KillSession(tmuxPath, session string) error
	ListWindows(tmuxPath string) ([]AgentWindow, error)
	ListProcesses() ([]AgentProcess, error)
	ListClients(tmuxPath string) ([]string, error)
	SelectWindow(tmuxPath, session, windowId string) error
	SwitchClient(tmuxPath, client, session string) error
	KillWindow(tmuxPath, windowId string) error
}

type TerminalLauncher interface {
	OpenTerminal(tmuxPath, session, windowId string) error
	ActivateClient(clientTty string) error
}

var ErrToolUnavailable = errs.NewErrfCode("SPAWN_TOOL_UNAVAILABLE", "tool unavailable")

func Spawn(rail miso.Rail, db *gorm.DB, p Param, launcher Launcher) (Result, error) {
	agent := strings.TrimSpace(p.Agent)
	if agent == "" {
		return Result{}, codedErr(ErrCodeValidationFailed, "Agent is required")
	}
	if agent != AgentOpencode {
		return Result{}, codedErr(ErrCodeAgentUnsupported, "Unsupported agent %q", agent)
	}
	ticketIds, err := normalizeTicketIds(p)
	if err != nil {
		return Result{}, err
	}

	tickets := make([]ticket.Ticket, 0, len(ticketIds))
	for _, ticketId := range ticketIds {
		var t ticket.Ticket
		n, err := dbquery.NewQuery(rail, db).Table(ticket.TableTicket).Eq("record_id", ticketId).Scan(&t)
		if err != nil {
			return Result{}, codedWrapErr(ErrCodeFailed, err, "Failed to load ticket %s", ticketId)
		}
		if n < 1 {
			return Result{}, codedErr(ErrCodeTicketNotFound, "Ticket %s not found", ticketId)
		}
		if t.Deleted {
			return Result{}, codedErr(ErrCodeTicketNotReady, "Ticket %s is deleted", ticketId)
		}
		if t.AgentSpawnId != nil && strings.TrimSpace(*t.AgentSpawnId) != "" {
			return Result{}, codedErr(ErrCodeAgentAttached, "Ticket %s already has an Agent Attachment", ticketId)
		}
		if t.Status != ticket.StatusReady {
			return Result{}, codedErr(ErrCodeTicketNotReady, "Ticket %s is not ready", ticketId)
		}
		tickets = append(tickets, t)
	}

	first := tickets[0]
	for _, t := range tickets[1:] {
		if !sameHome(first.Home, t.Home) {
			return Result{}, codedErr(ErrCodeMixedHomes,
				"Tickets must share one Home; got %q and %q", strings.TrimSpace(first.Home), strings.TrimSpace(t.Home))
		}
	}

	launch, err := prepareHomeLaunch(rail, db, launcher, first.Home)
	if err != nil {
		return Result{}, err
	}
	prompt := buildPrompt(tickets, launch.option.ExtraPrompt)
	windowName := windowNameFor(launch.option.Name, tickets)
	windowId, err := launch.createWindow(launcher, windowName, &prompt, WindowCommand)
	if err != nil {
		return Result{}, err
	}
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds:      ticketIds,
		Agent:          AgentOpencode,
		SessionId:      launch.sessionId,
		TmuxSession:    launch.sessionName,
		TmuxWindowId:   windowId,
		TmuxWindowName: windowName,
	}); err != nil {
		rollbackAgentWindow(rail, launcher, launch.tmuxPath, windowId, "Agent Attachment")
		return Result{}, codedWrapErr(ErrCodeFailed, err, "Failed to record Agent Attachment: %v", err)
	}
	return Result{
		TicketIds:   ticketIds,
		Agent:       AgentOpencode,
		SessionId:   launch.sessionId,
		TmuxSession: launch.sessionName,
		WindowName:  windowName,
	}, nil
}

func NewChat(rail miso.Rail, db *gorm.DB, p NewChatParam, launcher Launcher) (NewChatResult, error) {
	home := strings.TrimSpace(p.Home)
	if home == "" {
		return NewChatResult{}, codedErr(ErrCodeValidationFailed, "Home is required")
	}
	userContent, clientMessageId, err := validateAgentChatMessage(p.Text, p.MessageId, p.ImageIds)
	if err != nil {
		return NewChatResult{}, err
	}
	images, err := loadAgentChatImagesForSend(rail, db, p.ImageIds)
	if err != nil {
		return NewChatResult{}, err
	}
	launch, err := prepareHomeLaunch(rail, db, launcher, home)
	if err != nil {
		return NewChatResult{}, err
	}
	content := agentChatFirstMessage(launch.option.ExtraPrompt, userContent)
	homeSnapshot := strings.TrimSpace(launch.option.Name)
	windowName := fmt.Sprintf("%s-%s", homeSnapshot, shortId(launch.sessionId))
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return NewChatResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	if err := postOpenCodeSession(endpoint, launch.sessionId, launch.workDir); err != nil {
		return NewChatResult{}, err
	}
	cleanupSession := func() {
		deleteOpenCodeSession(rail, endpoint, launch.sessionId)
	}
	windowId, err := launch.createWindow(launcher, windowName, nil, NewChatWindowCommand)
	if err != nil {
		cleanupSession()
		return NewChatResult{}, err
	}
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
		SessionId:      launch.sessionId,
		Agent:          AgentOpencode,
		Home:           homeSnapshot,
		TmuxSession:    launch.sessionName,
		TmuxWindowId:   windowId,
		TmuxWindowName: windowName,
	}); err != nil {
		rollbackAgentWindow(rail, launcher, launch.tmuxPath, windowId, "Agent Chat")
		cleanupSession()
		return NewChatResult{}, codedWrapErr(ErrCodeFailed, err, "Failed to record Agent Chat: %v", err)
	}
	result := NewChatResult{
		SessionId:   launch.sessionId,
		Agent:       AgentOpencode,
		Home:        homeSnapshot,
		TmuxSession: launch.sessionName,
		WindowName:  windowName,
	}
	unlock := ticket.LockAgentChat(launch.sessionId)
	defer unlock()
	line := ""
	if isPrototypeHintEligiblePrompt(userContent, len(images) > 0) && prototypeKeywordMatched(userContent) {
		line = prototypeHintLine
	}
	message := agentChatMessage{
		content:   content + line,
		messageId: clientMessageId,
		imageIds:  p.ImageIds,
		images:    images,
	}
	result.MessageText = message.content
	delivered, err := deliverAgentChatMessage(rail, db, endpoint, launch.sessionId, message)
	if err != nil {
		result.MessageErrorCode, result.MessageError = agentChatDeliveryError(err)
		return result, nil
	}
	if line != "" {
		markPrototypeHintSent(rail, db, launch.sessionId)
	}
	result.MessageId = delivered.MessageId
	return result, nil
}

func agentChatFirstMessage(extraPrompt, content string) string {
	if extra := strings.TrimSpace(extraPrompt); extra != "" {
		return builtinTicketboxPrompt + "\n\n" + extra + "\n\n" + content
	}
	return builtinTicketboxPrompt + "\n\n" + content
}

func agentChatDeliveryError(err error) (string, string) {
	var me *errs.MisoErr
	if errors.As(err, &me) {
		code := me.Code()
		if code == "" {
			code = ErrCodeAgentSendFailed
		}
		msg := me.Msg()
		if msg == "" {
			msg = err.Error()
		}
		return code, msg
	}
	return ErrCodeAgentSendFailed, err.Error()
}

type homeLaunchPlan struct {
	option       homeoption.HomeOption
	workDir      string
	tmuxPath     string
	opencodePath string
	sessionName  string
	sessionId    string
}

func prepareHomeLaunch(rail miso.Rail, db *gorm.DB, launcher Launcher, home string) (homeLaunchPlan, error) {
	plan, err := prepareHomeTarget(rail, db, launcher, home)
	if err != nil {
		return homeLaunchPlan{}, err
	}
	sessionId, err := newSessionId()
	if err != nil {
		return homeLaunchPlan{}, err
	}
	plan.sessionId = sessionId
	return plan, nil
}

func prepareHomeTarget(rail miso.Rail, db *gorm.DB, launcher Launcher, home string) (homeLaunchPlan, error) {
	opt, found, err := homeoption.FindActiveByName(rail, db, home)
	if err != nil {
		return homeLaunchPlan{}, codedWrapErr(ErrCodeFailed, err, "Failed to load Home Option for %q", home)
	}
	if !found {
		return homeLaunchPlan{}, codedErr(ErrCodeHomeNotFound, "No active Home Option matches Home %q", home)
	}
	workDir, err := validateHomeOptionPath(opt)
	if err != nil {
		return homeLaunchPlan{}, err
	}
	tmuxPath, opencodePath, sessionName, err := resolveLaunchTools(launcher)
	if err != nil {
		return homeLaunchPlan{}, err
	}
	return homeLaunchPlan{
		option:       opt,
		workDir:      workDir,
		tmuxPath:     tmuxPath,
		opencodePath: opencodePath,
		sessionName:  sessionName,
	}, nil
}

func (p homeLaunchPlan) createWindow(launcher Launcher, windowName string, prompt *string, command string) (string, error) {
	env := []string{
		EnvOpencode + "=" + p.opencodePath,
		EnvSessionId + "=" + p.sessionId,
	}
	if prompt != nil {
		env = append(env, EnvPrompt+"="+*prompt)
	}
	windowId, err := launcher.NewWindow(WindowRequest{
		TmuxBinary: p.tmuxPath,
		Session:    p.sessionName,
		WindowName: windowName,
		WorkDir:    p.workDir,
		Env:        env,
		Command:    command,
	})
	if err != nil {
		return "", codedWrapErr(ErrCodeFailed, err, "Failed to create tmux window: %v", err)
	}
	return windowId, nil
}

func rollbackAgentWindow(rail miso.Rail, launcher Launcher, tmuxPath, windowId, label string) {
	if killErr := launcher.KillWindow(tmuxPath, windowId); killErr != nil {
		rail.Warnf("Failed to kill tmux window %s after %s persistence failure: %v", windowId, label, killErr)
	}
}

func validateHomeOptionPath(opt homeoption.HomeOption) (string, error) {
	workDir := strings.TrimSpace(opt.AbsolutePath)
	if workDir == "" {
		return "", codedErr(ErrCodePathMissing, "Home Option %q has no absolute path", opt.Name)
	}
	if !filepath.IsAbs(workDir) {
		return "", codedErr(ErrCodePathInvalid, "Home Option path %q is not absolute", workDir)
	}
	info, err := os.Stat(workDir)
	if err != nil {
		return "", codedWrapErr(ErrCodePathInvalid, err, "Home Option path %q is invalid: %v", workDir, err)
	}
	if !info.IsDir() {
		return "", codedErr(ErrCodePathInvalid, "Home Option path %q is not a directory", workDir)
	}
	return workDir, nil
}

func resolveLaunchTools(launcher Launcher) (string, string, string, error) {
	tmuxPath, err := launcher.ResolveBinary("tmux")
	if err != nil {
		return "", "", "", codedWrapErr(ErrCodeTmuxUnavailable, err, "tmux is unavailable: %v", err)
	}
	opencodePath, err := launcher.ResolveBinary(AgentOpencode)
	if err != nil {
		return "", "", "", codedWrapErr(ErrCodeOpencodeUnavailable, err, "opencode is unavailable: %v", err)
	}
	allSessions, err := launcher.ListSessions(tmuxPath)
	if err != nil {
		if errors.Is(err, ErrToolUnavailable) {
			return "", "", "", codedWrapErr(ErrCodeTmuxUnavailable, err, "tmux could not be executed: %v", err)
		}
		return "", "", "", codedWrapErr(ErrCodeNoTmuxSession, err, "No tmux session is available: %v", err)
	}
	sessions := make([]Session, 0, len(allSessions))
	for _, s := range allSessions {
		if strings.HasPrefix(s.Name, WorkerTmuxSessionPrefix) {
			continue
		}
		sessions = append(sessions, s)
	}
	if len(sessions) == 0 {
		return "", "", "", codedErr(ErrCodeNoTmuxSession, "No tmux session is available")
	}
	session := sessions[0]
	for _, s := range sessions[1:] {
		if newerSession(s, session) {
			session = s
		}
	}
	return tmuxPath, opencodePath, session.Name, nil
}

func normalizeTicketIds(p Param) ([]string, error) {
	legacy := strings.TrimSpace(p.TicketId)
	if legacy != "" && len(p.TicketIds) > 0 {
		return nil, codedErr(ErrCodeValidationFailed, "Provide either id or ticketIds, not both")
	}
	raw := p.TicketIds
	if len(raw) == 0 && legacy != "" {
		raw = []string{legacy}
	}
	if len(raw) == 0 {
		return nil, codedErr(ErrCodeValidationFailed, "Ticket id is required")
	}
	ids := make([]string, 0, len(raw))
	for i, item := range raw {
		id := strings.TrimSpace(item)
		if id == "" {
			return nil, codedErr(ErrCodeValidationFailed, "Ticket id at position %d is blank", i+1)
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func sameHome(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func windowNameFor(optName string, tickets []ticket.Ticket) string {
	if len(tickets) == 1 {
		title := []rune(tickets[0].Title)
		if len(title) > windowTitleMaxRunes {
			return fmt.Sprintf("%s-%s%s", optName, string(title[:windowTitleMaxRunes]), windowTitleTruncatedSuffix)
		}
		return fmt.Sprintf("%s-%s", optName, string(title))
	}
	shortIds := make([]string, len(tickets))
	for i, t := range tickets {
		shortIds[i] = shortId(t.RecordId)
	}
	return fmt.Sprintf("%s-%s", optName, strings.Join(shortIds, ", "))
}

func newSessionId() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", codedWrapErr(ErrCodeFailed, err, "Failed to generate session id: %v", err)
	}
	encoded := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	return SessionIdPrefix + strings.ToLower(encoded), nil
}

func NewSessionId() (string, error) {
	return newSessionId()
}

func buildPrompt(tickets []ticket.Ticket, extraPrompt string) string {
	single := len(tickets) == 1
	entries := make([]string, len(tickets))
	for i, t := range tickets {
		entries[i] = fmt.Sprintf("%s (%s)", t.RecordId, t.Title)
	}
	var lines []string
	lines = append(lines, builtinTicketboxPrompt)
	if single {
		lines = append(lines,
			"Load ticketbox skill, work on ticket "+entries[0],
			"Once you have read the ticket content, rename this opencode session to a short meaningful title that you derive from the ticket (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode).",
			`Update the ticket as "followed" with remark.`,
		)
	} else {
		lines = append(lines,
			"Load ticketbox skill, work on tickets "+strings.Join(entries, ", "),
			"Once you have read the tickets' contents, rename this opencode session to a short meaningful title that you derive from the tickets (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode).",
			`Update all of the tickets as "followed" with remark before starting.`,
			`Work through the tickets one at a time in this order; if tickets belong together, you may merge them and work on them together in a single spec. As each ticket's work is verified, set it from ticketbox as done with remark.`,
		)
	}
	if extra := strings.TrimSpace(extraPrompt); extra != "" {
		lines = append(lines, extra)
	}
	if single {
		lines = append(lines, "Once you are done, set the ticket from ticketbox as done with remark.")
	}
	return strings.Join(lines, "\n")
}

func shortId(ticketId string) string {
	if len(ticketId) > 8 {
		return ticketId[len(ticketId)-8:]
	}
	return ticketId
}

func newerSession(a, b Session) bool {
	if a.Activity != b.Activity {
		return a.Activity > b.Activity
	}
	if a.LastAttached != b.LastAttached {
		return a.LastAttached > b.LastAttached
	}
	if a.Created != b.Created {
		return a.Created > b.Created
	}
	return a.Name > b.Name
}

func codedErr(code string, msg string, args ...any) error {
	return errs.NewErrfCode(code, msg, args...)
}

func codedWrapErr(code string, cause error, msg string, args ...any) error {
	return errs.WrapErrfCode(cause, code, msg, args...)
}
