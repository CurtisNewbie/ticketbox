// Seam: Worker domain/service — shared temporary SQLite, fake launcher and fake OpenCode session
// status fixtures for public Worker operation tests.
package worker

import (
	"sync"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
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

func startWorkerClaim(t *testing.T, rail miso.Rail, db *gorm.DB, opt homeoption.Entry, launcher *fakeWorkerLauncher, status *fakeWorkerStatus) (*Service, ticket.Entry, string) {
	t.Helper()
	var statusFunc func(string) string
	if status != nil {
		statusFunc = status.get
	}
	svc := NewService(launcher, statusFunc)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 || list.Workers[0].CurrentTicket == nil {
		t.Fatalf("workers after Start = %+v, want one worker with current ticket", list.Workers)
	}
	ticketId := list.Workers[0].CurrentTicket.ID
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
