// Seam: Worker domain/service — shared temporary SQLite, fake launcher and fake OpenCode session
// status fixtures for public Worker operation tests.
package worker

import (
	"sync"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type fakeWorkerStatus struct {
	mu       sync.Mutex
	statuses map[string]string
}

func newFakeWorkerStatus() *fakeWorkerStatus {
	return &fakeWorkerStatus{statuses: map[string]string{}}
}

func (f *fakeWorkerStatus) set(sessionId, status string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.statuses[sessionId] = status
}

func (f *fakeWorkerStatus) get(sessionId string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.statuses[sessionId]
}

type fakeWorkerProbe struct {
	mu     sync.Mutex
	probes map[string]spawn.OpenCodeSessionProbe
}

func newFakeWorkerProbe() *fakeWorkerProbe {
	return &fakeWorkerProbe{probes: map[string]spawn.OpenCodeSessionProbe{}}
}

func (f *fakeWorkerProbe) set(sessionId string, probe spawn.OpenCodeSessionProbe) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.probes[sessionId] = probe
}

func (f *fakeWorkerProbe) probe(_ miso.Rail, sessionId string) spawn.OpenCodeSessionProbe {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.probes[sessionId]
}

type fakeWorkerOpenCodeCreate struct {
	sessionId string
	workDir   string
}

type fakeWorkerOpenCodePrompt struct {
	sessionId string
	text      string
}

type fakeWorkerOpenCode struct {
	mu        sync.Mutex
	creates   []fakeWorkerOpenCodeCreate
	prompts   []fakeWorkerOpenCodePrompt
	deletes   []string
	createErr error
	promptErr error
	onCreate  func()
	onPrompt  func()
}

func newFakeWorkerOpenCode() *fakeWorkerOpenCode {
	return &fakeWorkerOpenCode{}
}

func (f *fakeWorkerOpenCode) create(_ miso.Rail, sessionId, workDir string) error {
	f.mu.Lock()
	hook := f.onCreate
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.creates = append(f.creates, fakeWorkerOpenCodeCreate{sessionId: sessionId, workDir: workDir})
	return f.createErr
}

func (f *fakeWorkerOpenCode) prompt(_ miso.Rail, sessionId, text string) error {
	f.mu.Lock()
	hook := f.onPrompt
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.prompts = append(f.prompts, fakeWorkerOpenCodePrompt{sessionId: sessionId, text: text})
	return f.promptErr
}

func (f *fakeWorkerOpenCode) delete(_ miso.Rail, sessionId string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deletes = append(f.deletes, sessionId)
}

func (f *fakeWorkerOpenCode) snapshot() ([]fakeWorkerOpenCodeCreate, []fakeWorkerOpenCodePrompt, []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeWorkerOpenCodeCreate(nil), f.creates...),
		append([]fakeWorkerOpenCodePrompt(nil), f.prompts...),
		append([]string(nil), f.deletes...)
}

func (f *fakeWorkerOpenCode) options() []ServiceOption {
	return []ServiceOption{
		WithOpenCodeSessionCreate(f.create),
		WithOpenCodeSessionPrompt(f.prompt),
		WithOpenCodeSessionDelete(f.delete),
	}
}

func newTestWorkerService(launcher spawn.Launcher, status func(string) string, opts ...ServiceOption) *Service {
	svc, _ := newTestWorkerServiceWithOpenCode(launcher, status, opts...)
	return svc
}

func newTestWorkerServiceWithOpenCode(launcher spawn.Launcher, status func(string) string, opts ...ServiceOption) (*Service, *fakeWorkerOpenCode) {
	fake := newFakeWorkerOpenCode()
	all := append(fake.options(), opts...)
	return NewService(launcher, status, all...), fake
}

func startWorkerClaim(t *testing.T, rail miso.Rail, db *gorm.DB, opt homeoption.Entry, launcher *fakeWorkerLauncher, status *fakeWorkerStatus, opts ...ServiceOption) (*Service, ticket.Entry, string) {
	t.Helper()
	var statusFunc func(string) string
	if status != nil {
		statusFunc = status.get
	}
	svc := newTestWorkerService(launcher, statusFunc, opts...)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 || len(list.Workers[0].CurrentTickets) != 1 {
		t.Fatalf("workers after Start = %+v, want one worker with current ticket", list.Workers)
	}
	ticketId := list.Workers[0].CurrentTickets[0].ID
	claimed, err := ticket.Get(rail, db, ticketId)
	if err != nil {
		t.Fatalf("Get claimed ticket: %v", err)
	}
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	if sessionId == "" {
		t.Fatalf("claimed ticket remark = %q, want session id", claimed.FollowedRemark)
	}
	return svc, claimed, sessionId
}
