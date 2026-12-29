// Seam: ticket domain service — status transitions and read-only rules against a real temporary SQLite database.
package ticket

import (
	"slices"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func seedTicket(t *testing.T, db *gorm.DB, status string) Entry {
	t.Helper()
	return seedTicketEntry(t, db, Ticket{RecordId: idutil.New(), Title: "Ticket", Home: "ticketbox", Description: "desc", Status: status})
}

func seedTicketEntry(t *testing.T, db *gorm.DB, tk Ticket) Entry {
	t.Helper()
	if err := db.Create(&tk).Error; err != nil {
		t.Fatalf("seed ticket in status %q: %v", tk.Status, err)
	}
	return toEntry(tk, nil, nil)
}

func TestStatusesMarksReadyAsDefault(t *testing.T) {
	var defaults []string
	for _, status := range Statuses() {
		if status.Default {
			defaults = append(defaults, status.Value)
		}
	}
	if !slices.Equal(defaults, []string{StatusReady}) {
		t.Fatalf("default statuses = %v, want [%s]", defaults, StatusReady)
	}
}

func TestEntryCarriesEditableAndNextStatuses(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	cases := []struct {
		status   string
		editable bool
		next     []string
	}{
		{StatusDraft, true, []string{StatusReady, StatusClosed}},
		{StatusReady, true, []string{StatusFollowed, StatusDraft, StatusClosed}},
		{StatusFollowed, false, []string{StatusDone, StatusReady, StatusDraft, StatusClosed}},
		{StatusDone, false, []string{}},
		{StatusClosed, false, []string{StatusDraft}},
	}
	for _, c := range cases {
		t.Run(c.status, func(t *testing.T) {
			seeded := seedTicket(t, db, c.status)

			res, err := List(rail, db, ListParam{})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			var entry Entry
			for _, e := range res.Tickets {
				if e.RecordId == seeded.RecordId {
					entry = e
				}
			}
			if entry.RecordId != seeded.RecordId {
				t.Fatalf("ticket %q not returned by List", seeded.RecordId)
			}
			if entry.Editable != c.editable {
				t.Fatalf("%s editable = %v, want %v", c.status, entry.Editable, c.editable)
			}
			if !slices.Equal(entry.NextStatuses, c.next) {
				t.Fatalf("%s nextStatuses = %v, want %v", c.status, entry.NextStatuses, c.next)
			}
		})
	}
}

func TestStatusTransitionReturnsUpdatedEntry(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	draft := seedTicket(t, db, StatusDraft)
	time.Sleep(10 * time.Millisecond)

	entry, err := Transition(rail, db, draft.RecordId, StatusReady, "")
	if err != nil {
		t.Fatalf("Transition: %v", err)
	}
	if !entry.UpdatedAt.After(draft.UpdatedAt) {
		t.Fatalf("updatedAt = %v, want after %v", entry.UpdatedAt, draft.UpdatedAt)
	}
	if !entry.Editable {
		t.Fatal("ready ticket should be editable")
	}
	if !slices.Equal(entry.NextStatuses, []string{StatusFollowed, StatusDraft, StatusClosed}) {
		t.Fatalf("nextStatuses = %v, want [followed draft closed]", entry.NextStatuses)
	}
}

func TestStatusTransitionLegalPairs(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	walk := func(t *testing.T, id string, targets ...string) {
		t.Helper()
		for _, target := range targets {
			entry, err := Transition(rail, db, id, target, "")
			if err != nil {
				t.Fatalf("Transition to %q: %v", target, err)
			}
			if entry.Status != target {
				t.Fatalf("status = %q, want %q", entry.Status, target)
			}
		}
	}

	t.Run("draft to ready to followed to done", func(t *testing.T) {
		walk(t, seedTicket(t, db, StatusDraft).RecordId, StatusReady, StatusFollowed, StatusDone)
	})
	t.Run("draft to closed to draft", func(t *testing.T) {
		walk(t, seedTicket(t, db, StatusDraft).RecordId, StatusClosed, StatusDraft, StatusReady)
	})
	t.Run("ready to closed", func(t *testing.T) {
		walk(t, seedTicket(t, db, StatusReady).RecordId, StatusClosed)
	})
	t.Run("ready back to draft and ready again", func(t *testing.T) {
		walk(t, seedTicket(t, db, StatusReady).RecordId, StatusDraft, StatusReady)
	})
	t.Run("followed back to ready and followed again", func(t *testing.T) {
		walk(t, seedTicket(t, db, StatusReady).RecordId, StatusFollowed, StatusReady, StatusFollowed)
	})
	t.Run("followed back to draft and ready again", func(t *testing.T) {
		walk(t, seedTicket(t, db, StatusReady).RecordId, StatusFollowed, StatusDraft, StatusReady, StatusFollowed)
	})
	t.Run("followed to closed", func(t *testing.T) {
		walk(t, seedTicket(t, db, StatusReady).RecordId, StatusFollowed, StatusClosed)
	})
}

func statusThroughList(t *testing.T, rail miso.Rail, db *gorm.DB, id string) string {
	t.Helper()
	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, entry := range res.Tickets {
		if entry.RecordId == id {
			return entry.Status
		}
	}
	t.Fatalf("ticket %q not returned by List", id)
	return ""
}

func TestStatusTransitionUnknownId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	_, err := Transition(rail, db, "424242", StatusReady, "")
	if code := errorCode(err); code != ErrCodeTicketNotFound {
		t.Fatalf("Transition unknown id err = %v (code %q), want %q", err, code, ErrCodeTicketNotFound)
	}
}

func TestDoneTicketIsReadOnly(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	done := seedTicket(t, db, StatusDone)

	for _, target := range []string{StatusDraft, StatusReady, StatusClosed, StatusDone} {
		t.Run(target, func(t *testing.T) {
			_, err := Transition(rail, db, done.RecordId, target, "")
			if code := errorCode(err); code != ErrCodeTicketReadOnly {
				t.Fatalf("Transition done to %q err = %v (code %q), want %q", target, err, code, ErrCodeTicketReadOnly)
			}
			if got := statusThroughList(t, rail, db, done.RecordId); got != StatusDone {
				t.Fatalf("status after rejected transition = %q, want %q", got, StatusDone)
			}
		})
	}
}

func TestEnsureEditableRejectsReadOnlyTickets(t *testing.T) {
	cases := []struct {
		name   string
		ticket Ticket
		edits  bool
	}{
		{"draft", Ticket{RecordId: "t1", Status: StatusDraft}, true},
		{"ready", Ticket{RecordId: "t2", Status: StatusReady}, true},
		{"followed", Ticket{RecordId: "t7", Status: StatusFollowed}, false},
		{"done", Ticket{RecordId: "t3", Status: StatusDone}, false},
		{"closed", Ticket{RecordId: "t4", Status: StatusClosed}, false},
		{"deleted draft", Ticket{RecordId: "t5", Status: StatusDraft, Deleted: true}, false},
		{"deleted ready", Ticket{RecordId: "t6", Status: StatusReady, Deleted: true}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := EnsureEditable(c.ticket)
			if c.edits {
				if err != nil {
					t.Fatalf("EnsureEditable(%s) = %v, want nil", c.name, err)
				}
				return
			}
			if code := errorCode(err); code != ErrCodeTicketReadOnly {
				t.Fatalf("EnsureEditable(%s) err = %v (code %q), want %q", c.name, err, code, ErrCodeTicketReadOnly)
			}
		})
	}
}

func TestStatusTransitionRejectsIllegalPairs(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	cases := []struct {
		from    string
		targets []string
		code    string
	}{
		{StatusDraft, []string{StatusDraft, StatusFollowed, StatusDone}, ErrCodeInvalidTransition},
		{StatusReady, []string{StatusReady, StatusDone}, ErrCodeInvalidTransition},
		{StatusFollowed, []string{StatusFollowed}, ErrCodeInvalidTransition},
		// A closed ticket is read-only for status changes; only reopening to draft may proceed.
		{StatusClosed, []string{StatusClosed, StatusReady, StatusFollowed, StatusDone}, ErrCodeTicketReadOnly},
	}
	for _, c := range cases {
		for _, target := range c.targets {
			t.Run(c.from+" to "+target, func(t *testing.T) {
				entry := seedTicket(t, db, c.from)

				_, err := Transition(rail, db, entry.RecordId, target, "")
				if code := errorCode(err); code != c.code {
					t.Fatalf("Transition %s to %q err = %v (code %q), want %q", c.from, target, err, code, c.code)
				}
				if got := statusThroughList(t, rail, db, entry.RecordId); got != c.from {
					t.Fatalf("status after rejected transition = %q, want %q", got, c.from)
				}
			})
		}
	}
}

func TestStatusTransitionRejectsUnknownTarget(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	// The value is validated before the read-only and legal-set checks, so a done ticket reports
	// the unknown target too.
	for _, status := range []string{StatusDraft, StatusDone} {
		entry := seedTicket(t, db, status)
		for _, target := range []string{"bogus", "", "Draft"} {
			t.Run(status+" to "+target, func(t *testing.T) {
				_, err := Transition(rail, db, entry.RecordId, target, "")
				if code := errorCode(err); code != ErrCodeValidationFailed {
					t.Fatalf("Transition %s to %q err = %v (code %q), want %q", status, target, err, code, ErrCodeValidationFailed)
				}
				if got := statusThroughList(t, rail, db, entry.RecordId); got != status {
					t.Fatalf("status after rejected transition = %q, want %q", got, status)
				}
			})
		}
	}
}
