// Seam: ticket domain service — Home validation against active Home Options for create and update
// against a real temporary SQLite database.
package ticket

import (
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func deleteHomeOption(t *testing.T, db *gorm.DB, name string) {
	t.Helper()
	if err := db.Exec("UPDATE "+homeoption.TableHomeOption+" SET deleted = ? WHERE name = ?", true, name).Error; err != nil {
		t.Fatalf("delete home option %q: %v", name, err)
	}
}

func TestCreateTicketAcceptsExactActiveHomeOptionName(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seedHomeOption(t, db, "MixedCaseHome")

	entry, err := Create(rail, db, CreateParam{
		Title:       "Title",
		Home:        "  MixedCaseHome  ",
		Description: "d",
		Status:      StatusDraft,
	})
	if err != nil {
		t.Fatalf("Create with exact active Home: %v", err)
	}
	if entry.Home != "MixedCaseHome" {
		t.Fatalf("home = %q, want %q", entry.Home, "MixedCaseHome")
	}
}

func TestUpdateTicketRejectsChangedHomeNotAnActiveHomeOption(t *testing.T) {
	cases := map[string]string{
		"unknown":   "GhostHome",
		"wrongcase": "casehome",
		"deleted":   "DeletedHome",
	}
	for name, home := range cases {
		t.Run(name, func(t *testing.T) {
			db := newDB(t)
			rail := miso.EmptyRail()
			seedHomeOption(t, db, "CaseHome")
			seedHomeOption(t, db, "DeletedHome")
			deleteHomeOption(t, db, "DeletedHome")
			seeded := seedTicket(t, db, StatusDraft)

			_, err := Update(rail, db, UpdateParam{
				RecordId:    seeded.RecordId,
				Title:       seeded.Title,
				Home:        home,
				Description: seeded.Description,
			})
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("Update changing Home to %q err = %v (code %q), want %q", home, err, code, ErrCodeValidationFailed)
			}
			stored := ticketThroughList(t, rail, db, seeded.RecordId)
			if stored.Title != seeded.Title || stored.Home != seeded.Home {
				t.Fatalf("stored ticket = %+v, want title %q and home %q unchanged", stored, seeded.Title, seeded.Home)
			}
		})
	}
}

func TestUpdateTicketAcceptsUnchangedStaleHome(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicketEntry(t, db, Ticket{
		RecordId: "20123456789ABCDEFGHJKMNPQR0",
		Title:    "Ticket",
		Home:     "LegacyHome",
		Status:   StatusDraft,
	})

	entry, err := Update(rail, db, UpdateParam{
		RecordId:    seeded.RecordId,
		Title:       "Edited",
		Home:        "  LegacyHome  ",
		Description: "updated",
	})
	if err != nil {
		t.Fatalf("Update unchanged stale Home: %v", err)
	}
	if entry.Home != "LegacyHome" {
		t.Fatalf("home = %q, want unchanged %q", entry.Home, "LegacyHome")
	}
	stored := ticketThroughList(t, rail, db, seeded.RecordId)
	if stored.Home != "LegacyHome" || stored.Title != "Edited" {
		t.Fatalf("stored ticket = %+v, want stale Home and edited title", stored)
	}
}

func TestUpdateTicketAcceptsChangedHomeExactlyMatchingActiveHomeOption(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seedHomeOption(t, db, "Portal")
	seeded := seedTicket(t, db, StatusDraft)

	entry, err := Update(rail, db, UpdateParam{
		RecordId:    seeded.RecordId,
		Title:       seeded.Title,
		Home:        "  Portal  ",
		Description: seeded.Description,
	})
	if err != nil {
		t.Fatalf("Update changing Home to active Home Option: %v", err)
	}
	if entry.Home != "Portal" {
		t.Fatalf("home = %q, want %q", entry.Home, "Portal")
	}
}

func TestUpdateTicketKeepsReadOnlyOutcomeBeforeHomeValidation(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicketEntry(t, db, Ticket{
		RecordId: "20123456789ABCDEFGHJKMNPQR1",
		Title:    "Ticket",
		Home:     "LegacyHome",
		Status:   StatusFollowed,
	})

	_, err := Update(rail, db, UpdateParam{
		RecordId:    seeded.RecordId,
		Title:       "Edited",
		Home:        "GhostHome",
		Description: "updated",
	})
	if code := errorCode(err); code != ErrCodeTicketReadOnly {
		t.Fatalf("Update read-only with invalid Home err = %v (code %q), want %q", err, code, ErrCodeTicketReadOnly)
	}
}

func TestCreateTicketRejectsHomeNotAnActiveHomeOption(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seedHomeOption(t, db, "CaseHome")
	seedHomeOption(t, db, "DeletedHome")
	deleteHomeOption(t, db, "DeletedHome")

	cases := map[string]string{
		"unknown":   "GhostHome",
		"wrongcase": "casehome",
		"deleted":   "DeletedHome",
	}
	for name, home := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Create(rail, db, CreateParam{Title: "Title", Home: home, Description: "d", Status: StatusDraft})
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("Create with Home %q err = %v (code %q), want %q", home, err, code, ErrCodeValidationFailed)
			}
			res, err := List(rail, db, ListParam{})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if res.Total != 0 {
				t.Fatalf("ticket total = %d, want 0 after rejected create", res.Total)
			}
		})
	}
}
