// Seam: Worker domain/service — Reconcile change detection emitting workers-changed for Home
// Option rename, blocked state, queue display and removal against temporary SQLite.
package worker

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/sirupsen/logrus"
)

func expectWorkerChanged(t *testing.T, changes <-chan struct{}) {
	t.Helper()
	select {
	case <-changes:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for workers-changed notification")
	}
}

func TestWorkerReconcileNotifiesWorkersChangedOnBlockedRenameQueueAndRemoval(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	path := t.TempDir()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", path)
	svc := NewService(nil, nil)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("initial Reconcile: %v", err)
	}
	changes, unsubscribe := ticket.SubscribeWorkerChanges()
	defer unsubscribe()

	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: "renamed", AbsolutePath: path,
	}); err != nil {
		t.Fatalf("rename Home Option: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile rename: %v", err)
	}
	expectWorkerChanged(t, changes)

	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: "renamed", AbsolutePath: "",
	}); err != nil {
		t.Fatalf("block Home Option: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile blocked: %v", err)
	}
	expectWorkerChanged(t, changes)

	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: "renamed", AbsolutePath: path,
	}); err != nil {
		t.Fatalf("unblock Home Option: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile unblocked: %v", err)
	}
	expectWorkerChanged(t, changes)

	if _, err := ticket.Create(rail, db, ticket.CreateParam{
		Title: "Queued", Home: "renamed", Description: "d", Status: ticket.StatusReady,
	}); err != nil {
		t.Fatalf("create queued ticket: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile queue: %v", err)
	}
	expectWorkerChanged(t, changes)

	if _, err := homeoption.Delete(rail, db, opt.RecordId); err != nil {
		t.Fatalf("delete Home Option: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile deleted Home Option: %v", err)
	}
	expectWorkerChanged(t, changes)
}

func TestWorkerLiveCheckLogsWarnWhenResolveOrListWindowsFails(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	_, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
	svc := NewService(launcher, status.get)

	logger := miso.GetLogrusLogger()
	var buf bytes.Buffer
	prevOut := logger.Out
	prevLevel := logger.GetLevel()
	logger.SetOutput(&buf)
	logger.SetLevel(logrus.WarnLevel)
	defer func() {
		logger.SetOutput(prevOut)
		logger.SetLevel(prevLevel)
	}()

	launcher.resolveErr = errors.New("tmux binary missing")
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile resolve error: %v", err)
	}
	logs := buf.String()
	if !strings.Contains(logs, "Worker could not resolve tmux while checking session "+sessionId) || !strings.Contains(logs, "tmux binary missing") {
		t.Fatalf("logs after resolve error = %q, want warn naming session and error", logs)
	}

	buf.Reset()
	launcher.resolveErr = nil
	launcher.listWindowsErr = errors.New("tmux server gone")
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile list windows error: %v", err)
	}
	logs = buf.String()
	if !strings.Contains(logs, "Worker could not list tmux windows while checking session "+sessionId) || !strings.Contains(logs, "tmux server gone") {
		t.Fatalf("logs after list windows error = %q, want warn naming session and error", logs)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 {
		t.Fatalf("worker after live check errors = %+v, %v; want running unchanged", list.Workers, err)
	}
}
