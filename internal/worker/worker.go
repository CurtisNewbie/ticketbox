package worker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/paging"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"github.com/curtisnewbie/miso/util/syncx"
	"gorm.io/gorm"
)

var homeLocks = syncx.NewKeyedLock()

const (
	TableWorkerState   = "worker_state"
	TableWorkerSession = "worker_session"
)

const (
	SessionStateActive          = "active"
	SessionStateFinishRequested = "finish_requested"
	SessionStateFinished        = "finished"
)

const (
	StateRunning = "running"
	StateWaiting = "waiting"
	StateIdle    = "idle"
	StateStopped = "stopped"
)

const (
	ErrCodeValidationFailed       = ticket.ErrCodeValidationFailed
	ErrCodeTicketNotFound         = ticket.ErrCodeTicketNotFound
	ErrCodeAgentSessionNotWorker  = "AGENT_SESSION_NOT_WORKER"
	ErrCodeWorkerSessionMismatch  = "WORKER_SESSION_MISMATCH"
	ErrCodeWorkerTicketNotDone    = "WORKER_TICKET_NOT_DONE"
	ErrCodeHomeOptionNotFound     = "HOME_OPTION_NOT_FOUND"
	ErrCodeWorkerHomePathMissing  = "WORKER_HOME_PATH_MISSING"
	ErrCodeWorkerHomeNotGit       = "WORKER_HOME_NOT_GIT"
	ErrCodeWorkerDraining         = "WORKER_DRAINING"
	ErrCodeHomeOptionWorkerActive = "HOME_OPTION_WORKER_ACTIVE"
)

type WorkerState struct {
	HomeOptionId string    `json:"homeOptionId" gorm:"primaryKey;size:27"`
	Started      bool      `json:"started" gorm:"not null;default:false"`
	CreatedAt    atom.Time `json:"createdAt"`
	UpdatedAt    atom.Time `json:"updatedAt"`
}

func (WorkerState) TableName() string {
	return TableWorkerState
}

type WorkerSession struct {
	RecordId          string     `json:"recordId" gorm:"primaryKey;size:27"`
	SessionId         string     `json:"sessionId" gorm:"not null;uniqueIndex"`
	HomeOptionId      string     `json:"homeOptionId" gorm:"not null;index"`
	Home              string     `json:"home" gorm:"not null"`
	TicketId          string     `json:"ticketId" gorm:"not null;index"`
	State             string     `json:"state" gorm:"not null;default:'active'"`
	FinishReason      *string    `json:"finishReason"`
	StartedAt         atom.Time  `json:"startedAt" gorm:"not null"`
	FinishRequestedAt *atom.Time `json:"finishRequestedAt"`
	FinishedAt        *atom.Time `json:"finishedAt"`
}

func (WorkerSession) TableName() string {
	return TableWorkerSession
}

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&WorkerState{}); err != nil {
		return errs.Wrapf(err, "failed to migrate worker_state table")
	}
	if err := db.AutoMigrate(&WorkerSession{}); err != nil {
		return errs.Wrapf(err, "failed to migrate worker_session table")
	}
	return nil
}

type CurrentTicket struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type NextTicket struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Entry struct {
	HomeOptionId   string          `json:"homeOptionId"`
	Home           string          `json:"home"`
	State          string          `json:"state"`
	Started        bool            `json:"started"`
	Draining       bool            `json:"draining"`
	Blocked        bool            `json:"blocked"`
	BlockedReason  string          `json:"blockedReason"`
	MaxWorkers     int             `json:"maxWorkers"`
	ActiveCount    int             `json:"activeCount"`
	CurrentTickets []CurrentTicket `json:"currentTickets"`
	QueuedCount    int             `json:"queuedCount"`
	NextTicket     *NextTicket     `json:"nextTicket"`
}

type ListResult struct {
	Page    int
	Size    int
	Total   int64
	Workers []Entry
}

type FinishParam struct {
	TicketId  string
	SessionId string
	Reason    string
}

type FinishResult struct {
	TicketId  string `json:"id"`
	SessionId string `json:"sessionId"`
	State     string `json:"state"`
}

type ReleaseResult struct {
	SessionId string `json:"sessionId"`
	TicketId  string `json:"ticketId"`
}

type Service struct {
	launcher               func() spawn.Launcher
	sessionStatus          func(string) string
	sessionProbe           func(miso.Rail, string) spawn.OpenCodeSessionProbe
	openCodeLocationWarmup func(miso.Rail, string)
	openCodeSessionCreate  func(miso.Rail, string, string) error
	openCodeSessionPrompt  func(miso.Rail, string, string) error
	openCodeSessionDelete  func(miso.Rail, string)
	stateMu                sync.Mutex
	targets                map[string]tmuxTarget
	lastStates             map[string]string
	wake                   chan struct{}
}

type ServiceOption func(*Service)

func WithOpenCodeSessionProbe(probe func(miso.Rail, string) spawn.OpenCodeSessionProbe) ServiceOption {
	return func(s *Service) {
		s.sessionProbe = probe
	}
}

func WithOpenCodeLocationWarmup(warmup func(miso.Rail, string)) ServiceOption {
	return func(s *Service) {
		s.openCodeLocationWarmup = warmup
	}
}

func WithOpenCodeSessionCreate(create func(miso.Rail, string, string) error) ServiceOption {
	return func(s *Service) {
		s.openCodeSessionCreate = create
	}
}

func WithOpenCodeSessionPrompt(prompt func(miso.Rail, string, string) error) ServiceOption {
	return func(s *Service) {
		s.openCodeSessionPrompt = prompt
	}
}

func WithOpenCodeSessionDelete(delete func(miso.Rail, string)) ServiceOption {
	return func(s *Service) {
		s.openCodeSessionDelete = delete
	}
}

type tmuxTarget struct {
	tmuxPath   string
	session    string
	windowId   string
	windowName string
}

func NewService(launcher spawn.Launcher, sessionStatus func(string) string, opts ...ServiceOption) *Service {
	return NewDynamicService(func() spawn.Launcher { return launcher }, sessionStatus, opts...)
}

func NewDynamicService(launcher func() spawn.Launcher, sessionStatus func(string) string, opts ...ServiceOption) *Service {
	if sessionStatus == nil {
		sessionStatus = func(string) string { return "" }
	}
	s := &Service{
		launcher:               launcher,
		sessionStatus:          sessionStatus,
		openCodeLocationWarmup: spawn.WarmOpenCodeLocation,
		openCodeSessionCreate:  spawn.CreateAgentSession,
		openCodeSessionPrompt:  spawn.PromptAgentSession,
		openCodeSessionDelete:  spawn.DeleteAgentSession,
		targets:                make(map[string]tmuxTarget),
		lastStates:             make(map[string]string),
		wake:                   make(chan struct{}, 1),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Service) probeOpenCodeSession(rail miso.Rail, sessionId string) spawn.OpenCodeSessionProbe {
	if s == nil || s.sessionProbe == nil {
		return spawn.OpenCodeSessionProbe{}
	}
	return s.sessionProbe(rail, sessionId)
}

func (s *Service) warmOpenCodeLocation(rail miso.Rail, directory string) {
	if s == nil || s.openCodeLocationWarmup == nil {
		return
	}
	s.openCodeLocationWarmup(rail, directory)
}

func (s *Service) createOpenCodeSession(rail miso.Rail, sessionId, workDir string) error {
	if s == nil || s.openCodeSessionCreate == nil {
		return spawn.CreateAgentSession(rail, sessionId, workDir)
	}
	return s.openCodeSessionCreate(rail, sessionId, workDir)
}

func (s *Service) promptOpenCodeSession(rail miso.Rail, sessionId, text string) error {
	if s == nil || s.openCodeSessionPrompt == nil {
		return spawn.PromptAgentSession(rail, sessionId, text)
	}
	return s.openCodeSessionPrompt(rail, sessionId, text)
}

func (s *Service) deleteOpenCodeSession(rail miso.Rail, sessionId string) {
	if s == nil || s.openCodeSessionDelete == nil {
		spawn.DeleteAgentSession(rail, sessionId)
		return
	}
	s.openCodeSessionDelete(rail, sessionId)
}

func (s *Service) List(rail miso.Rail, db *gorm.DB, page, size int) (ListResult, error) {
	page, size, err := paging.Normalize(page, size)
	if err != nil {
		return ListResult{}, err
	}
	options, err := activeHomeOptions(rail, db)
	if err != nil {
		return ListResult{}, err
	}
	entries, err := s.buildEntries(rail, db, options)
	if err != nil {
		return ListResult{}, err
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].State != StateStopped && entries[j].State == StateStopped
	})
	total := int64(len(entries))
	start := (page - 1) * size
	if start > len(entries) {
		start = len(entries)
	}
	end := start + size
	if end > len(entries) {
		end = len(entries)
	}
	paged := make([]Entry, end-start)
	copy(paged, entries[start:end])
	return ListResult{Page: page, Size: size, Total: total, Workers: paged}, nil
}

func (s *Service) Start(rail miso.Rail, db *gorm.DB, homeOptionId string) (Entry, error) {
	id := strings.TrimSpace(homeOptionId)
	if id == "" {
		return Entry{}, codedErr(ErrCodeValidationFailed, "Home Option id is required")
	}
	unlock := homeLocks.Lock(id)
	defer unlock()
	opt, err := loadActiveHomeOption(rail, db, id)
	if err != nil {
		return Entry{}, err
	}
	state, found, err := loadWorkerState(rail, db, id)
	if err != nil {
		return Entry{}, err
	}
	if found && state.Started {
		if blocked, reason, code := homePathBlock(opt); blocked && code == ErrCodeWorkerHomeNotGit {
			return Entry{}, codedErr(code, "%s", reason)
		}
		if err := s.advanceHomeLocked(rail, db, opt); err != nil {
			return Entry{}, err
		}
		return s.entryForOption(rail, db, opt)
	}
	if blocked, reason, code := homePathBlock(opt); blocked {
		return Entry{}, codedErr(code, "%s", reason)
	}
	sessions, err := unfinishedSessionsForHome(rail, db, id)
	if err != nil {
		return Entry{}, err
	}
	if len(sessions) > 0 && !state.Started {
		return Entry{}, codedErr(ErrCodeWorkerDraining, "Worker for Home Option %s is still draining", id)
	}
	if err := setWorkerStarted(rail, db, id); err != nil {
		return Entry{}, err
	}
	ticket.NotifyWorkersChanged()
	s.notifyWake()
	if err := s.advanceHomeLocked(rail, db, opt); err != nil {
		return Entry{}, err
	}
	return s.entryForOption(rail, db, opt)
}

func (s *Service) Stop(rail miso.Rail, db *gorm.DB, homeOptionId string) (Entry, error) {
	id := strings.TrimSpace(homeOptionId)
	if id == "" {
		return Entry{}, codedErr(ErrCodeValidationFailed, "Home Option id is required")
	}
	unlock := homeLocks.Lock(id)
	defer unlock()
	opt, err := loadActiveHomeOption(rail, db, id)
	if err != nil {
		return Entry{}, err
	}
	state, found, err := loadWorkerState(rail, db, id)
	if err != nil {
		return Entry{}, err
	}
	if found && state.Started {
		now := atom.Now()
		if err := dbquery.NewQuery(rail, db).
			Table(TableWorkerState).
			Eq("home_option_id", id).
			NotInsertModelFields().
			Set("started", false).
			Set("updated_at", now).
			UpdateAny(); err != nil {
			return Entry{}, errs.Wrapf(err, "failed to stop Worker for Home Option %s", id)
		}
		ticket.NotifyWorkersChanged()
		s.notifyWake()
	}
	return s.entryForOption(rail, db, opt)
}

func (s *Service) Finish(rail miso.Rail, db *gorm.DB, p FinishParam) (FinishResult, error) {
	ticketId := strings.TrimSpace(p.TicketId)
	sessionId := strings.TrimSpace(p.SessionId)
	if ticketId == "" || sessionId == "" {
		return FinishResult{}, codedErr(ErrCodeValidationFailed, "Ticket id and session id are required")
	}
	if _, err := loadWorkerTicketRow(rail, db, ticketId); err != nil {
		return FinishResult{}, err
	}
	var session WorkerSession
	n, err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Eq("session_id", sessionId).
		Limit(1).
		Scan(&session)
	if err != nil {
		return FinishResult{}, errs.Wrapf(err, "failed to load Worker Session %s", sessionId)
	}
	if n < 1 {
		return FinishResult{}, codedErr(ErrCodeAgentSessionNotWorker, "Session %s is not a Worker Session", sessionId)
	}
	if session.TicketId != ticketId {
		return FinishResult{}, codedErr(ErrCodeWorkerSessionMismatch, "Worker Session %s belongs to another ticket", sessionId)
	}
	if session.State == SessionStateFinishRequested || session.State == SessionStateFinished {
		return FinishResult{TicketId: ticketId, SessionId: sessionId, State: session.State}, nil
	}
	unlock := homeLocks.Lock(session.HomeOptionId)
	defer unlock()
	n, err = dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Eq("session_id", sessionId).
		Limit(1).
		Scan(&session)
	if err != nil {
		return FinishResult{}, errs.Wrapf(err, "failed to reload Worker Session %s", sessionId)
	}
	if n < 1 {
		return FinishResult{}, codedErr(ErrCodeAgentSessionNotWorker, "Session %s is not a Worker Session", sessionId)
	}
	if session.State != SessionStateActive {
		return FinishResult{TicketId: ticketId, SessionId: sessionId, State: session.State}, nil
	}
	ticketRow, err := loadWorkerTicketRow(rail, db, ticketId)
	if err != nil {
		return FinishResult{}, err
	}
	if ticketRow.Status != ticket.StatusDone {
		return FinishResult{}, codedErr(ErrCodeWorkerTicketNotDone, "Ticket %s is not Done; merge the code and get the user's agreement that the task is done, then move the ticket to Done before calling finish.", ticketId)
	}
	now := atom.Now()
	reason := strings.TrimSpace(p.Reason)
	var reasonValue any
	if reason != "" {
		reasonValue = reason
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Eq("session_id", sessionId).
		NotInsertModelFields().
		Set("state", SessionStateFinishRequested).
		Set("finish_reason", reasonValue).
		Set("finish_requested_at", now).
		UpdateAny(); err != nil {
		return FinishResult{}, errs.Wrapf(err, "failed to request finish for Worker Session %s", sessionId)
	}
	ticket.NotifyWorkersChanged()
	s.notifyWake()
	return FinishResult{TicketId: ticketId, SessionId: sessionId, State: SessionStateFinishRequested}, nil
}

func (s *Service) Release(rail miso.Rail, db *gorm.DB, sessionId string) (ReleaseResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return ReleaseResult{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	session, found, err := loadWorkerSessionRow(rail, db, id)
	if err != nil {
		return ReleaseResult{}, err
	}
	if !found {
		return ReleaseResult{}, codedErr(ErrCodeAgentSessionNotWorker, "Session %s is not a Worker Session", id)
	}
	unlock := homeLocks.Lock(session.HomeOptionId)
	defer unlock()
	session, found, err = loadWorkerSessionRow(rail, db, id)
	if err != nil {
		return ReleaseResult{}, err
	}
	if !found {
		return ReleaseResult{}, codedErr(ErrCodeAgentSessionNotWorker, "Session %s is not a Worker Session", id)
	}
	ticketRow, err := loadReleaseTicket(rail, db, session.TicketId)
	if err != nil {
		return ReleaseResult{}, err
	}
	if session.State != SessionStateFinished {
		opt := homeoption.HomeOption{RecordId: session.HomeOptionId, Name: session.Home}
		if err := s.closeSessionTarget(rail, db, opt, &session); err != nil {
			return ReleaseResult{}, err
		}
		if err := finishReleasedSession(rail, db, session.SessionId); err != nil {
			return ReleaseResult{}, err
		}
	}
	if !ticketRow.Deleted && ticketRow.Status == ticket.StatusFollowed {
		if _, err := ticket.Transition(rail, db, session.TicketId, ticket.StatusReady, ""); err != nil {
			return ReleaseResult{}, err
		}
	}
	if err := ticket.ClearAgentChatLink(rail, db, session.TicketId); err != nil {
		return ReleaseResult{}, err
	}
	if err := setWorkerStarted(rail, db, session.HomeOptionId); err != nil {
		return ReleaseResult{}, err
	}
	ticket.NotifyWorkersChanged()
	s.notifyWake()
	return ReleaseResult{SessionId: session.SessionId, TicketId: session.TicketId}, nil
}

func loadWorkerSessionRow(rail miso.Rail, db *gorm.DB, sessionId string) (WorkerSession, bool, error) {
	var row WorkerSession
	n, err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Eq("session_id", sessionId).
		Limit(1).
		Scan(&row)
	if err != nil {
		return WorkerSession{}, false, errs.Wrapf(err, "failed to load Worker Session %s", sessionId)
	}
	return row, n > 0, nil
}

type releaseTicketRow struct {
	RecordId string `gorm:"column:record_id"`
	Status   string `gorm:"column:status"`
	Deleted  bool   `gorm:"column:deleted"`
}

func loadReleaseTicket(rail miso.Rail, db *gorm.DB, ticketId string) (releaseTicketRow, error) {
	var row releaseTicketRow
	n, err := dbquery.NewQuery(rail, db).
		Table(ticket.TableTicket).
		Select("record_id, status, deleted").
		Eq("record_id", ticketId).
		Scan(&row)
	if err != nil {
		return releaseTicketRow{}, errs.Wrapf(err, "failed to load ticket %s", ticketId)
	}
	if n < 1 || (row.Deleted && row.Status == ticket.StatusFollowed) {
		return releaseTicketRow{}, codedErr(ErrCodeTicketNotFound, "Ticket %s not found", ticketId)
	}
	return row, nil
}

func finishReleasedSession(rail miso.Rail, db *gorm.DB, sessionId string) error {
	now := atom.Now()
	if err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Eq("session_id", sessionId).
		NotInsertModelFields().
		Set("state", SessionStateFinished).
		Set("finish_reason", "Released by user").
		Set("finished_at", now).
		UpdateAny(); err != nil {
		return errs.Wrapf(err, "failed to release Worker Session %s", sessionId)
	}
	return nil
}

func setWorkerStarted(rail miso.Rail, db *gorm.DB, homeOptionId string) error {
	_, found, err := loadWorkerState(rail, db, homeOptionId)
	if err != nil {
		return err
	}
	now := atom.Now()
	if found {
		if err := dbquery.NewQuery(rail, db).
			Table(TableWorkerState).
			Eq("home_option_id", homeOptionId).
			NotInsertModelFields().
			Set("started", true).
			Set("updated_at", now).
			UpdateAny(); err != nil {
			return errs.Wrapf(err, "failed to start Worker for Home Option %s", homeOptionId)
		}
		return nil
	}
	row := WorkerState{HomeOptionId: homeOptionId, Started: true, CreatedAt: now, UpdatedAt: now}
	if _, err := dbquery.NewQuery(rail, db).Table(TableWorkerState).Create(&row); err != nil {
		return errs.Wrapf(err, "failed to start Worker for Home Option %s", homeOptionId)
	}
	return nil
}

func (s *Service) Reconcile(rail miso.Rail, db *gorm.DB) error {
	options, err := activeHomeOptions(rail, db)
	if err != nil {
		return err
	}
	for _, opt := range options {
		unlock := homeLocks.Lock(opt.RecordId)
		if err := s.advanceHomeLocked(rail, db, opt); err != nil {
			unlock()
			return err
		}
		unlock()
	}
	entries, err := s.buildEntries(rail, db, options)
	if err != nil {
		return err
	}
	changed := false
	current := make(map[string]struct{}, len(entries))
	s.stateMu.Lock()
	for _, entry := range entries {
		current[entry.HomeOptionId] = struct{}{}
		key := entryChangeKey(entry)
		if s.lastStates[entry.HomeOptionId] != key {
			s.lastStates[entry.HomeOptionId] = key
			changed = true
		}
	}
	for id := range s.lastStates {
		if _, ok := current[id]; !ok {
			delete(s.lastStates, id)
			changed = true
		}
	}
	s.stateMu.Unlock()
	if changed {
		ticket.NotifyWorkersChanged()
	}
	return nil
}

func entryChangeKey(entry Entry) string {
	nextId, nextTitle := "", ""
	if entry.NextTicket != nil {
		nextId, nextTitle = entry.NextTicket.ID, entry.NextTicket.Title
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%q|%t|%t|%t|%q|%q|%d|%d|%d|",
		entry.State, entry.Started, entry.Draining, entry.Blocked, entry.BlockedReason, entry.Home,
		entry.MaxWorkers, entry.ActiveCount, entry.QueuedCount)
	for _, t := range entry.CurrentTickets {
		fmt.Fprintf(&b, "%q|%q|%q|", t.ID, t.Title, t.Status)
	}
	fmt.Fprintf(&b, "|%q|%q", nextId, nextTitle)
	return b.String()
}

func (s *Service) Wake() {
	s.notifyWake()
}

func (s *Service) notifyWake() {
	if s == nil || s.wake == nil {
		return
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) Run(rail miso.Rail, db *gorm.DB) func() {
	ctx, cancel := context.WithCancel(context.Background())
	changes, unsubscribe := ticket.SubscribeTicketChanges()
	if err := s.Reconcile(rail, db); err != nil {
		rail.Warnf("Worker startup reconcile failed: %v", err)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer unsubscribe()
		ticker := time.NewTicker(spawn.SessionStatusCheckInterval)
		defer ticker.Stop()
		run := func() {
			if err := s.Reconcile(rail, db); err != nil {
				rail.Warnf("Worker reconcile failed: %v", err)
			}
		}
		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-changes:
				if !ok {
					return
				}
				run()
			case <-s.wake:
				run()
			case <-ticker.C:
				run()
			}
		}
	}()
	return func() {
		cancel()
		wg.Wait()
	}
}

func DeleteHomeOption(rail miso.Rail, db *gorm.DB, homeOptionId string) (homeoption.Entry, error) {
	id := strings.TrimSpace(homeOptionId)
	unlock := homeLocks.Lock(id)
	defer unlock()
	if err := ensureHomeOptionDeletableLocked(rail, db, id); err != nil {
		return homeoption.Entry{}, err
	}
	return homeoption.Delete(rail, db, id)
}

func ensureHomeOptionDeletableLocked(rail miso.Rail, db *gorm.DB, id string) error {
	if id == "" {
		return nil
	}
	state, found, err := loadWorkerState(rail, db, id)
	if err != nil {
		return err
	}
	if found && state.Started {
		return codedErr(ErrCodeHomeOptionWorkerActive, "Home Option %s has a started Worker", id)
	}
	sessions, err := unfinishedSessionsForHome(rail, db, id)
	if err != nil {
		return err
	}
	if len(sessions) > 0 {
		return codedErr(ErrCodeHomeOptionWorkerActive, "Home Option %s has an unfinished Worker Session", id)
	}
	return nil
}

func TmuxSessionName(opt homeoption.HomeOption) string {
	suffix := opt.RecordId
	if len(suffix) > 8 {
		suffix = suffix[len(suffix)-8:]
	}
	name := sanitizeTmuxName(strings.TrimSpace(opt.Name))
	if name == "" {
		name = "home"
	}
	return spawn.WorkerTmuxSessionPrefix + name + "-" + suffix
}

func sanitizeTmuxName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

func (s *Service) advanceHomeLocked(rail miso.Rail, db *gorm.DB, opt homeoption.HomeOption) error {
	fresh, err := loadActiveHomeOption(rail, db, opt.RecordId)
	if err != nil {
		if errorsAsMisoCode(err, ErrCodeHomeOptionNotFound) {
			return nil
		}
		return err
	}
	opt = fresh
	sessions, err := unfinishedSessionsForHome(rail, db, opt.RecordId)
	if err != nil {
		return err
	}
	for i := range sessions {
		session := sessions[i]
		if _, err := s.processSessionLocked(rail, db, opt, &session); err != nil {
			return err
		}
	}
	for {
		state, found, err := loadWorkerState(rail, db, opt.RecordId)
		if err != nil {
			return err
		}
		if !found || !state.Started {
			return nil
		}
		opt, err = loadActiveHomeOption(rail, db, opt.RecordId)
		if err != nil {
			if errorsAsMisoCode(err, ErrCodeHomeOptionNotFound) {
				return nil
			}
			return err
		}
		if blocked, _, _ := homePathBlock(opt); blocked {
			return nil
		}
		sessions, err := unfinishedSessionsForHome(rail, db, opt.RecordId)
		if err != nil {
			return err
		}
		if len(sessions) >= opt.MaxWorkers {
			return nil
		}
		ready, err := readyTickets(rail, db)
		if err != nil {
			return err
		}
		claimedAny := false
		for _, candidate := range claimableTicketsForHome(opt.Name, ready) {
			claimed, err := s.claimTicketLocked(rail, db, opt, candidate)
			if err != nil {
				return err
			}
			if claimed {
				claimedAny = true
				break
			}
		}
		if !claimedAny {
			return nil
		}
	}
}

func (s *Service) processSessionLocked(rail miso.Rail, db *gorm.DB, opt homeoption.HomeOption, session *WorkerSession) (bool, error) {
	ticketRow, err := loadWorkerTicketRow(rail, db, session.TicketId)
	if err != nil {
		if errorsAsMisoCode(err, ErrCodeTicketNotFound) {
			if err := s.closeSessionTarget(rail, db, opt, session); err != nil {
				return false, err
			}
			if err := s.finishSession(rail, db, session.SessionId); err != nil {
				return false, err
			}
			return true, nil
		}
		return false, err
	}
	if ticketRow.Deleted || (ticketRow.Status != ticket.StatusFollowed && ticketRow.Status != ticket.StatusDone) {
		if err := s.closeSessionTarget(rail, db, opt, session); err != nil {
			return false, err
		}
		if err := s.finishSession(rail, db, session.SessionId); err != nil {
			return false, err
		}
		return true, nil
	}
	if ticketRow.Status == ticket.StatusDone && session.State != SessionStateFinishRequested {
		if err := s.closeSessionTarget(rail, db, opt, session); err != nil {
			return false, err
		}
		if err := s.finishSession(rail, db, session.SessionId); err != nil {
			return false, err
		}
		return true, nil
	}
	live, _, err := s.sessionWindowLiveState(rail, db, session)
	if err != nil {
		return false, err
	}
	if session.State == SessionStateFinishRequested {
		status := s.sessionStatus(session.SessionId)
		probe := spawn.OpenCodeSessionProbe{}
		if status == "" {
			probe = s.probeOpenCodeSession(rail, session.SessionId)
			status = probe.Status
		}
		if status == spawn.SessionStatusIdle || status == spawn.SessionStatusError || (probe.Known && !probe.Exists) {
			if err := s.closeSessionTarget(rail, db, opt, session); err != nil {
				return false, err
			}
			if err := s.finishSession(rail, db, session.SessionId); err != nil {
				return false, err
			}
			return true, nil
		}
		return false, nil
	}
	if !live {
		probe := s.probeOpenCodeSession(rail, session.SessionId)
		if probe.Known && !probe.Exists {
			if err := s.handleUnexpectedDeathLocked(rail, db, opt, session, "Worker Session ended unexpectedly while the ticket is still Followed; the Worker was stopped."); err != nil {
				return false, err
			}
			return true, nil
		}
	}
	return false, nil
}

type workerTicketRow struct {
	RecordId     string  `gorm:"column:record_id"`
	Title        string  `gorm:"column:title"`
	Status       string  `gorm:"column:status"`
	Deleted      bool    `gorm:"column:deleted"`
	AgentSpawnId *string `gorm:"column:agent_spawn_id"`
}

func loadWorkerTicketRow(rail miso.Rail, db *gorm.DB, ticketId string) (workerTicketRow, error) {
	var row workerTicketRow
	n, err := dbquery.NewQuery(rail, db).
		Table(ticket.TableTicket).
		Select("record_id, title, status, deleted, agent_spawn_id").
		Eq("record_id", ticketId).
		Scan(&row)
	if err != nil {
		return workerTicketRow{}, errs.Wrapf(err, "failed to load ticket %s", ticketId)
	}
	if n < 1 || row.Deleted {
		return workerTicketRow{}, codedErr(ErrCodeTicketNotFound, "Ticket %s not found", ticketId)
	}
	return row, nil
}

func (s *Service) resolveSessionTarget(rail miso.Rail, db *gorm.DB, session *WorkerSession) (tmuxTarget, bool, error) {
	if target, ok := s.getTarget(session.SessionId); ok {
		return target, true, nil
	}
	row, err := loadWorkerTicketRow(rail, db, session.TicketId)
	if err != nil {
		if !errorsAsMisoCode(err, ErrCodeTicketNotFound) {
			return tmuxTarget{}, false, err
		}
	} else if row.AgentSpawnId != nil && strings.TrimSpace(*row.AgentSpawnId) != "" {
		spawnRow, found, err := ticket.FindAgentSpawn(rail, db, session.TicketId)
		if err != nil {
			return tmuxTarget{}, false, err
		}
		if found && spawnRow.TmuxSession != "" && spawnRow.TmuxWindowId != "" {
			target := tmuxTarget{session: spawnRow.TmuxSession, windowId: spawnRow.TmuxWindowId, windowName: spawnRow.TmuxWindowName}
			s.setTarget(session.SessionId, target)
			return target, true, nil
		}
	}
	target, found, err := s.findTargetByProcess(rail, session.SessionId)
	if err != nil || !found {
		return tmuxTarget{}, false, err
	}
	s.setTarget(session.SessionId, target)
	return target, true, nil
}

func (s *Service) findTargetByProcess(rail miso.Rail, sessionId string) (tmuxTarget, bool, error) {
	launcher := s.launcherInstance()
	if launcher == nil {
		return tmuxTarget{}, false, nil
	}
	tmuxPath, err := launcher.ResolveBinary("tmux")
	if err != nil {
		rail.Warnf("Worker could not resolve tmux while locating session %s: %v", sessionId, err)
		return tmuxTarget{}, false, nil
	}
	processes, err := launcher.ListProcesses()
	if err != nil {
		rail.Warnf("Worker could not list processes while locating session %s: %v", sessionId, err)
		return tmuxTarget{}, false, nil
	}
	var matchedProcess *spawn.AgentProcess
	for i := range processes {
		if spawn.ProcessRunsOpencode(processes[i].Args, sessionId) {
			matchedProcess = &processes[i]
			break
		}
	}
	if matchedProcess == nil {
		return tmuxTarget{}, false, nil
	}
	windows, err := launcher.ListWindows(tmuxPath)
	if err != nil {
		rail.Warnf("Worker could not list tmux windows while locating session %s: %v", sessionId, err)
		return tmuxTarget{}, false, nil
	}
	for _, window := range windows {
		for _, pane := range window.Panes {
			if (matchedProcess.Pid > 0 && pane.Pid == matchedProcess.Pid) || (matchedProcess.Tty != "" && pane.Tty == matchedProcess.Tty) {
				return tmuxTarget{tmuxPath: tmuxPath, session: window.Session, windowId: window.WindowId, windowName: window.WindowName}, true, nil
			}
		}
	}
	return tmuxTarget{}, false, nil
}

func (s *Service) sessionWindowLive(rail miso.Rail, launcher spawn.Launcher, sessionId string) (bool, bool) {
	if launcher == nil {
		return false, false
	}
	target, found := s.getTarget(sessionId)
	tmuxPath := target.tmuxPath
	if tmuxPath == "" {
		resolved, err := launcher.ResolveBinary("tmux")
		if err != nil {
			rail.Warnf("Worker could not resolve tmux while checking session %s: %v", sessionId, err)
			return false, false
		}
		tmuxPath = resolved
	}
	windows, err := launcher.ListWindows(tmuxPath)
	if err != nil {
		rail.Warnf("Worker could not list tmux windows while checking session %s: %v", sessionId, err)
		return false, false
	}
	if !found || target.windowId == "" {
		return false, true
	}
	for _, window := range windows {
		if window.Dead {
			continue
		}
		if window.Session == target.session && window.WindowId == target.windowId {
			return true, true
		}
	}
	return false, true
}

func (s *Service) sessionWindowLiveState(rail miso.Rail, db *gorm.DB, session *WorkerSession) (bool, bool, error) {
	if _, _, err := s.resolveSessionTarget(rail, db, session); err != nil {
		return false, false, err
	}
	launcher := s.launcherInstance()
	live, known := s.sessionWindowLive(rail, launcher, session.SessionId)
	if known && !live {
		if _, cached := s.getTarget(session.SessionId); cached {
			s.removeTarget(session.SessionId)
			if _, _, err := s.resolveSessionTarget(rail, db, session); err != nil {
				return false, false, err
			}
			live, known = s.sessionWindowLive(rail, launcher, session.SessionId)
		}
	}
	return live, known, nil
}

func (s *Service) closeSessionTarget(rail miso.Rail, db *gorm.DB, opt homeoption.HomeOption, session *WorkerSession) error {
	if _, _, err := s.sessionWindowLiveState(rail, db, session); err != nil {
		return err
	}
	target, found, err := s.resolveSessionTarget(rail, db, session)
	if err != nil {
		return err
	}
	if found && target.windowId != "" {
		launcher := s.launcherInstance()
		if launcher != nil {
			tmuxPath := target.tmuxPath
			if tmuxPath == "" {
				resolved, resolveErr := launcher.ResolveBinary("tmux")
				if resolveErr != nil {
					rail.Warnf("Worker could not resolve tmux to close window %s: %v", target.windowId, resolveErr)
				} else {
					tmuxPath = resolved
				}
			}
			if tmuxPath != "" {
				if windows, listErr := launcher.ListWindows(tmuxPath); listErr != nil {
					if killErr := launcher.KillWindow(tmuxPath, target.windowId); killErr != nil {
						rail.Warnf("Failed to close Worker tmux window %s: %v", target.windowId, killErr)
					}
				} else {
					for _, window := range windows {
						if window.Session == target.session && window.WindowId == target.windowId {
							if killErr := launcher.KillWindow(tmuxPath, target.windowId); killErr != nil {
								rail.Warnf("Failed to close Worker tmux window %s: %v", target.windowId, killErr)
							}
							break
						}
					}
				}
				s.removeTarget(session.SessionId)
				s.killWorkerSessionIfEmpty(rail, db, launcher, tmuxPath, opt, target.session)
			}
		}
	}
	return nil
}

func (s *Service) killWorkerSessionIfEmpty(rail miso.Rail, db *gorm.DB, launcher spawn.Launcher, tmuxPath string, opt homeoption.HomeOption, tmuxSession string) {
	if tmuxSession == "" {
		return
	}
	state, found, err := loadWorkerState(rail, db, opt.RecordId)
	if err != nil {
		rail.Warnf("Failed to load Worker state for Home Option %s: %v", opt.RecordId, err)
		return
	}
	if found && state.Started {
		return
	}
	windows, err := launcher.ListWindows(tmuxPath)
	if err != nil {
		rail.Warnf("Worker could not list tmux windows before killing empty session %s: %v", tmuxSession, err)
		return
	}
	for _, window := range windows {
		if window.Session == tmuxSession {
			return
		}
	}
	if err := launcher.KillSession(tmuxPath, tmuxSession); err != nil {
		rail.Warnf("Failed to kill empty Worker tmux session %s: %v", tmuxSession, err)
	}
}

func (s *Service) removeTarget(sessionId string) {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	delete(s.targets, sessionId)
}

func (s *Service) claimTicketLocked(rail miso.Rail, db *gorm.DB, opt homeoption.HomeOption, candidate ticket.Ticket) (bool, error) {
	sessionId, err := spawn.NewSessionId()
	if err != nil {
		return false, err
	}
	workerSessionId := idutil.New()
	launchOpt := opt
	_, claimed, err := ticket.ClaimForWorker(rail, db, ticket.WorkerClaimParam{
		TicketId:  candidate.RecordId,
		SessionId: sessionId,
		Validate: func(tx *gorm.DB, t ticket.Ticket) (bool, error) {
			current, err := loadActiveHomeOption(rail, tx, opt.RecordId)
			if err != nil {
				if errorsAsMisoCode(err, ErrCodeHomeOptionNotFound) {
					return false, nil
				}
				return false, err
			}
			if !strings.EqualFold(strings.TrimSpace(t.Home), strings.TrimSpace(current.Name)) {
				return false, nil
			}
			sessions, err := unfinishedSessionsForHome(rail, tx, opt.RecordId)
			if err != nil {
				return false, err
			}
			if len(sessions) >= current.MaxWorkers {
				return false, nil
			}
			byTicket, err := unfinishedSessionForTicket(rail, tx, t.RecordId)
			if err != nil {
				return false, err
			}
			if byTicket != nil {
				return false, nil
			}
			launchOpt = current
			return true, nil
		},
		RecordSession: func(tx *gorm.DB, t ticket.Ticket, now atom.Time) error {
			row := WorkerSession{
				RecordId:     workerSessionId,
				SessionId:    sessionId,
				HomeOptionId: opt.RecordId,
				Home:         strings.TrimSpace(opt.Name),
				TicketId:     t.RecordId,
				State:        SessionStateActive,
				StartedAt:    now,
			}
			_, err := dbquery.NewQuery(rail, tx).Table(TableWorkerSession).Create(&row)
			return err
		},
	})
	if err != nil {
		return false, err
	}
	if !claimed {
		return false, nil
	}
	launchErr := s.launchSessionLocked(rail, db, launchOpt, candidate, sessionId)
	if launchErr != nil {
		session := &WorkerSession{
			SessionId: sessionId,
			TicketId:  candidate.RecordId,
		}
		if err := s.handleUnexpectedDeathLocked(rail, db, launchOpt, session, fmt.Sprintf("Worker failed to launch the session: %v", launchErr)); err != nil {
			return false, err
		}
	}
	ticket.NotifyWorkersChanged()
	return true, nil
}

func (s *Service) launcherInstance() spawn.Launcher {
	if s == nil || s.launcher == nil {
		return nil
	}
	return s.launcher()
}

func (s *Service) launchSessionLocked(rail miso.Rail, db *gorm.DB, opt homeoption.HomeOption, t ticket.Ticket, sessionId string) error {
	launcher := s.launcherInstance()
	if launcher == nil {
		return codedErr(ErrCodeWorkerHomePathMissing, "tmux launcher is unavailable")
	}
	if blocked, reason, code := homePathBlock(opt); blocked {
		return codedErr(code, "%s", reason)
	}
	tmuxPath, err := launcher.ResolveBinary("tmux")
	if err != nil {
		return err
	}
	opencodePath, err := launcher.ResolveBinary(spawn.AgentOpencode)
	if err != nil {
		return err
	}
	workDir := strings.TrimSpace(opt.AbsolutePath)
	worktree := ticketWorktree{}
	if opt.MaxWorkers > 1 {
		created, err := createTicketWorktree(opt, t.RecordId)
		if err != nil {
			return err
		}
		worktree = created
		workDir = worktree.path
	}
	s.warmOpenCodeLocation(rail, workDir)
	if err := s.createOpenCodeSession(rail, sessionId, workDir); err != nil {
		return err
	}
	prompt := buildWorkerPrompt(opt.Name, t.RecordId, t.Title, sessionId, opt.ExtraPrompt, worktree)
	sessionName := TmuxSessionName(opt)
	windowName := workerWindowName(opt.Name, t.Title)
	env := []string{
		spawn.EnvOpencode + "=" + opencodePath,
		spawn.EnvSessionId + "=" + sessionId,
	}
	windowId, err := launcher.NewSessionWindow(spawn.WindowRequest{
		TmuxBinary: tmuxPath,
		Session:    sessionName,
		WindowName: windowName,
		WorkDir:    workDir,
		Env:        env,
		Command:    spawn.NewChatWindowCommand,
	})
	if err != nil {
		s.deleteOpenCodeSession(rail, sessionId)
		return err
	}
	s.setTarget(sessionId, tmuxTarget{tmuxPath: tmuxPath, session: sessionName, windowId: windowId, windowName: windowName})
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds:      []string{t.RecordId},
		Agent:          spawn.AgentOpencode,
		SessionId:      sessionId,
		TmuxSession:    sessionName,
		TmuxWindowId:   windowId,
		TmuxWindowName: windowName,
	}); err != nil {
		if killErr := launcher.KillWindow(tmuxPath, windowId); killErr != nil {
			rail.Warnf("Failed to kill worker tmux window %s after Agent Attachment failure: %v", windowId, killErr)
		}
		s.removeTarget(sessionId)
		s.deleteOpenCodeSession(rail, sessionId)
		return err
	}
	if err := s.promptOpenCodeSession(rail, sessionId, prompt); err != nil {
		s.deleteOpenCodeSession(rail, sessionId)
		return err
	}
	return nil
}

func (s *Service) handleUnexpectedDeathLocked(rail miso.Rail, db *gorm.DB, opt homeoption.HomeOption, session *WorkerSession, comment string) error {
	if _, err := ticket.AppendComment(rail, db, session.TicketId, comment); err != nil {
		rail.Warnf("Failed to append Worker failure comment to ticket %s: %v", session.TicketId, err)
	}
	if err := s.finishSession(rail, db, session.SessionId); err != nil {
		return err
	}
	if err := s.stopHomeWorker(rail, db, opt.RecordId); err != nil {
		return err
	}
	if err := s.closeSessionTarget(rail, db, opt, session); err != nil {
		rail.Warnf("Failed to close Worker Session %s tmux target: %v", session.SessionId, err)
	}
	return nil
}

func (s *Service) finishSession(rail miso.Rail, db *gorm.DB, sessionId string) error {
	now := atom.Now()
	if err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Eq("session_id", sessionId).
		NotInsertModelFields().
		Set("state", SessionStateFinished).
		Set("finished_at", now).
		UpdateAny(); err != nil {
		return errs.Wrapf(err, "failed to finish Worker Session %s", sessionId)
	}
	ticket.NotifyWorkersChanged()
	return nil
}

func (s *Service) stopHomeWorker(rail miso.Rail, db *gorm.DB, homeOptionId string) error {
	now := atom.Now()
	if err := dbquery.NewQuery(rail, db).
		Table(TableWorkerState).
		Eq("home_option_id", homeOptionId).
		NotInsertModelFields().
		Set("started", false).
		Set("updated_at", now).
		UpdateAny(); err != nil {
		return errs.Wrapf(err, "failed to stop Worker for Home Option %s", homeOptionId)
	}
	ticket.NotifyWorkersChanged()
	return nil
}

func (s *Service) setTarget(sessionId string, target tmuxTarget) {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	if s.targets == nil {
		s.targets = make(map[string]tmuxTarget)
	}
	s.targets[sessionId] = target
}

func (s *Service) getTarget(sessionId string) (tmuxTarget, bool) {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	target, ok := s.targets[sessionId]
	return target, ok
}

func buildWorkerPrompt(home, ticketId, ticketTitle, sessionId, extraPrompt string, worktree ticketWorktree) string {
	verifyTarget := "the Home Option path."
	if worktree.path != "" {
		verifyTarget = "its ticket worktree."
	}
	verifyLine := "Load the ticketbox skill and the dev-flow skill. Before you start, follow dev-flow strictly: determine which lane to follow, grill the ticket with the user, and confirm the lane and plan with the user. Do not start work until the user confirms. Read the ticket description and its comments newest first, then implement, test and verify the ticket in " + verifyTarget
	lines := []string{
		spawn.BuiltinTicketboxPrompt,
		fmt.Sprintf("You are the Ticketbox Worker for Home \"%s\". Work on ticket %s (%s). The ticket is already Followed with followed remark session=%s; do not move it to Followed.", home, ticketId, ticketTitle, sessionId),
		verifyLine,
	}
	if worktree.path != "" {
		lines = append(lines, fmt.Sprintf("The ticket worktree is %s on branch %s; work in that worktree and report its directory to Ticketbox with the ticketbox skill so Branch diff can include it.", worktree.path, worktree.branch))
	}
	lines = append(lines,
		"Rename this opencode session to a short meaningful title that you derive from the ticket (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode).",
		"Commit the verified change on its branch and append a concise handover comment to the ticket. Keep the ticket Followed and stop this turn without calling finish; the Worker keeps the session while the ticket stays Followed and waits for the user's review.",
		fmt.Sprintf(`Only after the code is merged and the user explicitly agrees that the task is done, move the ticket to done with the required remark and call POST /ticket/agent/session/finish with {"id":"%s","sessionId":"%s","reason":"<short reason>"} so the Worker releases this session. Do not move the ticket to done or call finish earlier. Never move a completed ticket back to ready; hand it back to ready only when the user agrees the task is not done (for example wrong, unclear, blocked or already solved), and confirm with the user first. If the ticket leaves Followed, stop without calling finish; the Worker closes the session when the ticket leaves Followed. Do not call finish while still working, and do not change the ticket status only to finish.`, ticketId, sessionId),
		"After finish, the Worker waits for this turn to become idle and then closes the tmux window; the Agent Chat remains viewable.",
	)
	if extra := strings.TrimSpace(extraPrompt); extra != "" {
		lines = append(lines, extra)
	}
	return strings.Join(lines, "\n")
}

func workerWindowName(optName, title string) string {
	runes := []rune(title)
	if len(runes) > 30 {
		return fmt.Sprintf("%s-%s ...", optName, string(runes[:30]))
	}
	return fmt.Sprintf("%s-%s", optName, title)
}

func errorsAsMisoCode(err error, code string) bool {
	var me *errs.MisoErr
	if !errors.As(err, &me) {
		return false
	}
	return me.Code() == code
}

func (s *Service) entryForOption(rail miso.Rail, db *gorm.DB, opt homeoption.HomeOption) (Entry, error) {
	entries, err := s.buildEntries(rail, db, []homeoption.HomeOption{opt})
	if err != nil {
		return Entry{}, err
	}
	if len(entries) == 0 {
		return Entry{}, nil
	}
	return entries[0], nil
}

func (s *Service) buildEntries(rail miso.Rail, db *gorm.DB, options []homeoption.HomeOption) ([]Entry, error) {
	states, err := allWorkerStates(rail, db)
	if err != nil {
		return nil, err
	}
	unfinished, err := allUnfinishedSessions(rail, db)
	if err != nil {
		return nil, err
	}
	ready, err := readyTickets(rail, db)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(options))
	for _, opt := range options {
		state := states[opt.RecordId]
		sessions := unfinished[opt.RecordId]
		blocked, reason, _ := homePathBlock(opt)
		activeCount := len(sessions)
		entry := Entry{
			HomeOptionId:   opt.RecordId,
			Home:           opt.Name,
			Started:        state.Started,
			Draining:       activeCount > 0 && !state.Started,
			Blocked:        blocked,
			BlockedReason:  reason,
			MaxWorkers:     opt.MaxWorkers,
			ActiveCount:    activeCount,
			CurrentTickets: make([]CurrentTicket, 0, activeCount),
		}
		waiting := false
		for i := range sessions {
			if s.sessionStatus != nil && s.sessionStatus(sessions[i].SessionId) == spawn.SessionStatusWaiting {
				waiting = true
				break
			}
		}
		switch {
		case activeCount > 0 && waiting:
			entry.State = StateWaiting
		case activeCount > 0:
			entry.State = StateRunning
		case blocked || !state.Started:
			entry.State = StateStopped
		default:
			entry.State = StateIdle
		}
		for i := range sessions {
			current, err := loadCurrentTicket(rail, db, sessions[i].TicketId)
			if err != nil {
				return nil, err
			}
			if current != nil {
				entry.CurrentTickets = append(entry.CurrentTickets, *current)
			}
		}
		claimable := claimableTicketsForHome(opt.Name, ready)
		entry.QueuedCount = len(claimable)
		if len(claimable) > 0 {
			entry.NextTicket = &NextTicket{ID: claimable[0].RecordId, Title: claimable[0].Title}
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func loadActiveHomeOption(rail miso.Rail, db *gorm.DB, id string) (homeoption.HomeOption, error) {
	var opt homeoption.HomeOption
	n, err := dbquery.NewQuery(rail, db).
		Table(homeoption.TableHomeOption).
		Eq("record_id", id).
		Eq("deleted", false).
		Scan(&opt)
	if err != nil {
		return homeoption.HomeOption{}, errs.Wrapf(err, "failed to load Home Option %s", id)
	}
	if n < 1 {
		return homeoption.HomeOption{}, codedErr(ErrCodeHomeOptionNotFound, "Home Option %s not found", id)
	}
	return opt, nil
}

func activeHomeOptions(rail miso.Rail, db *gorm.DB) ([]homeoption.HomeOption, error) {
	rows := make([]homeoption.HomeOption, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(homeoption.TableHomeOption).
		Eq("deleted", false).
		OrderDesc("created_at").
		OrderDesc("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Home Options")
	}
	return rows, nil
}

func loadWorkerState(rail miso.Rail, db *gorm.DB, homeOptionId string) (WorkerState, bool, error) {
	var row WorkerState
	n, err := dbquery.NewQuery(rail, db).
		Table(TableWorkerState).
		Eq("home_option_id", homeOptionId).
		Scan(&row)
	if err != nil {
		return WorkerState{}, false, errs.Wrapf(err, "failed to load Worker state for Home Option %s", homeOptionId)
	}
	return row, n > 0, nil
}

func allWorkerStates(rail miso.Rail, db *gorm.DB) (map[string]WorkerState, error) {
	rows := make([]WorkerState, 0)
	if _, err := dbquery.NewQuery(rail, db).Table(TableWorkerState).Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Worker states")
	}
	result := make(map[string]WorkerState, len(rows))
	for _, row := range rows {
		result[row.HomeOptionId] = row
	}
	return result, nil
}

func unfinishedSessionsForHome(rail miso.Rail, db *gorm.DB, homeOptionId string) ([]WorkerSession, error) {
	rows := make([]WorkerSession, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Eq("home_option_id", homeOptionId).
		In("state", []string{SessionStateActive, SessionStateFinishRequested}).
		OrderAsc("started_at").
		OrderAsc("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list unfinished Worker Sessions for Home Option %s", homeOptionId)
	}
	return rows, nil
}

func unfinishedSessionForTicket(rail miso.Rail, db *gorm.DB, ticketId string) (*WorkerSession, error) {
	var row WorkerSession
	n, err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Eq("ticket_id", ticketId).
		In("state", []string{SessionStateActive, SessionStateFinishRequested}).
		OrderDesc("started_at").
		OrderDesc("record_id").
		Limit(1).
		Scan(&row)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to load unfinished Worker Session for ticket %s", ticketId)
	}
	if n < 1 {
		return nil, nil
	}
	return &row, nil
}

func allUnfinishedSessions(rail miso.Rail, db *gorm.DB) (map[string][]WorkerSession, error) {
	rows := make([]WorkerSession, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		In("state", []string{SessionStateActive, SessionStateFinishRequested}).
		OrderAsc("started_at").
		OrderAsc("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list unfinished Worker Sessions")
	}
	result := make(map[string][]WorkerSession)
	for i := range rows {
		result[rows[i].HomeOptionId] = append(result[rows[i].HomeOptionId], rows[i])
	}
	return result, nil
}

func readyTickets(rail miso.Rail, db *gorm.DB) ([]ticket.Ticket, error) {
	rows := make([]ticket.Ticket, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(ticket.TableTicket).
		Eq("status", ticket.StatusReady).
		Eq("deleted", false).
		Order("created_at").
		Order("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list ready tickets")
	}
	return rows, nil
}

func claimableTicketsForHome(home string, ready []ticket.Ticket) []ticket.Ticket {
	target := strings.TrimSpace(home)
	result := make([]ticket.Ticket, 0)
	for _, t := range ready {
		if !strings.EqualFold(strings.TrimSpace(t.Home), target) {
			continue
		}
		if t.AgentSpawnId != nil && strings.TrimSpace(*t.AgentSpawnId) != "" {
			continue
		}
		result = append(result, t)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Prioritized != result[j].Prioritized {
			return result[i].Prioritized
		}
		if !result[i].CreatedAt.Equal(result[j].CreatedAt.Time) {
			return result[i].CreatedAt.Time.Before(result[j].CreatedAt.Time)
		}
		return result[i].RecordId < result[j].RecordId
	})
	return result
}

func loadCurrentTicket(rail miso.Rail, db *gorm.DB, ticketId string) (*CurrentTicket, error) {
	type row struct {
		RecordId string `gorm:"column:record_id"`
		Title    string `gorm:"column:title"`
		Status   string `gorm:"column:status"`
	}
	var r row
	n, err := dbquery.NewQuery(rail, db).
		Table(ticket.TableTicket).
		Select("record_id, title, status").
		Eq("record_id", ticketId).
		Scan(&r)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to load ticket %s", ticketId)
	}
	if n < 1 {
		return nil, nil
	}
	return &CurrentTicket{ID: r.RecordId, Title: r.Title, Status: r.Status}, nil
}

func homePathBlock(opt homeoption.HomeOption) (bool, string, string) {
	path := strings.TrimSpace(opt.AbsolutePath)
	if path == "" {
		return true, "Home Option has no absolute path", ErrCodeWorkerHomePathMissing
	}
	if !filepath.IsAbs(path) {
		return true, "Home Option path is not absolute", ErrCodeWorkerHomePathMissing
	}
	info, err := os.Stat(path)
	if err != nil {
		return true, "Home Option path is invalid: " + err.Error(), ErrCodeWorkerHomePathMissing
	}
	if !info.IsDir() {
		return true, "Home Option path is not a directory", ErrCodeWorkerHomePathMissing
	}
	if opt.MaxWorkers > 1 && !isGitWorktreeRoot(path) {
		return true, homeNotGitReason, ErrCodeWorkerHomeNotGit
	}
	return false, "", ""
}

func codedErr(code string, msg string, args ...any) error {
	return errs.NewErrfCode(code, msg, args...)
}
