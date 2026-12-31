// Seam: ticket domain service — Create, List, the deleted list, Delete and Restore against a real
// temporary SQLite database.
package ticket

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

func errorCode(err error) string {
	var me *errs.MisoErr
	if errors.As(err, &me) {
		return me.Code()
	}
	return ""
}

func errorMsg(err error) string {
	var me *errs.MisoErr
	if errors.As(err, &me) {
		return me.Msg()
	}
	return ""
}

func seedHomeOption(t *testing.T, db *gorm.DB, name string) {
	t.Helper()
	if _, err := homeoption.Create(miso.EmptyRail(), db, homeoption.CreateParam{Name: name, AbsolutePath: "/work/home"}); err != nil {
		t.Fatalf("seed home option %q: %v", name, err)
	}
}

func newDB(t *testing.T) *gorm.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ticketbox.db")
	miso.SetProp(sqlite.PropSqliteFile, dbPath)
	db, err := sqlite.NewConn(dbPath, false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := homeoption.AutoMigrate(db); err != nil {
		t.Fatalf("migrate home options: %v", err)
	}
	return db
}

func newDBWithHomes(t *testing.T, homes ...string) *gorm.DB {
	t.Helper()
	db := newDB(t)
	for _, home := range homes {
		seedHomeOption(t, db, home)
	}
	return db
}

func TestCreateTicket(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	entry, err := Create(rail, db, CreateParam{
		Title:       "  Ship the ticket box  ",
		Home:        "ticketbox",
		Description: "The box lists tickets.",
		Status:      StatusDraft,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if entry.RecordId == "" {
		t.Fatal("created ticket has no id")
	}
	if entry.Title != "Ship the ticket box" {
		t.Fatalf("title = %q, want trimmed %q", entry.Title, "Ship the ticket box")
	}
	if entry.Home != "ticketbox" {
		t.Fatalf("home = %q, want %q", entry.Home, "ticketbox")
	}
	if entry.Description != "The box lists tickets." {
		t.Fatalf("description = %q, want %q", entry.Description, "The box lists tickets.")
	}
	if entry.Status != StatusDraft {
		t.Fatalf("status = %q, want %q", entry.Status, StatusDraft)
	}
	if entry.CreatedAt.IsZero() || entry.UpdatedAt.IsZero() {
		t.Fatalf("timestamps not set: createdAt=%v updatedAt=%v", entry.CreatedAt, entry.UpdatedAt)
	}
}

func TestCreateTicketRejectsBlankTitleAndHome(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	cases := map[string]CreateParam{
		"title": {Title: "   ", Home: "ticketbox", Description: "desc", Status: StatusDraft},
		"home":  {Title: "title", Home: "\t\n", Description: "desc", Status: StatusDraft},
	}
	for field, p := range cases {
		t.Run(field, func(t *testing.T) {
			if _, err := Create(rail, db, p); errorCode(err) != ErrCodeValidationFailed {
				t.Fatalf("Create err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
			}
		})
	}
}

func TestCreateTicketAllowsBlankDescription(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	for _, description := range []string{"", "  ", "\t\n"} {
		entry, err := Create(rail, db, CreateParam{
			Title:       "Title",
			Home:        "ticketbox",
			Description: description,
			Status:      StatusReady,
		})
		if err != nil {
			t.Fatalf("Create with description %q: %v", description, err)
		}
		if entry.Description != "" {
			t.Fatalf("description = %q, want empty", entry.Description)
		}
	}
}

func TestCreateTicketRejectsUnknownStatus(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	for _, status := range []string{StatusDone, StatusClosed, "bogus", ""} {
		t.Run(status, func(t *testing.T) {
			_, err := Create(rail, db, CreateParam{Title: "t", Home: "h", Description: "d", Status: status})
			if errorCode(err) != ErrCodeValidationFailed {
				t.Fatalf("status %q err = %v (code %q), want %q", status, err, errorCode(err), ErrCodeValidationFailed)
			}
		})
	}

	_, err := Create(rail, db, CreateParam{Title: "t", Home: "h", Description: "d", Status: StatusDone})
	if msg := errorMsg(err); msg != "Status must be draft or ready" {
		t.Fatalf("message = %q, want it to name the creatable statuses", msg)
	}
}

func TestCreateTicketRejectsOverlongTitleAndHome(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	longest := strings.Repeat("x", MaxTitleLen)
	seedHomeOption(t, db, longest)
	if _, err := Create(rail, db, CreateParam{Title: longest, Home: longest, Description: "d", Status: StatusReady}); err != nil {
		t.Fatalf("Create at %d characters: %v", MaxTitleLen, err)
	}

	tooLong := strings.Repeat("x", MaxTitleLen+1)
	if _, err := Create(rail, db, CreateParam{Title: tooLong, Home: "h", Description: "d", Status: StatusReady}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("long title err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
	if _, err := Create(rail, db, CreateParam{Title: "t", Home: tooLong, Description: "d", Status: StatusReady}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("long home err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
}

func createTickets(t *testing.T, db *gorm.DB, n int) []Entry {
	t.Helper()
	rail := miso.EmptyRail()
	entries := make([]Entry, 0, n)
	for i := 0; i < n; i++ {
		e, err := Create(rail, db, CreateParam{
			Title:       "Ticket",
			Home:        "ticketbox",
			Description: "desc",
			Status:      StatusDraft,
		})
		if err != nil {
			t.Fatalf("Create #%d: %v", i, err)
		}
		entries = append(entries, e)
	}
	return entries
}

func TestListTicketsNewestFirst(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	entries := createTickets(t, db, 3)

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if res.Total != 3 {
		t.Fatalf("total = %d, want 3", res.Total)
	}
	want := []string{entries[2].RecordId, entries[1].RecordId, entries[0].RecordId}
	if len(res.Tickets) != len(want) {
		t.Fatalf("tickets = %d rows, want %d", len(res.Tickets), len(want))
	}
	for i, id := range want {
		if res.Tickets[i].RecordId != id {
			t.Fatalf("ticket[%d].id = %q, want %q (newest first)", i, res.Tickets[i].RecordId, id)
		}
	}
}

func seedListedTicket(t *testing.T, db *gorm.DB, id, status string, createdAt, updatedAt atom.Time) {
	t.Helper()
	seedTicketEntry(t, db, Ticket{RecordId: id, Title: id, Home: "ticketbox", Description: "desc", Status: status, CreatedAt: createdAt, UpdatedAt: updatedAt})
}

func minutesAfter(base atom.Time, minutes int) atom.Time {
	return base.Add(time.Duration(minutes) * time.Minute)
}

func assertTicketOrder(t *testing.T, res ListResult, wantTotal int64, want []string) {
	t.Helper()
	if res.Total != wantTotal || len(res.Tickets) != len(want) {
		t.Fatalf("tickets = %d rows, total %d, want %d rows and total %d", len(res.Tickets), res.Total, len(want), wantTotal)
	}
	for i, id := range want {
		if res.Tickets[i].RecordId != id {
			got := make([]string, len(res.Tickets))
			for j, entry := range res.Tickets {
				got[j] = entry.RecordId
			}
			t.Fatalf("ticket order = %v, want %v", got, want)
		}
	}
}

func TestListTicketsOrdersByStatusThenUpdatedAtThenRecordId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	base := atom.Now()

	seedListedTicket(t, db, "closed", StatusClosed, minutesAfter(base, 5), minutesAfter(base, 50))
	seedListedTicket(t, db, "done", StatusDone, minutesAfter(base, 4), minutesAfter(base, 40))
	seedListedTicket(t, db, "draft", StatusDraft, minutesAfter(base, 3), minutesAfter(base, 30))
	seedListedTicket(t, db, "followed", StatusFollowed, minutesAfter(base, 2), minutesAfter(base, 20))
	seedListedTicket(t, db, "ready-old", StatusReady, minutesAfter(base, 0), minutesAfter(base, 1))
	seedListedTicket(t, db, "ready-tie-a", StatusReady, minutesAfter(base, 1), minutesAfter(base, 10))
	seedListedTicket(t, db, "ready-tie-b", StatusReady, minutesAfter(base, 1), minutesAfter(base, 10))
	seedListedTicket(t, db, "ready-new", StatusReady, minutesAfter(base, 6), minutesAfter(base, 11))

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertTicketOrder(t, res, 8, []string{"ready-new", "ready-tie-b", "ready-tie-a", "ready-old", "followed", "draft", "done", "closed"})
}

func TestListTicketsOrdersFilteredAndPagedResults(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	base := atom.Now()

	seedListedTicket(t, db, "match-ready-low", StatusReady, minutesAfter(base, 0), minutesAfter(base, 1))
	seedListedTicket(t, db, "match-ready-high", StatusReady, minutesAfter(base, 1), minutesAfter(base, 5))
	seedListedTicket(t, db, "match-done-high", StatusDone, minutesAfter(base, 2), minutesAfter(base, 9))
	seedListedTicket(t, db, "match-done-low", StatusDone, minutesAfter(base, 3), minutesAfter(base, 2))
	seedListedTicket(t, db, "other-draft", StatusDraft, minutesAfter(base, 4), minutesAfter(base, 20))

	filtered, err := List(rail, db, ListParam{Keyword: "match"})
	if err != nil {
		t.Fatalf("List keyword: %v", err)
	}
	assertTicketOrder(t, filtered, 4, []string{"match-ready-high", "match-ready-low", "match-done-high", "match-done-low"})

	byHome, err := List(rail, db, ListParam{Home: "ticketbox"})
	if err != nil {
		t.Fatalf("List home: %v", err)
	}
	assertTicketOrder(t, byHome, 5, []string{"match-ready-high", "match-ready-low", "other-draft", "match-done-high", "match-done-low"})

	first, err := List(rail, db, ListParam{Statuses: []string{StatusReady, StatusDone}, Page: 1, Size: 2})
	if err != nil {
		t.Fatalf("List page 1: %v", err)
	}
	assertTicketOrder(t, first, 4, []string{"match-ready-high", "match-ready-low"})

	last, err := List(rail, db, ListParam{Statuses: []string{StatusReady, StatusDone}, Page: 2, Size: 2})
	if err != nil {
		t.Fatalf("List page 2: %v", err)
	}
	assertTicketOrder(t, last, 4, []string{"match-done-high", "match-done-low"})
}

func TestListTicketsReordersAfterUpdateAndTransition(t *testing.T) {
	t.Run("update moves ticket ahead within status", func(t *testing.T) {
		db := newDBWithHomes(t, "ticketbox")
		rail := miso.EmptyRail()
		base := atom.Now()
		seedListedTicket(t, db, "ready-stale", StatusReady, minutesAfter(base, -30), minutesAfter(base, -30))
		seedListedTicket(t, db, "ready-other", StatusReady, minutesAfter(base, -20), minutesAfter(base, -20))
		seedListedTicket(t, db, "draft", StatusDraft, minutesAfter(base, -40), minutesAfter(base, -40))

		if _, err := Update(rail, db, UpdateParam{RecordId: "ready-stale", Title: "edited", Home: "ticketbox", Description: "desc"}); err != nil {
			t.Fatalf("Update: %v", err)
		}
		res, err := List(rail, db, ListParam{})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		assertTicketOrder(t, res, 3, []string{"ready-stale", "ready-other", "draft"})
	})

	t.Run("transition moves ticket into priority status", func(t *testing.T) {
		db := newDBWithHomes(t, "ticketbox")
		rail := miso.EmptyRail()
		base := atom.Now()
		seedListedTicket(t, db, "draft-old", StatusDraft, minutesAfter(base, -30), minutesAfter(base, -30))
		seedListedTicket(t, db, "ready-other", StatusReady, minutesAfter(base, -20), minutesAfter(base, -20))
		seedListedTicket(t, db, "done", StatusDone, minutesAfter(base, -10), minutesAfter(base, -10))

		if _, err := Transition(rail, db, "draft-old", StatusReady, ""); err != nil {
			t.Fatalf("Transition: %v", err)
		}
		res, err := List(rail, db, ListParam{})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		assertTicketOrder(t, res, 3, []string{"draft-old", "ready-other", "done"})
	})
}

func TestListDeletedKeepsCreationTimeOrder(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	base := atom.Now()

	seedListedTicket(t, db, "del-old", StatusClosed, minutesAfter(base, 1), minutesAfter(base, 1))
	seedListedTicket(t, db, "del-new", StatusReady, minutesAfter(base, 4), minutesAfter(base, 4))
	seedListedTicket(t, db, "del-tie-a", StatusDraft, minutesAfter(base, 3), minutesAfter(base, 3))
	seedListedTicket(t, db, "del-tie-b", StatusClosed, minutesAfter(base, 3), minutesAfter(base, 3))
	seedListedTicket(t, db, "del-mid", StatusDraft, minutesAfter(base, 2), minutesAfter(base, 2))
	for _, id := range []string{"del-old", "del-new", "del-tie-a", "del-tie-b", "del-mid"} {
		if _, err := Delete(rail, db, id); err != nil {
			t.Fatalf("Delete %s: %v", id, err)
		}
	}

	res, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	assertTicketOrder(t, res, 5, []string{"del-new", "del-tie-b", "del-tie-a", "del-mid", "del-old"})
}

func TestListTicketsPaging(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	entries := createTickets(t, db, 5)

	first, err := List(rail, db, ListParam{Page: 1, Size: 2})
	if err != nil {
		t.Fatalf("List page 1: %v", err)
	}
	if first.Page != 1 || first.Size != 2 {
		t.Fatalf("page/size = %d/%d, want 1/2", first.Page, first.Size)
	}
	if first.Total != 5 {
		t.Fatalf("total = %d, want 5", first.Total)
	}
	if len(first.Tickets) != 2 || first.Tickets[0].RecordId != entries[4].RecordId || first.Tickets[1].RecordId != entries[3].RecordId {
		t.Fatalf("page 1 tickets = %+v, want ids [%q %q]", first.Tickets, entries[4].RecordId, entries[3].RecordId)
	}

	last, err := List(rail, db, ListParam{Page: 3, Size: 2})
	if err != nil {
		t.Fatalf("List page 3: %v", err)
	}
	if len(last.Tickets) != 1 || last.Tickets[0].RecordId != entries[0].RecordId {
		t.Fatalf("page 3 tickets = %+v, want id [%q]", last.Tickets, entries[0].RecordId)
	}
	if last.Total != 5 {
		t.Fatalf("page 3 total = %d, want 5", last.Total)
	}

	beyond, err := List(rail, db, ListParam{Page: 4, Size: 2})
	if err != nil {
		t.Fatalf("List page 4: %v", err)
	}
	if len(beyond.Tickets) != 0 || beyond.Total != 5 {
		t.Fatalf("page 4 = %d tickets, total %d, want 0 and 5", len(beyond.Tickets), beyond.Total)
	}
}

func TestListTicketsExcludesDeleted(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	entries := createTickets(t, db, 2)

	if err := db.Model(&Ticket{}).Where("record_id = ?", entries[0].RecordId).Update("deleted", true).Error; err != nil {
		t.Fatalf("flag deleted: %v", err)
	}

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 {
		t.Fatalf("total = %d, want 1 (deleted excluded)", res.Total)
	}
	if len(res.Tickets) != 1 || res.Tickets[0].RecordId != entries[1].RecordId {
		t.Fatalf("tickets = %+v, want only id %q", res.Tickets, entries[1].RecordId)
	}
}

func TestListTicketsKeywordMatchesTitleHomeAndDescription(t *testing.T) {
	db := newDBWithHomes(t, "Portal", "ticketbox")
	rail := miso.EmptyRail()

	byTitle, err := Create(rail, db, CreateParam{Title: "Alpha Feature", Home: "ticketbox", Description: "nothing", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create title ticket: %v", err)
	}
	byHome, err := Create(rail, db, CreateParam{Title: "beta", Home: "Portal", Description: "nothing", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create home ticket: %v", err)
	}
	byDescription, err := Create(rail, db, CreateParam{Title: "gamma", Home: "ticketbox", Description: "Deep Search here", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create description ticket: %v", err)
	}
	if _, err := Create(rail, db, CreateParam{Title: "delta", Home: "ticketbox", Description: "nothing", Status: StatusDraft}); err != nil {
		t.Fatalf("Create control ticket: %v", err)
	}

	cases := []struct {
		name    string
		keyword string
		wantID  string
	}{
		{"title", "ALPHA", byTitle.RecordId},
		{"home", "portal", byHome.RecordId},
		{"description", "sEaRcH", byDescription.RecordId},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := List(rail, db, ListParam{Keyword: c.keyword})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if res.Total != 1 {
				t.Fatalf("total = %d, want 1", res.Total)
			}
			if len(res.Tickets) != 1 || res.Tickets[0].RecordId != c.wantID {
				t.Fatalf("tickets = %+v, want only id %q", res.Tickets, c.wantID)
			}
		})
	}
}

func TestListTicketsFiltersByHomeOnly(t *testing.T) {
	db := newDBWithHomes(t, "Portal-web", "ticketbox")
	rail := miso.EmptyRail()

	byHome, err := Create(rail, db, CreateParam{Title: "alpha", Home: "Portal-web", Description: "nothing", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create home ticket: %v", err)
	}
	if _, err := Create(rail, db, CreateParam{Title: "portal ticket", Home: "ticketbox", Description: "nothing", Status: StatusDraft}); err != nil {
		t.Fatalf("Create control ticket: %v", err)
	}

	cases := []struct {
		name   string
		home   string
		wantID string
	}{
		{"substring", "portal", byHome.RecordId},
		{"case folding", "PORTAL-WEB", byHome.RecordId},
		{"title is not searched", "portal ticket", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := List(rail, db, ListParam{Home: c.home})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if int(res.Total) != len(res.Tickets) {
				t.Fatalf("total = %d, tickets = %d", res.Total, len(res.Tickets))
			}
			if c.wantID == "" {
				if res.Total != 0 {
					t.Fatalf("tickets = %+v, want none", res.Tickets)
				}
				return
			}
			if res.Total != 1 || len(res.Tickets) != 1 || res.Tickets[0].RecordId != c.wantID {
				t.Fatalf("tickets = %+v, want only id %q", res.Tickets, c.wantID)
			}
		})
	}
}

func TestListTicketsKeywordSkipsHomeUnderHomeFilter(t *testing.T) {
	db := newDBWithHomes(t, "Portal")
	rail := miso.EmptyRail()

	byHomeOnly, err := Create(rail, db, CreateParam{Title: "alpha", Home: "Portal", Description: "nothing", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create home ticket: %v", err)
	}
	byTitle, err := Create(rail, db, CreateParam{Title: "portal work", Home: "Portal", Description: "nothing", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create title ticket: %v", err)
	}

	cases := []struct {
		name string
		home string
		want []string
	}{
		{"keyword reaches home without a home filter", "", []string{byTitle.RecordId, byHomeOnly.RecordId}},
		{"keyword skips home under a home filter", "portal", []string{byTitle.RecordId}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := List(rail, db, ListParam{Keyword: "portal", Home: c.home})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if len(res.Tickets) != len(c.want) {
				t.Fatalf("tickets = %+v, want %d", res.Tickets, len(c.want))
			}
			for i, id := range c.want {
				if res.Tickets[i].RecordId != id {
					t.Fatalf("tickets[%d] = %q, want %q", i, res.Tickets[i].RecordId, id)
				}
			}
		})
	}
}

func TestListTicketsKeywordTreatsWildcardsLiterally(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	percent, err := Create(rail, db, CreateParam{Title: "Save 100% now", Home: "ticketbox", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create percent ticket: %v", err)
	}
	if _, err := Create(rail, db, CreateParam{Title: "Save 1000 now", Home: "ticketbox", Description: "d", Status: StatusDraft}); err != nil {
		t.Fatalf("Create percent control ticket: %v", err)
	}
	underscore, err := Create(rail, db, CreateParam{Title: "under_score", Home: "ticketbox", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create underscore ticket: %v", err)
	}
	if _, err := Create(rail, db, CreateParam{Title: "underXscore", Home: "ticketbox", Description: "d", Status: StatusDraft}); err != nil {
		t.Fatalf("Create underscore control ticket: %v", err)
	}

	cases := []struct {
		name    string
		keyword string
		wantID  string
	}{
		{"percent", "100%", percent.RecordId},
		{"underscore", "under_score", underscore.RecordId},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := List(rail, db, ListParam{Keyword: c.keyword})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if res.Total != 1 {
				t.Fatalf("total = %d, want 1 (wildcard matched literally)", res.Total)
			}
			if len(res.Tickets) != 1 || res.Tickets[0].RecordId != c.wantID {
				t.Fatalf("tickets = %+v, want only id %q", res.Tickets, c.wantID)
			}
		})
	}
}

func TestListTicketsKeywordFoldsLikeTheColumn(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	eclair, err := Create(rail, db, CreateParam{Title: "Éclair", Home: "ticketbox", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create Éclair ticket: %v", err)
	}
	if _, err := Create(rail, db, CreateParam{Title: "Eclair", Home: "ticketbox", Description: "d", Status: StatusDraft}); err != nil {
		t.Fatalf("Create Eclair ticket: %v", err)
	}

	res, err := List(rail, db, ListParam{Keyword: "É"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 {
		t.Fatalf("total = %d, want 1 (keyword folded the way the column is)", res.Total)
	}
	if len(res.Tickets) != 1 || res.Tickets[0].RecordId != eclair.RecordId {
		t.Fatalf("tickets = %+v, want only id %q", res.Tickets, eclair.RecordId)
	}
}

func TestListTicketsCombinesKeywordAndStatuses(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	if _, err := Create(rail, db, CreateParam{Title: "Alpha plan", Home: "ticketbox", Description: "d", Status: StatusDraft}); err != nil {
		t.Fatalf("Create draft ticket: %v", err)
	}
	ready, err := Create(rail, db, CreateParam{Title: "Alpha build", Home: "ticketbox", Description: "d", Status: StatusReady})
	if err != nil {
		t.Fatalf("Create ready ticket: %v", err)
	}
	if _, err := Create(rail, db, CreateParam{Title: "Beta build", Home: "ticketbox", Description: "d", Status: StatusReady}); err != nil {
		t.Fatalf("Create other ready ticket: %v", err)
	}

	res, err := List(rail, db, ListParam{Keyword: "alpha", Statuses: []string{StatusReady}})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 {
		t.Fatalf("total = %d, want 1", res.Total)
	}
	if len(res.Tickets) != 1 || res.Tickets[0].RecordId != ready.RecordId {
		t.Fatalf("tickets = %+v, want only id %q", res.Tickets, ready.RecordId)
	}
}

func TestListTicketsRejectsUnknownStatus(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	cases := [][]string{{"bogus"}, {""}, {"Draft"}, {StatusDraft, "bogus"}}
	for _, statuses := range cases {
		t.Run(strings.Join(statuses, "+"), func(t *testing.T) {
			_, err := List(rail, db, ListParam{Statuses: statuses})
			if errorCode(err) != ErrCodeValidationFailed {
				t.Fatalf("statuses %v err = %v (code %q), want %q", statuses, err, errorCode(err), ErrCodeValidationFailed)
			}
		})
	}
}

func TestListTicketsFiltersByStatusSet(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	draft, err := Create(rail, db, CreateParam{Title: "d", Home: "h", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create draft: %v", err)
	}
	ready, err := Create(rail, db, CreateParam{Title: "r", Home: "h", Description: "d", Status: StatusReady})
	if err != nil {
		t.Fatalf("Create ready: %v", err)
	}
	toDone, err := Create(rail, db, CreateParam{Title: "o", Home: "h", Description: "d", Status: StatusReady})
	if err != nil {
		t.Fatalf("Create done candidate: %v", err)
	}
	if err := db.Model(&Ticket{}).Where("record_id = ?", toDone.RecordId).Update("status", StatusDone).Error; err != nil {
		t.Fatalf("mark done: %v", err)
	}

	cases := []struct {
		name     string
		statuses []string
		wantIDs  []string
	}{
		{"single", []string{StatusDraft}, []string{draft.RecordId}},
		{"two", []string{StatusReady, StatusDone}, []string{ready.RecordId, toDone.RecordId}},
		{"all", []string{StatusDraft, StatusReady, StatusDone}, []string{ready.RecordId, draft.RecordId, toDone.RecordId}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := List(rail, db, ListParam{Statuses: c.statuses})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if res.Total != int64(len(c.wantIDs)) {
				t.Fatalf("total = %d, want %d", res.Total, len(c.wantIDs))
			}
			if len(res.Tickets) != len(c.wantIDs) {
				t.Fatalf("tickets = %+v, want %d rows", res.Tickets, len(c.wantIDs))
			}
			for i, id := range c.wantIDs {
				if res.Tickets[i].RecordId != id {
					t.Fatalf("tickets[%d].id = %q, want %q", i, res.Tickets[i].RecordId, id)
				}
			}
		})
	}
}

func TestListTicketsTotalCountsFilteredSet(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	for i := 0; i < 25; i++ {
		if _, err := Create(rail, db, CreateParam{Title: "Needle", Home: "h", Description: "d", Status: StatusDraft}); err != nil {
			t.Fatalf("Create needle #%d: %v", i, err)
		}
	}
	for i := 0; i < 3; i++ {
		if _, err := Create(rail, db, CreateParam{Title: "Other", Home: "h", Description: "d", Status: StatusDraft}); err != nil {
			t.Fatalf("Create other #%d: %v", i, err)
		}
	}

	first, err := List(rail, db, ListParam{Page: 1, Size: 20, Keyword: "needle"})
	if err != nil {
		t.Fatalf("List page 1: %v", err)
	}
	if first.Total != 25 {
		t.Fatalf("total = %d, want 25 (filtered set, not page)", first.Total)
	}
	if len(first.Tickets) != 20 {
		t.Fatalf("page 1 rows = %d, want 20", len(first.Tickets))
	}

	last, err := List(rail, db, ListParam{Page: 2, Size: 20, Keyword: "needle"})
	if err != nil {
		t.Fatalf("List page 2: %v", err)
	}
	if last.Total != 25 || len(last.Tickets) != 5 {
		t.Fatalf("page 2 = %d rows with total %d, want 5 and 25", len(last.Tickets), last.Total)
	}
}

func TestDeleteTicketHidesItFromListAndKeepsStatus(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	ready, err := Create(rail, db, CreateParam{Title: "ready", Home: "ticketbox", Description: "d", Status: StatusReady})
	if err != nil {
		t.Fatalf("Create ready: %v", err)
	}
	if _, err := Create(rail, db, CreateParam{Title: "other", Home: "ticketbox", Description: "d", Status: StatusDraft}); err != nil {
		t.Fatalf("Create other: %v", err)
	}

	deleted, err := Delete(rail, db, ready.RecordId)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if deleted.Status != StatusReady {
		t.Fatalf("deleted status = %q, want unchanged %q", deleted.Status, StatusReady)
	}

	list, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if list.Total != 1 {
		t.Fatalf("list total = %d, want 1 (deleted hidden)", list.Total)
	}
	for _, entry := range list.Tickets {
		if entry.RecordId == ready.RecordId {
			t.Fatalf("list still contains deleted ticket %s", ready.RecordId)
		}
	}

	del, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	if del.Total != 1 || len(del.Tickets) != 1 {
		t.Fatalf("deleted list = %d rows, total %d, want 1", len(del.Tickets), del.Total)
	}
	if del.Tickets[0].RecordId != ready.RecordId || del.Tickets[0].Status != StatusReady {
		t.Fatalf("deleted entry = %+v, want id %q in status %q", del.Tickets[0], ready.RecordId, StatusReady)
	}
}

func TestDeleteTicketWorksFromEveryStatus(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	for _, status := range []string{StatusDraft, StatusReady, StatusFollowed, StatusDone, StatusClosed} {
		t.Run(status, func(t *testing.T) {
			seeded := seedTicket(t, db, status)

			entry, err := Delete(rail, db, seeded.RecordId)
			if err != nil {
				t.Fatalf("Delete %s: %v", status, err)
			}
			if entry.Status != status {
				t.Fatalf("status after delete = %q, want unchanged %q", entry.Status, status)
			}
			if entry.Deletable {
				t.Fatal("deleted entry should not be deletable")
			}

			del, err := ListDeleted(rail, db, ListParam{Statuses: []string{status}})
			if err != nil {
				t.Fatalf("ListDeleted: %v", err)
			}
			found := false
			for _, e := range del.Tickets {
				if e.RecordId == seeded.RecordId {
					found = true
				}
			}
			if !found {
				t.Fatalf("deleted ticket %s not in deleted list for status %q", seeded.RecordId, status)
			}
			if list, err := List(rail, db, ListParam{}); err != nil {
				t.Fatalf("List: %v", err)
			} else if list.Total != 0 {
				t.Fatalf("normal list total = %d, want 0", list.Total)
			}
		})
	}
}

func TestListTicketsExcludesDeletedWithAnyFilter(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	deleted, err := Create(rail, db, CreateParam{Title: "Alpha needle", Home: "ticketbox", Description: "d", Status: StatusReady})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	cases := []ListParam{
		{},
		{Keyword: "alpha"},
		{Statuses: []string{StatusReady}},
		{Keyword: "needle", Statuses: []string{StatusReady}},
	}
	for _, p := range cases {
		res, err := List(rail, db, p)
		if err != nil {
			t.Fatalf("List %+v: %v", p, err)
		}
		if res.Total != 0 || len(res.Tickets) != 0 {
			t.Fatalf("List %+v = %d rows, total %d, want none", p, len(res.Tickets), res.Total)
		}
	}
}

func TestDeleteTicketUnknownId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	if _, err := Delete(rail, db, "424242"); errorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("Delete unknown id err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketNotFound)
	}
	if _, err := Restore(rail, db, "424242"); errorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("Restore unknown id err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketNotFound)
	}
}

func TestRestoreTicketReturnsWithPreviousStatus(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	ready, err := Create(rail, db, CreateParam{Title: "ready", Home: "ticketbox", Description: "d", Status: StatusReady})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := Delete(rail, db, ready.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	restored, err := Restore(rail, db, ready.RecordId)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if restored.Status != StatusReady {
		t.Fatalf("restored status = %q, want unchanged %q", restored.Status, StatusReady)
	}
	if restored.Restorable || !restored.Deletable {
		t.Fatalf("restored flags = restorable %v deletable %v, want false/true", restored.Restorable, restored.Deletable)
	}

	list, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if list.Total != 1 || len(list.Tickets) != 1 || list.Tickets[0].RecordId != ready.RecordId {
		t.Fatalf("list = %+v, want ticket %q back", list, ready.RecordId)
	}
	if list.Tickets[0].Status != StatusReady {
		t.Fatalf("listed status = %q, want %q", list.Tickets[0].Status, StatusReady)
	}

	del, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	if del.Total != 0 {
		t.Fatalf("deleted list total = %d, want 0", del.Total)
	}
}

func TestDeleteAndRestoreAreNoOpsOnCurrentFlag(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	draft, err := Create(rail, db, CreateParam{Title: "draft", Home: "ticketbox", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if entry, err := Restore(rail, db, draft.RecordId); err != nil || entry.Restorable {
		t.Fatalf("Restore non-deleted = %+v, %v, want unchanged entry", entry, err)
	}
	if _, err := Delete(rail, db, draft.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	again, err := Delete(rail, db, draft.RecordId)
	if err != nil {
		t.Fatalf("Delete twice: %v", err)
	}
	if !again.Restorable || again.Deletable {
		t.Fatalf("delete twice flags = restorable %v deletable %v, want true/false", again.Restorable, again.Deletable)
	}
	if del, err := ListDeleted(rail, db, ListParam{}); err != nil {
		t.Fatalf("ListDeleted: %v", err)
	} else if del.Total != 1 {
		t.Fatalf("deleted list total = %d, want 1", del.Total)
	}
}

func TestEntryCarriesDeleteFlagsAndHidesDeletedActions(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	draft := seedTicket(t, db, StatusDraft)
	live, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	liveEntry := live.Tickets[0]
	if liveEntry.RecordId != draft.RecordId {
		t.Fatalf("listed ticket = %q, want %q", liveEntry.RecordId, draft.RecordId)
	}
	if !liveEntry.Deletable || liveEntry.Restorable {
		t.Fatalf("live flags = deletable %v restorable %v, want true/false", liveEntry.Deletable, liveEntry.Restorable)
	}

	if _, err := Delete(rail, db, draft.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	del, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	deletedEntry := del.Tickets[0]
	if deletedEntry.Editable {
		t.Fatal("deleted entry should not be editable")
	}
	if len(deletedEntry.NextStatuses) != 0 {
		t.Fatalf("deleted nextStatuses = %v, want empty", deletedEntry.NextStatuses)
	}
	if deletedEntry.Deletable || !deletedEntry.Restorable {
		t.Fatalf("deleted flags = deletable %v restorable %v, want false/true", deletedEntry.Deletable, deletedEntry.Restorable)
	}
}

func TestListDeletedFiltersAndPages(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	makeTicket := func(title, status string) string {
		t.Helper()
		e, err := Create(rail, db, CreateParam{Title: title, Home: "ticketbox", Description: "d", Status: status})
		if err != nil {
			t.Fatalf("Create %q: %v", title, err)
		}
		return e.RecordId
	}
	needleDraft := makeTicket("needle one", StatusDraft)
	needleReady := makeTicket("needle two", StatusReady)
	other := makeTicket("other", StatusReady)
	makeTicket("live needle", StatusDraft)

	for _, id := range []string{needleDraft, needleReady, other} {
		if _, err := Delete(rail, db, id); err != nil {
			t.Fatalf("Delete %s: %v", id, err)
		}
	}

	cases := []struct {
		name string
		p    ListParam
		want []string
	}{
		{"keyword", ListParam{Keyword: "NEEDLE"}, []string{needleReady, needleDraft}},
		{"status", ListParam{Statuses: []string{StatusReady}}, []string{other, needleReady}},
		{"keyword and status", ListParam{Keyword: "needle", Statuses: []string{StatusDraft}}, []string{needleDraft}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := ListDeleted(rail, db, c.p)
			if err != nil {
				t.Fatalf("ListDeleted: %v", err)
			}
			if res.Total != int64(len(c.want)) || len(res.Tickets) != len(c.want) {
				t.Fatalf("deleted list = %d rows, total %d, want %d", len(res.Tickets), res.Total, len(c.want))
			}
			for i, id := range c.want {
				if res.Tickets[i].RecordId != id {
					t.Fatalf("tickets[%d].id = %q, want %q", i, res.Tickets[i].RecordId, id)
				}
			}
		})
	}

	first, err := ListDeleted(rail, db, ListParam{Page: 1, Size: 2})
	if err != nil {
		t.Fatalf("ListDeleted page 1: %v", err)
	}
	if first.Total != 3 || len(first.Tickets) != 2 || first.Tickets[0].RecordId != other {
		t.Fatalf("page 1 = %+v, total %d, want newest two of 3", first.Tickets, first.Total)
	}
	last, err := ListDeleted(rail, db, ListParam{Page: 2, Size: 2})
	if err != nil {
		t.Fatalf("ListDeleted page 2: %v", err)
	}
	if last.Total != 3 || len(last.Tickets) != 1 || last.Tickets[0].RecordId != needleDraft {
		t.Fatalf("page 2 = %+v, total %d, want oldest one of 3", last.Tickets, last.Total)
	}
}

func TestListTicketsDefaultsAndSizeLimit(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Page != 1 || res.Size != DefaultSize {
		t.Fatalf("defaults = page %d size %d, want 1/%d", res.Page, res.Size, DefaultSize)
	}

	if _, err := List(rail, db, ListParam{Page: 1, Size: MaxSize + 1}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("size over max err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
	if _, err := List(rail, db, ListParam{Page: 1, Size: MaxSize}); err != nil {
		t.Fatalf("size at max: %v", err)
	}

	for _, p := range []ListParam{{Page: -1}, {Size: -1}, {Page: -1, Size: -1}} {
		if _, err := List(rail, db, p); errorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("List %+v err = %v (code %q), want %q", p, err, errorCode(err), ErrCodeValidationFailed)
		}
	}
}

func TestListTicketsKeywordDoesNotLeakDeletedTickets(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	live, err := Create(rail, db, CreateParam{Title: "Visible", Home: "ticketbox", Description: "needle", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create live: %v", err)
	}
	hidden, err := Create(rail, db, CreateParam{Title: "Hidden", Home: "ticketbox", Description: "needle", Status: StatusReady})
	if err != nil {
		t.Fatalf("Create hidden: %v", err)
	}
	if _, err := Delete(rail, db, hidden.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	res, err := List(rail, db, ListParam{Keyword: "needle"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 || len(res.Tickets) != 1 || res.Tickets[0].RecordId != live.RecordId {
		t.Fatalf("filtered list = total %d, tickets %+v; want only live ticket %q", res.Total, res.Tickets, live.RecordId)
	}
}
