// Seam: Worker domain/service — public Worker Session history query against temporary SQLite:
// per-Home ordering and record id tie-break, paging, deleted-ticket join and failure codes.
package worker

import (
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

func TestWorkerListSessionsOrdersByStartedTimeThenRecordIdAndPagesOneHome(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	other := createWorkerHomeOption(t, rail, db, "other", t.TempDir())
	firstTicket := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	deletedTicket := createWorkerTicket(t, rail, db, "ticketbox", "Deleted", ticket.StatusReady)
	if _, err := ticket.Delete(rail, db, deletedTicket.RecordId); err != nil {
		t.Fatalf("delete ticket: %v", err)
	}

	base := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	sameTime := atom.WrapTime(base)
	rows := []WorkerSession{
		{RecordId: "rec_z", SessionId: "ses_z", HomeOptionId: opt.RecordId, Home: "ticketbox", TicketId: firstTicket.RecordId, State: SessionStateFinished, StartedAt: atom.WrapTime(base.Add(-time.Minute))},
		{RecordId: "rec_a", SessionId: "ses_a", HomeOptionId: opt.RecordId, Home: "ticketbox", TicketId: firstTicket.RecordId, State: SessionStateFinished, StartedAt: sameTime},
		{RecordId: "rec_b", SessionId: "ses_b", HomeOptionId: opt.RecordId, Home: "ticketbox", TicketId: firstTicket.RecordId, State: SessionStateActive, StartedAt: sameTime},
		{RecordId: "rec_c", SessionId: "ses_c", HomeOptionId: opt.RecordId, Home: "ticketbox", TicketId: deletedTicket.RecordId, State: SessionStateFinishRequested, StartedAt: sameTime},
		{RecordId: "rec_other", SessionId: "ses_other", HomeOptionId: other.RecordId, Home: "other", TicketId: firstTicket.RecordId, State: SessionStateActive, StartedAt: sameTime},
	}
	for i := range rows {
		if err := db.Create(&rows[i]).Error; err != nil {
			t.Fatalf("create Worker Session %s: %v", rows[i].SessionId, err)
		}
	}

	svc := newTestWorkerService(nil, nil)
	res, err := svc.ListSessions(rail, db, opt.RecordId, 0, 0)
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if res.Page != 1 || res.Size != 15 || res.Total != 4 || len(res.Sessions) != 4 {
		t.Fatalf("result = %+v, want page 1 size 15 total 4 sessions", res)
	}
	wantOrder := []string{"ses_c", "ses_b", "ses_a", "ses_z"}
	for i, want := range wantOrder {
		if res.Sessions[i].SessionId != want {
			t.Fatalf("session[%d] = %q, want order %v", i, res.Sessions[i].SessionId, wantOrder)
		}
	}
	if res.Sessions[0].Ticket != (SessionTicket{ID: deletedTicket.RecordId, Title: "Deleted", Status: ticket.StatusReady, Deleted: true}) {
		t.Fatalf("deleted ticket entry = %+v, want deleted ticket history row", res.Sessions[0].Ticket)
	}

	page, err := svc.ListSessions(rail, db, opt.RecordId, 2, 2)
	if err != nil {
		t.Fatalf("ListSessions page 2: %v", err)
	}
	if page.Page != 2 || page.Size != 2 || page.Total != 4 || len(page.Sessions) != 2 ||
		page.Sessions[0].SessionId != "ses_a" || page.Sessions[1].SessionId != "ses_z" {
		t.Fatalf("page 2 = %+v, want ses_a then ses_z", page)
	}
}

func TestWorkerListSessionsValidationAndHomeOptionNotFound(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	deletedOpt := createWorkerHomeOption(t, rail, db, "deleted", t.TempDir())
	if _, err := homeoption.Delete(rail, db, deletedOpt.RecordId); err != nil {
		t.Fatalf("delete Home Option: %v", err)
	}
	svc := newTestWorkerService(nil, nil)
	if _, err := svc.ListSessions(rail, db, "   ", 0, 0); workerErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank id error = %v, want %s", err, ErrCodeValidationFailed)
	}
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {0, 201}} {
		if _, err := svc.ListSessions(rail, db, opt.RecordId, p[0], p[1]); workerErrorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("ListSessions paging %v error = %v, want %s", p, err, ErrCodeValidationFailed)
		}
	}
	if _, err := svc.ListSessions(rail, db, "nosuchid", 0, 0); workerErrorCode(err) != ErrCodeHomeOptionNotFound {
		t.Fatalf("unknown Home Option error = %v, want %s", err, ErrCodeHomeOptionNotFound)
	}
	if _, err := svc.ListSessions(rail, db, deletedOpt.RecordId, 0, 0); workerErrorCode(err) != ErrCodeHomeOptionNotFound {
		t.Fatalf("deleted Home Option error = %v, want %s", err, ErrCodeHomeOptionNotFound)
	}
	res, err := svc.ListSessions(rail, db, opt.RecordId, 0, 0)
	if err != nil || res.Sessions == nil || len(res.Sessions) != 0 {
		t.Fatalf("empty Home Option = %+v, %v; want non-nil empty sessions", res, err)
	}
}
