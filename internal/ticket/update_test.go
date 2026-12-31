// Seam: ticket domain service — field update, validation and the read-only guard against a real temporary SQLite database.
package ticket

import (
	"strings"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func ticketThroughList(t *testing.T, rail miso.Rail, db *gorm.DB, id string) Entry {
	t.Helper()
	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, entry := range res.Tickets {
		if entry.RecordId == id {
			return entry
		}
	}
	t.Fatalf("ticket %q not returned by List", id)
	return Entry{}
}

func TestUpdatePersistsEachField(t *testing.T) {
	db := newDBWithHomes(t, "Portal")
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)
	time.Sleep(10 * time.Millisecond)

	entry, err := Update(rail, db, UpdateParam{
		RecordId:    seeded.RecordId,
		Title:       "  Edited title  ",
		Home:        "  Portal  ",
		Description: "  Edited description  ",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if entry.Title != "Edited title" {
		t.Fatalf("title = %q, want trimmed %q", entry.Title, "Edited title")
	}
	if entry.Home != "Portal" {
		t.Fatalf("home = %q, want trimmed %q", entry.Home, "Portal")
	}
	if entry.Description != "Edited description" {
		t.Fatalf("description = %q, want trimmed %q", entry.Description, "Edited description")
	}
	if !entry.UpdatedAt.After(seeded.UpdatedAt) {
		t.Fatalf("updatedAt = %v, want after %v", entry.UpdatedAt, seeded.UpdatedAt)
	}

	stored := ticketThroughList(t, rail, db, seeded.RecordId)
	if stored.Title != "Edited title" || stored.Home != "Portal" || stored.Description != "Edited description" {
		t.Fatalf("stored ticket = %+v, want the edited title, home and description", stored)
	}
	if stored.Status != StatusDraft {
		t.Fatalf("status = %q, want unchanged %q", stored.Status, StatusDraft)
	}
}

func TestUpdateRejectsBlankTitleAndHome(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)

	cases := map[string]UpdateParam{
		"title": {RecordId: seeded.RecordId, Title: "   ", Home: "ticketbox", Description: "desc"},
		"home":  {RecordId: seeded.RecordId, Title: "title", Home: "\t\n", Description: "desc"},
	}
	for field, p := range cases {
		t.Run(field, func(t *testing.T) {
			_, err := Update(rail, db, p)
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("Update with blank %s err = %v (code %q), want %q", field, err, code, ErrCodeValidationFailed)
			}
			stored := ticketThroughList(t, rail, db, seeded.RecordId)
			if stored.Title != seeded.Title || stored.Home != seeded.Home {
				t.Fatalf("stored ticket = %+v, want the seeded title and home unchanged", stored)
			}
		})
	}
}

func TestUpdateRejectsOverlongTitleAndHome(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	atLimit := strings.Repeat("x", MaxTitleLen)
	seedHomeOption(t, db, atLimit)
	if _, err := Update(rail, db, UpdateParam{
		RecordId: seedTicket(t, db, StatusDraft).RecordId, Title: atLimit, Home: atLimit, Description: "d",
	}); err != nil {
		t.Fatalf("Update at %d characters: %v", MaxTitleLen, err)
	}

	tooLong := strings.Repeat("x", MaxTitleLen+1)
	for _, p := range []UpdateParam{
		{Title: tooLong, Home: "h", Description: "d"},
		{Title: "t", Home: tooLong, Description: "d"},
	} {
		id := seedTicket(t, db, StatusDraft).RecordId
		p.RecordId = id
		if _, err := Update(rail, db, p); errorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("Update with %d-character field err = %v (code %q), want %q", len(tooLong), err, errorCode(err), ErrCodeValidationFailed)
		}
	}
}

func TestUpdateAcceptsClearedDescription(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	entry, err := Update(rail, db, UpdateParam{RecordId: seeded.RecordId, Title: "Title", Home: "ticketbox", Description: "   "})
	if err != nil {
		t.Fatalf("Update with cleared description: %v", err)
	}
	if entry.Description != "" {
		t.Fatalf("description = %q, want empty", entry.Description)
	}
	if stored := ticketThroughList(t, rail, db, seeded.RecordId); stored.Description != "" {
		t.Fatalf("stored description = %q, want empty", stored.Description)
	}
}

func TestUpdateRejectsReadOnlyTickets(t *testing.T) {
	db := newDBWithHomes(t, "edited")
	rail := miso.EmptyRail()

	done := seedTicket(t, db, StatusDone)
	closed := seedTicket(t, db, StatusClosed)
	followed := seedTicket(t, db, StatusFollowed)
	deleted := seedTicket(t, db, StatusDraft)
	if err := db.Model(&Ticket{}).Where("record_id = ?", deleted.RecordId).Update("deleted", true).Error; err != nil {
		t.Fatalf("flag deleted: %v", err)
	}

	cases := map[string]Entry{"done": done, "closed": closed, "followed": followed, "deleted": deleted}
	for name, seeded := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Update(rail, db, UpdateParam{
				RecordId: seeded.RecordId, Title: "Edited", Home: "edited", Description: "edited",
			})
			if code := errorCode(err); code != ErrCodeTicketReadOnly {
				t.Fatalf("Update %s err = %v (code %q), want %q", name, err, code, ErrCodeTicketReadOnly)
			}
			if name == "deleted" {
				return
			}
			stored := ticketThroughList(t, rail, db, seeded.RecordId)
			if stored.Title != seeded.Title || stored.Home != seeded.Home || stored.Description != seeded.Description {
				t.Fatalf("stored ticket = %+v, want the seeded fields unchanged", stored)
			}
		})
	}
}

func TestUpdateUnknownId(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	_, err := Update(rail, db, UpdateParam{RecordId: "424242", Title: "t", Home: "h", Description: "d"})
	if code := errorCode(err); code != ErrCodeTicketNotFound {
		t.Fatalf("Update unknown id err = %v (code %q), want %q", err, code, ErrCodeTicketNotFound)
	}
}

func TestUpdateValidatesBeforeLookup(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	_, err := Update(rail, db, UpdateParam{RecordId: "424242", Title: " ", Home: "h", Description: "d"})
	if code := errorCode(err); code != ErrCodeValidationFailed {
		t.Fatalf("Update with blank title and unknown id err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
	}
}

func TestUpdateReadOnlyPrecedesImageIdsValidation(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDone)

	badLists := map[string][]string{
		"malformed":  {""},
		"duplicate":  {"20123456789ABCDEFGHJKMNPQR0", "20123456789ABCDEFGHJKMNPQR0"},
		"over limit": overLimitImageIds(),
	}
	for name, ids := range badLists {
		t.Run("done "+name, func(t *testing.T) {
			_, err := Update(rail, db, UpdateParam{
				RecordId: seeded.RecordId, Title: "t", Home: "h", Description: "d", ImageIds: ids,
			})
			if code := errorCode(err); code != ErrCodeTicketReadOnly {
				t.Fatalf("Update err = %v (code %q), want %q", err, code, ErrCodeTicketReadOnly)
			}
		})
	}

	deleted := seedTicket(t, db, StatusDraft)
	if err := db.Model(&Ticket{}).Where("record_id = ?", deleted.RecordId).Update("deleted", true).Error; err != nil {
		t.Fatalf("flag deleted: %v", err)
	}
	for name, ids := range badLists {
		t.Run("deleted "+name, func(t *testing.T) {
			_, err := Update(rail, db, UpdateParam{
				RecordId: deleted.RecordId, Title: "t", Home: "h", Description: "d", ImageIds: ids,
			})
			if code := errorCode(err); code != ErrCodeTicketReadOnly {
				t.Fatalf("Update err = %v (code %q), want %q", err, code, ErrCodeTicketReadOnly)
			}
		})
	}
}
