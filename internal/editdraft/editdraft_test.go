// Seam: editdraft domain service — new- and existing-ticket unsaved edits against a real
// temporary SQLite database.
package editdraft

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func sameTicketEdit(a, b TicketEditEntry) bool {
	if len(a.Images) == 0 {
		a.Images = []ticket.TicketImage{}
	}
	if len(b.Images) == 0 {
		b.Images = []ticket.TicketImage{}
	}
	return reflect.DeepEqual(a, b)
}

func sameNewTicketEdit(a, b NewTicketEditEntry) bool {
	if len(a.Images) == 0 {
		a.Images = []ticket.TicketImage{}
	}
	if len(b.Images) == 0 {
		b.Images = []ticket.TicketImage{}
	}
	return reflect.DeepEqual(a, b)
}

func errorCode(err error) string {
	var me *errs.MisoErr
	if errors.As(err, &me) {
		return me.Code()
	}
	return ""
}

func newDB(t *testing.T) (*gorm.DB, miso.Rail) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ticketbox.db")
	miso.SetProp(sqlite.PropSqliteFile, dbPath)
	db, err := sqlite.NewConn(dbPath, false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := ticket.AutoMigrate(db); err != nil {
		t.Fatalf("migrate ticket: %v", err)
	}
	if err := homeoption.AutoMigrate(db); err != nil {
		t.Fatalf("migrate home options: %v", err)
	}
	rail := miso.EmptyRail()
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "ticketbox", AbsolutePath: "/work/ticketbox"}); err != nil {
		t.Fatalf("seed home option: %v", err)
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate editdraft: %v", err)
	}
	return db, rail
}

func seedTicketInStatus(t *testing.T, db *gorm.DB, status string) ticket.Entry {
	t.Helper()
	tk := ticket.Ticket{RecordId: idutil.New(), Title: "Ticket", Home: "ticketbox", Description: "desc", Status: status}
	if err := db.Create(&tk).Error; err != nil {
		t.Fatalf("seed ticket in status %q: %v", status, err)
	}
	return ticket.Entry{RecordId: tk.RecordId, Title: tk.Title, Home: tk.Home, Description: tk.Description, Status: tk.Status}
}

func TestSaveNewTicketEditStoresRow(t *testing.T) {
	db, rail := newDB(t)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	entry, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId:    recordId,
		Title:       "  New idea  ",
		Home:        "  ticketbox  ",
		Description: "  Describe the idea  ",
		Status:      ticket.StatusReady,
		EditedAt:    1730000000456,
	})
	if err != nil {
		t.Fatalf("SaveNewTicketEdit: %v", err)
	}
	want := NewTicketEditEntry{
		RecordId:    recordId,
		Title:       "New idea",
		Home:        "ticketbox",
		Description: "Describe the idea",
		Status:      ticket.StatusReady,
		EditedAt:    1730000000456,
	}
	if !sameNewTicketEdit(entry, want) {
		t.Fatalf("entry = %+v, want %+v", entry, want)
	}
	edits, err := ListNewTicketEdits(rail, db)
	if err != nil {
		t.Fatalf("ListNewTicketEdits: %v", err)
	}
	if len(edits) != 1 || !sameNewTicketEdit(edits[0], want) {
		t.Fatalf("list = %+v, want [%+v]", edits, want)
	}
}

func TestSaveNewTicketEditAllowsBlankHome(t *testing.T) {
	db, rail := newDB(t)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	entry, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId:    recordId,
		Title:       "New idea",
		Home:        "  ",
		Description: "Describe the idea",
		Status:      ticket.StatusDraft,
		EditedAt:    1,
	})
	if err != nil {
		t.Fatalf("SaveNewTicketEdit: %v", err)
	}
	if entry.Home != "" {
		t.Fatalf("home = %q, want empty", entry.Home)
	}
}

func invalidRecordIdCases() map[string]string {
	const valid = "20123456789ABCDEFGHJKMNPQR0"
	return map[string]string{
		"short":             valid[:26],
		"long":              valid + "A",
		"wrong prefix":      "3" + valid[1:],
		"lowercase":         "2" + strings.ToLower(valid[1:]),
		"excluded letter L": valid[:26] + "L",
		"excluded letter I": valid[:26] + "I",
		"excluded letter O": valid[:26] + "O",
		"excluded letter U": valid[:26] + "U",
		"symbol":            valid[:26] + "-",
	}
}

func TestSaveNewTicketEditRejectsInvalidRecordIdFormat(t *testing.T) {
	db, rail := newDB(t)
	for name, recordId := range invalidRecordIdCases() {
		t.Run(name, func(t *testing.T) {
			_, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
				RecordId:    recordId,
				Title:       "New idea",
				Home:        "ticketbox",
				Description: "Describe the idea",
				Status:      ticket.StatusDraft,
				EditedAt:    1,
			})
			if code := errorCode(err); code != ticket.ErrCodeValidationFailed {
				t.Fatalf("err = %v (code %q), want %q", err, code, ticket.ErrCodeValidationFailed)
			}
		})
	}
}

func TestSaveNewTicketEditRejectsInvalidFields(t *testing.T) {
	db, rail := newDB(t)
	long := strings.Repeat("x", ticket.MaxHomeLen+1)
	longTitle := strings.Repeat("x", ticket.MaxTitleLen+1)
	base := NewTicketEditParam{
		RecordId:    "20123456789ABCDEFGHJKMNPQR0",
		Title:       "New idea",
		Home:        "ticketbox",
		Description: "Describe the idea",
		Status:      ticket.StatusDraft,
		EditedAt:    1,
	}
	cases := map[string]func(*NewTicketEditParam){
		"short record id": func(p *NewTicketEditParam) { p.RecordId = "abc" },
		"blank title":     func(p *NewTicketEditParam) { p.Title = "  " },
		"long title":      func(p *NewTicketEditParam) { p.Title = longTitle },
		"long home":       func(p *NewTicketEditParam) { p.Home = long },
		"empty status":    func(p *NewTicketEditParam) { p.Status = "" },
		"followed status": func(p *NewTicketEditParam) { p.Status = ticket.StatusFollowed },
		"done status":     func(p *NewTicketEditParam) { p.Status = ticket.StatusDone },
		"closed status":   func(p *NewTicketEditParam) { p.Status = ticket.StatusClosed },
		"unknown status":  func(p *NewTicketEditParam) { p.Status = "bogus" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			p := base
			mutate(&p)
			_, err := SaveNewTicketEdit(rail, db, p)
			if code := errorCode(err); code != ticket.ErrCodeValidationFailed {
				t.Fatalf("err = %v (code %q), want %q", err, code, ticket.ErrCodeValidationFailed)
			}
		})
	}
}

func TestSaveNewTicketEditAllowsBlankDescriptionWithTitle(t *testing.T) {
	db, rail := newDB(t)
	const recordId = "20123456789ABCDEFGHJKMNPQR2"

	entry, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId:    recordId,
		Title:       "Title only",
		Home:        "",
		Description: "  ",
		Status:      ticket.StatusReady,
		EditedAt:    1,
	})
	if err != nil {
		t.Fatalf("SaveNewTicketEdit: %v", err)
	}
	if entry.Title != "Title only" || entry.Description != "" {
		t.Fatalf("entry = %+v, want title and empty description", entry)
	}
}

func TestSaveNewTicketEditNewestWins(t *testing.T) {
	db, rail := newDB(t)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	first, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: recordId, Title: "first", Home: "h1", Description: "d1", Status: ticket.StatusDraft, EditedAt: 200,
	})
	if err != nil {
		t.Fatalf("first save: %v", err)
	}
	for _, editedAt := range []int64{100, 200} {
		stored, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
			RecordId: recordId, Title: "stale", Home: "h2", Description: "d2", Status: ticket.StatusReady, EditedAt: editedAt,
		})
		if err != nil {
			t.Fatalf("stale save %d: %v", editedAt, err)
		}
		if !sameNewTicketEdit(stored, first) {
			t.Fatalf("stale save %d returned %+v, want unchanged %+v", editedAt, stored, first)
		}
		edits, err := ListNewTicketEdits(rail, db)
		if err != nil {
			t.Fatalf("list after stale save %d: %v", editedAt, err)
		}
		if len(edits) != 1 || !sameNewTicketEdit(edits[0], first) {
			t.Fatalf("list after stale save %d = %+v, want [%+v]", editedAt, edits, first)
		}
	}

	newer, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: recordId, Title: "newer", Home: "h3", Description: "d3", Status: ticket.StatusReady, EditedAt: 201,
	})
	if err != nil {
		t.Fatalf("newer save: %v", err)
	}
	if newer.Title != "newer" || newer.Home != "h3" || newer.Description != "d3" ||
		newer.Status != ticket.StatusReady || newer.EditedAt != 201 {
		t.Fatalf("newer save returned %+v, want new fields", newer)
	}
	edits, err := ListNewTicketEdits(rail, db)
	if err != nil {
		t.Fatalf("list after newer save: %v", err)
	}
	if len(edits) != 1 || !sameNewTicketEdit(edits[0], newer) {
		t.Fatalf("list after newer save = %+v, want [%+v]", edits, newer)
	}
}

func TestListNewTicketEditsOrdersByEditedAtDesc(t *testing.T) {
	db, rail := newDB(t)
	saves := []NewTicketEditParam{
		{RecordId: "20123456789ABCDEFGHJKMNPQR0", Title: "oldest", Home: "h", Description: "d", Status: ticket.StatusDraft, EditedAt: 100},
		{RecordId: "20123456789ABCDEFGHJKMNPQR1", Title: "newest", Home: "h", Description: "d", Status: ticket.StatusReady, EditedAt: 300},
		{RecordId: "20123456789ABCDEFGHJKMNPQR2", Title: "middle", Home: "h", Description: "d", Status: ticket.StatusDraft, EditedAt: 200},
	}
	for _, p := range saves {
		if _, err := SaveNewTicketEdit(rail, db, p); err != nil {
			t.Fatalf("save %s: %v", p.RecordId, err)
		}
	}
	edits, err := ListNewTicketEdits(rail, db)
	if err != nil {
		t.Fatalf("ListNewTicketEdits: %v", err)
	}
	if len(edits) != 3 {
		t.Fatalf("len = %d, want 3", len(edits))
	}
	wantTitles := []string{"newest", "middle", "oldest"}
	for i, want := range wantTitles {
		if edits[i].Title != want {
			t.Fatalf("edits[%d].Title = %q, want %q (full list %+v)", i, edits[i].Title, want, edits)
		}
	}
	if edits[0].RecordId != saves[1].RecordId || edits[1].RecordId != saves[2].RecordId || edits[2].RecordId != saves[0].RecordId {
		t.Fatalf("order = %+v, want newest first", edits)
	}
}

func TestListTicketEditsOrdersByEditedAtDesc(t *testing.T) {
	db, rail := newDB(t)
	first := seedTicketInStatus(t, db, ticket.StatusDraft)
	second := seedTicketInStatus(t, db, ticket.StatusDraft)
	third := seedTicketInStatus(t, db, ticket.StatusDraft)
	saves := []struct {
		tk       ticket.Entry
		recordId string
		title    string
		editedAt int64
	}{
		{first, "20123456789ABCDEFGHJKMNPQR0", "oldest", 100},
		{second, "20123456789ABCDEFGHJKMNPQR1", "newest", 300},
		{third, "20123456789ABCDEFGHJKMNPQR2", "middle", 200},
	}
	for _, s := range saves {
		if _, err := SaveTicketEdit(rail, db, TicketEditParam{
			RecordId: s.recordId, TicketId: s.tk.RecordId, Title: s.title, Home: "h", Description: "d", EditedAt: s.editedAt,
		}); err != nil {
			t.Fatalf("save %s: %v", s.title, err)
		}
	}
	edits, err := ListTicketEdits(rail, db)
	if err != nil {
		t.Fatalf("ListTicketEdits: %v", err)
	}
	if len(edits) != 3 {
		t.Fatalf("len = %d, want 3 (%+v)", len(edits), edits)
	}
	wantTitles := []string{"newest", "middle", "oldest"}
	for i, want := range wantTitles {
		if edits[i].Title != want {
			t.Fatalf("edits[%d].Title = %q, want %q (full list %+v)", i, edits[i].Title, want, edits)
		}
	}
	if edits[0].RecordId != saves[1].recordId || edits[1].RecordId != saves[2].recordId || edits[2].RecordId != saves[0].recordId {
		t.Fatalf("order = %+v, want newest first", edits)
	}
}

func TestDiscardNewTicketEditIsIdempotent(t *testing.T) {
	db, rail := newDB(t)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"
	if _, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: recordId, Title: "t", Home: "h", Description: "d", Status: ticket.StatusDraft, EditedAt: 1,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := DiscardNewTicketEdit(rail, db, recordId); err != nil {
			t.Fatalf("discard #%d: %v", i, err)
		}
	}
	edits, err := ListNewTicketEdits(rail, db)
	if err != nil || len(edits) != 0 {
		t.Fatalf("after discard list = %+v, %v; want empty", edits, err)
	}
	if err := DiscardNewTicketEdit(rail, db, "20123456789ABCDEFGHJKMNPQRA"); err != nil {
		t.Fatalf("discard unknown: %v", err)
	}
}

func TestSweepDeletesOldNewTicketEdits(t *testing.T) {
	db, rail := newDB(t)
	now := int64(2_000_000_000_000)
	old := now - 7*24*60*60*1000 - 1
	recentId := "20123456789ABCDEFGHJKMNPQR0"
	cutoffId := "20123456789ABCDEFGHJKMNPQR1"
	oldId := "20123456789ABCDEFGHJKMNPQR2"

	for recordId, editedAt := range map[string]int64{
		recentId: now - 1000,
		cutoffId: now - 7*24*60*60*1000,
		oldId:    old,
	} {
		if _, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
			RecordId: recordId, Title: "t", Home: "h", Description: "d", Status: ticket.StatusDraft, EditedAt: editedAt,
		}); err != nil {
			t.Fatalf("save %s: %v", recordId, err)
		}
	}
	if err := Sweep(rail, db, now); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	edits, err := ListNewTicketEdits(rail, db)
	if err != nil {
		t.Fatalf("ListNewTicketEdits: %v", err)
	}
	got := map[string]bool{}
	for _, edit := range edits {
		got[edit.RecordId] = true
	}
	if !got[recentId] || !got[cutoffId] || got[oldId] {
		t.Fatalf("remaining new ticket edits = %+v, want recent and exact cutoff kept, old deleted", edits)
	}
}

func TestSaveTicketEditStoresRow(t *testing.T) {
	db, rail := newDB(t)
	tk := seedTicketInStatus(t, db, ticket.StatusDraft)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	entry, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId:    recordId,
		TicketId:    tk.RecordId,
		Title:       "  Edited title  ",
		Home:        "  portal  ",
		Description: "  Edited description  ",
		EditedAt:    1730000000123,
	})
	if err != nil {
		t.Fatalf("SaveTicketEdit: %v", err)
	}
	if entry.RecordId != recordId {
		t.Fatalf("recordId = %q, want %q", entry.RecordId, recordId)
	}
	if entry.TicketId != tk.RecordId {
		t.Fatalf("ticketId = %q, want %q", entry.TicketId, tk.RecordId)
	}
	if entry.Title != "Edited title" || entry.Home != "portal" || entry.Description != "Edited description" {
		t.Fatalf("fields = %+v, want trimmed fields", entry)
	}
	if entry.EditedAt != 1730000000123 {
		t.Fatalf("editedAt = %d, want verbatim 1730000000123", entry.EditedAt)
	}

	stored, err := GetTicketEdit(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("GetTicketEdit: %v", err)
	}
	if stored == nil {
		t.Fatal("GetTicketEdit returned nil after save")
	}
	if !sameTicketEdit(*stored, entry) {
		t.Fatalf("stored = %+v, want %+v", *stored, entry)
	}
}

func TestGetTicketEditReturnsNilWhenAbsent(t *testing.T) {
	db, rail := newDB(t)
	tk := seedTicketInStatus(t, db, ticket.StatusDraft)

	entry, err := GetTicketEdit(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("GetTicketEdit: %v", err)
	}
	if entry != nil {
		t.Fatalf("entry = %+v, want nil", entry)
	}
}

func TestSaveTicketEditRejectsInvalidRecordIdFormat(t *testing.T) {
	db, rail := newDB(t)
	tk := seedTicketInStatus(t, db, ticket.StatusDraft)
	for name, recordId := range invalidRecordIdCases() {
		t.Run(name, func(t *testing.T) {
			_, err := SaveTicketEdit(rail, db, TicketEditParam{
				RecordId: recordId, TicketId: tk.RecordId, Title: "t", Home: "h", EditedAt: 1,
			})
			if code := errorCode(err); code != ticket.ErrCodeValidationFailed {
				t.Fatalf("err = %v (code %q), want %q", err, code, ticket.ErrCodeValidationFailed)
			}
		})
	}
}

func TestSaveTicketEditAllowsBlankTitleAndHome(t *testing.T) {
	db, rail := newDB(t)
	tk := seedTicketInStatus(t, db, ticket.StatusDraft)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	entry, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: tk.RecordId, Title: "  ", Home: "  ", Description: "d", EditedAt: 1,
	})
	if err != nil {
		t.Fatalf("SaveTicketEdit: %v", err)
	}
	if entry.Title != "" || entry.Home != "" {
		t.Fatalf("entry = %+v, want blank title and home preserved as empty", entry)
	}
	stored, err := GetTicketEdit(rail, db, tk.RecordId)
	if err != nil || stored == nil || !sameTicketEdit(*stored, entry) {
		t.Fatalf("stored = %+v, %v; want %+v", stored, err, entry)
	}
}

func TestSaveTicketEditRejectsInvalidFields(t *testing.T) {
	db, rail := newDB(t)
	tk := seedTicketInStatus(t, db, ticket.StatusDraft)
	long := strings.Repeat("x", ticket.MaxTitleLen+1)

	cases := map[string]TicketEditParam{
		"long title": {RecordId: "20123456789ABCDEFGHJKMNPQR0", TicketId: tk.RecordId, Title: long, Home: "h", EditedAt: 1},
		"long home":  {RecordId: "20123456789ABCDEFGHJKMNPQR0", TicketId: tk.RecordId, Title: "t", Home: long, EditedAt: 1},
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := SaveTicketEdit(rail, db, p)
			if code := errorCode(err); code != ticket.ErrCodeValidationFailed {
				t.Fatalf("err = %v (code %q), want %q", err, code, ticket.ErrCodeValidationFailed)
			}
		})
	}
}

func TestSaveTicketEditRequiresExistingEditableTicket(t *testing.T) {
	db, rail := newDB(t)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	_, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: "999999", Title: "t", Home: "h", EditedAt: 1,
	})
	if code := errorCode(err); code != ticket.ErrCodeTicketNotFound {
		t.Fatalf("unknown ticket err = %v (code %q), want %q", err, code, ticket.ErrCodeTicketNotFound)
	}

	for _, status := range []string{ticket.StatusFollowed, ticket.StatusDone, ticket.StatusClosed} {
		t.Run(status, func(t *testing.T) {
			tk := seedTicketInStatus(t, db, status)
			_, err := SaveTicketEdit(rail, db, TicketEditParam{
				RecordId: recordId, TicketId: tk.RecordId, Title: "t", Home: "h", EditedAt: 1,
			})
			if code := errorCode(err); code != ticket.ErrCodeTicketReadOnly {
				t.Fatalf("status %s err = %v (code %q), want %q", status, err, code, ticket.ErrCodeTicketReadOnly)
			}
		})
	}

	deleted := seedTicketInStatus(t, db, ticket.StatusDraft)
	if _, err := ticket.Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("delete ticket: %v", err)
	}
	_, err = SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: deleted.RecordId, Title: "t", Home: "h", EditedAt: 1,
	})
	if code := errorCode(err); code != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("deleted ticket err = %v (code %q), want %q", err, code, ticket.ErrCodeTicketReadOnly)
	}
}

func TestSaveTicketEditNewestWins(t *testing.T) {
	db, rail := newDB(t)
	tk := seedTicketInStatus(t, db, ticket.StatusDraft)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	first, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: tk.RecordId, Title: "first", Home: "h1", Description: "d1", EditedAt: 200,
	})
	if err != nil {
		t.Fatalf("first save: %v", err)
	}

	for _, editedAt := range []int64{100, 200} {
		stored, err := SaveTicketEdit(rail, db, TicketEditParam{
			RecordId: recordId, TicketId: tk.RecordId, Title: "stale", Home: "h2", Description: "d2", EditedAt: editedAt,
		})
		if err != nil {
			t.Fatalf("stale save %d: %v", editedAt, err)
		}
		if !sameTicketEdit(stored, first) {
			t.Fatalf("stale save %d returned %+v, want unchanged %+v", editedAt, stored, first)
		}
		got, err := GetTicketEdit(rail, db, tk.RecordId)
		if err != nil || got == nil {
			t.Fatalf("get after stale save %d: %+v, %v", editedAt, got, err)
		}
		if !sameTicketEdit(*got, first) {
			t.Fatalf("stored after stale save %d = %+v, want %+v", editedAt, *got, first)
		}
	}

	newer, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: tk.RecordId, Title: "newer", Home: "h3", Description: "d3", EditedAt: 201,
	})
	if err != nil {
		t.Fatalf("newer save: %v", err)
	}
	if newer.Title != "newer" || newer.Home != "h3" || newer.Description != "d3" || newer.EditedAt != 201 {
		t.Fatalf("newer save returned %+v, want new fields", newer)
	}
	got, err := GetTicketEdit(rail, db, tk.RecordId)
	if err != nil || got == nil || got.Title != "newer" || got.EditedAt != 201 {
		t.Fatalf("stored after newer save = %+v, %v", got, err)
	}
}

func TestTicketEditKeepsAtMostOneRowPerTicket(t *testing.T) {
	db, rail := newDB(t)
	tk := seedTicketInStatus(t, db, ticket.StatusDraft)
	const firstId = "20123456789ABCDEFGHJKMNPQR0"
	const secondId = "20123456789ABCDEFGHJKMNPQR1"

	first, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: firstId, TicketId: tk.RecordId, Title: "first", Home: "h", Description: "d", EditedAt: 100,
	})
	if err != nil {
		t.Fatalf("first save: %v", err)
	}
	second, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: secondId, TicketId: tk.RecordId, Title: "second", Home: "h", Description: "d", EditedAt: 200,
	})
	if err != nil {
		t.Fatalf("second save: %v", err)
	}
	if second.RecordId != secondId || second.Title != "second" {
		t.Fatalf("second save returned %+v, want row keyed by %q", second, secondId)
	}
	got, err := GetTicketEdit(rail, db, tk.RecordId)
	if err != nil || got == nil || got.RecordId != secondId {
		t.Fatalf("stored = %+v, %v; want second row", got, err)
	}

	stale, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: firstId, TicketId: tk.RecordId, Title: "stale", Home: "h", Description: "d", EditedAt: 150,
	})
	if err != nil {
		t.Fatalf("stale save: %v", err)
	}
	if !sameTicketEdit(stale, second) {
		t.Fatalf("stale save returned %+v, want %+v", stale, second)
	}

	if err := DiscardTicketEdit(rail, db, firstId); err != nil {
		t.Fatalf("discard old id: %v", err)
	}
	still, err := GetTicketEdit(rail, db, tk.RecordId)
	if err != nil || still == nil || still.RecordId != secondId {
		t.Fatalf("after discarding replaced id stored = %+v, %v; want second row kept (first was %+v)", still, err, first)
	}
}

func TestDiscardTicketEditIsIdempotent(t *testing.T) {
	db, rail := newDB(t)
	tk := seedTicketInStatus(t, db, ticket.StatusDraft)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: tk.RecordId, Title: "t", Home: "h", Description: "d", EditedAt: 1,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := DiscardTicketEdit(rail, db, recordId); err != nil {
			t.Fatalf("discard #%d: %v", i, err)
		}
	}
	got, err := GetTicketEdit(rail, db, tk.RecordId)
	if err != nil || got != nil {
		t.Fatalf("after discard stored = %+v, %v; want nil", got, err)
	}
	if err := DiscardTicketEdit(rail, db, "20123456789ABCDEFGHJKMNPQRA"); err != nil {
		t.Fatalf("discard unknown: %v", err)
	}
}

func TestReadsDoNotFilterOldOrIneligibleRows(t *testing.T) {
	db, rail := newDB(t)
	tk := seedTicketInStatus(t, db, ticket.StatusDraft)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: tk.RecordId, Title: "t", Home: "h", Description: "d", EditedAt: 1,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusReady, ""); err != nil {
		t.Fatalf("transition to ready: %v", err)
	}
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, ""); err != nil {
		t.Fatalf("transition to followed: %v", err)
	}
	got, err := GetTicketEdit(rail, db, tk.RecordId)
	if err != nil || got == nil || got.RecordId != recordId {
		t.Fatalf("read-only ticket edit = %+v, %v; want stored row", got, err)
	}
	if _, err := ticket.Delete(rail, db, tk.RecordId); err != nil {
		t.Fatalf("delete ticket: %v", err)
	}
	got, err = GetTicketEdit(rail, db, tk.RecordId)
	if err != nil || got == nil || got.RecordId != recordId {
		t.Fatalf("deleted ticket edit = %+v, %v; want stored row", got, err)
	}
}

func TestAutoMigrateBackfillsLegacyRecurrenceEditPayloads(t *testing.T) {
	db, rail := newDB(t)
	weeklyStart := time.Date(2026, time.January, 5, 9, 30, 0, 0, time.Local)
	weeklyEnd := time.Date(2026, time.January, 5, 10, 45, 0, 0, time.Local)
	monthlyStart := time.Date(2026, time.January, 31, 14, 0, 0, 0, time.Local)
	monthlyEnd := time.Date(2026, time.January, 31, 15, 15, 0, 0, time.Local)
	dailyStart := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
	dailyEnd := time.Date(2026, time.January, 1, 1, 0, 0, 0, time.Local)
	overnightStart := time.Date(2026, time.January, 5, 23, 0, 0, 0, time.Local)
	overnightEnd := time.Date(2026, time.January, 6, 1, 0, 0, 0, time.Local)

	const weeklyId = "20123456789ABCDEFGHJKMNPQR0"
	const monthlyId = "20123456789ABCDEFGHJKMNPQR1"
	const dailyId = "20123456789ABCDEFGHJKMNPQR2"
	const overnightId = "20123456789ABCDEFGHJKMNPQR3"
	const currentId = "20123456789ABCDEFGHJKMNPQR4"
	const nonRecurringId = "20123456789ABCDEFGHJKMNPQR5"
	const ticketForWeekly = "20123456789ABCDEFGHJKMNPQR7"
	const ticketForDaily = "20123456789ABCDEFGHJKMNPQR8"
	const ticketForCurrent = "20123456789ABCDEFGHJKMNPQR9"

	weeklyPayload := fmt.Sprintf(`{"title":"Legacy weekly","home":"ticketbox","description":"keep weekly","prioritized":true,"imageIds":["imgA","imgB"],"recurrence":"weekly","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, weeklyStart.UnixMilli(), weeklyEnd.UnixMilli())
	monthlyPayload := fmt.Sprintf(`{"title":"Legacy monthly","home":"ticketbox","description":"keep monthly","status":"draft","imageIds":[],"followUpOf":%q,"recurrence":"monthly","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, ticketForWeekly, monthlyStart.UnixMilli(), monthlyEnd.UnixMilli())
	dailyPayload := fmt.Sprintf(`{"title":"Legacy daily","home":"ticketbox","description":"keep daily","prioritized":false,"imageIds":[],"recurrence":"daily","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, dailyStart.UnixMilli(), dailyEnd.UnixMilli())
	overnightPayload := fmt.Sprintf(`{"title":"Overnight","home":"ticketbox","description":"keep overnight","prioritized":false,"imageIds":[],"recurrence":"daily","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, overnightStart.UnixMilli(), overnightEnd.UnixMilli())
	currentPayload := `{"title":"Current","home":"ticketbox","description":"keep current","prioritized":false,"imageIds":[],"recurrence":"daily","recurrenceWeekday":0,"recurrenceMonthDay":0,"recurrenceStartTime":"09:00","recurrenceEndTime":"10:00"}`
	nonRecurringPayload := `{"title":"Ordinary","home":"ticketbox","description":"keep ordinary","prioritized":false,"imageIds":[],"recurrence":"","recurrenceWindowStart":0,"recurrenceWindowEnd":0}`

	insertTicketEdit := func(recordId, ticketId, payload string, editedAt int64) {
		t.Helper()
		if err := db.Exec("INSERT INTO "+TableTicketEdit+" (record_id, ticket_record_id, payload, edited_at) VALUES (?, ?, ?, ?)", recordId, ticketId, payload, editedAt).Error; err != nil {
			t.Fatalf("insert ticket edit %s: %v", recordId, err)
		}
	}
	insertNewTicketEdit := func(recordId, payload string, editedAt int64) {
		t.Helper()
		if err := db.Exec("INSERT INTO "+TableNewTicketEdit+" (record_id, payload, edited_at) VALUES (?, ?, ?)", recordId, payload, editedAt).Error; err != nil {
			t.Fatalf("insert new ticket edit %s: %v", recordId, err)
		}
	}
	readPayload := func(table, recordId string) string {
		t.Helper()
		var row editPayloadRow
		if err := db.Table(table).Select("payload").Where("record_id = ?", recordId).Scan(&row).Error; err != nil {
			t.Fatalf("read %s %s payload: %v", table, recordId, err)
		}
		return row.Payload
	}
	payloadFields := func(table, recordId string) map[string]any {
		t.Helper()
		var fields map[string]any
		if err := json.Unmarshal([]byte(readPayload(table, recordId)), &fields); err != nil {
			t.Fatalf("decode %s %s payload: %v", table, recordId, err)
		}
		return fields
	}
	assertNoLegacyWindowFields := func(name string, fields map[string]any) {
		t.Helper()
		for _, key := range []string{"recurrenceWindowStart", "recurrenceWindowEnd"} {
			if _, ok := fields[key]; ok {
				t.Fatalf("%s payload still has %s: %+v", name, key, fields)
			}
		}
	}

	insertTicketEdit(weeklyId, ticketForWeekly, weeklyPayload, 111)
	insertNewTicketEdit(monthlyId, monthlyPayload, 222)
	insertTicketEdit(dailyId, ticketForDaily, dailyPayload, 333)
	insertNewTicketEdit(overnightId, overnightPayload, 444)
	insertTicketEdit(currentId, ticketForCurrent, currentPayload, 555)
	insertNewTicketEdit(nonRecurringId, nonRecurringPayload, 666)

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("first AutoMigrate: %v", err)
	}

	weekly := payloadFields(TableTicketEdit, weeklyId)
	assertNoLegacyWindowFields("weekly", weekly)
	if weekly["recurrence"] != "weekly" || weekly["recurrenceWeekday"] != float64(1) || weekly["recurrenceMonthDay"] != float64(0) ||
		weekly["recurrenceStartTime"] != "09:30" || weekly["recurrenceEndTime"] != "10:45" {
		t.Fatalf("weekly schedule = %+v, want weekday 1 month day 0 09:30-10:45", weekly)
	}
	if weekly["title"] != "Legacy weekly" || weekly["home"] != "ticketbox" || weekly["description"] != "keep weekly" || weekly["prioritized"] != true {
		t.Fatalf("weekly unrelated fields = %+v", weekly)
	}
	weeklyImages, ok := weekly["imageIds"].([]any)
	if !ok || len(weeklyImages) != 2 || weeklyImages[0] != "imgA" || weeklyImages[1] != "imgB" {
		t.Fatalf("weekly imageIds = %#v, want [imgA imgB]", weekly["imageIds"])
	}
	var weeklyRow ticketEdit
	if err := db.Table(TableTicketEdit).Where("record_id = ?", weeklyId).Scan(&weeklyRow).Error; err != nil {
		t.Fatalf("read weekly row: %v", err)
	}
	if weeklyRow.EditedAt != 111 || weeklyRow.TicketRecordId != ticketForWeekly {
		t.Fatalf("weekly row = %+v, want edited_at 111 and ticket %s", weeklyRow, ticketForWeekly)
	}
	weeklyEntry, err := GetTicketEdit(rail, db, ticketForWeekly)
	if err != nil || weeklyEntry == nil {
		t.Fatalf("weekly entry = %+v, %v", weeklyEntry, err)
	}
	if weeklyEntry.Recurrence != "weekly" || weeklyEntry.RecurrenceWeekday != 1 || weeklyEntry.RecurrenceMonthDay != 0 ||
		weeklyEntry.RecurrenceStartTime != "09:30" || weeklyEntry.RecurrenceEndTime != "10:45" {
		t.Fatalf("weekly entry schedule = %+v, want weekly weekday 1 09:30-10:45", weeklyEntry)
	}

	monthly := payloadFields(TableNewTicketEdit, monthlyId)
	assertNoLegacyWindowFields("monthly", monthly)
	if monthly["recurrence"] != "monthly" || monthly["recurrenceWeekday"] != float64(0) || monthly["recurrenceMonthDay"] != float64(31) ||
		monthly["recurrenceStartTime"] != "14:00" || monthly["recurrenceEndTime"] != "15:15" {
		t.Fatalf("monthly schedule = %+v, want weekday 0 month day 31 14:00-15:15", monthly)
	}
	if monthly["title"] != "Legacy monthly" || monthly["description"] != "keep monthly" || monthly["status"] != "draft" || monthly["followUpOf"] != ticketForWeekly {
		t.Fatalf("monthly unrelated fields = %+v", monthly)
	}
	newEdits, err := ListNewTicketEdits(rail, db)
	if err != nil {
		t.Fatalf("ListNewTicketEdits: %v", err)
	}
	var monthlyEntry *NewTicketEditEntry
	for i := range newEdits {
		if newEdits[i].RecordId == monthlyId {
			monthlyEntry = &newEdits[i]
		}
	}
	if monthlyEntry == nil || monthlyEntry.Recurrence != "monthly" || monthlyEntry.RecurrenceMonthDay != 31 ||
		monthlyEntry.RecurrenceStartTime != "14:00" || monthlyEntry.RecurrenceEndTime != "15:15" {
		t.Fatalf("monthly entry = %+v, want monthly 31 14:00-15:15", monthlyEntry)
	}

	daily := payloadFields(TableTicketEdit, dailyId)
	assertNoLegacyWindowFields("daily", daily)
	if daily["recurrence"] != "daily" || daily["recurrenceWeekday"] != float64(0) || daily["recurrenceMonthDay"] != float64(0) ||
		daily["recurrenceStartTime"] != "00:00" || daily["recurrenceEndTime"] != "01:00" {
		t.Fatalf("daily schedule = %+v, want weekday 0 month day 0 00:00-01:00", daily)
	}
	if daily["title"] != "Legacy daily" || daily["description"] != "keep daily" || daily["prioritized"] != false {
		t.Fatalf("daily unrelated fields = %+v", daily)
	}

	if got := readPayload(TableNewTicketEdit, overnightId); got != overnightPayload {
		t.Fatalf("overnight payload = %s, want untouched %s", got, overnightPayload)
	}
	if got := readPayload(TableTicketEdit, currentId); got != currentPayload {
		t.Fatalf("current payload = %s, want untouched %s", got, currentPayload)
	}
	if got := readPayload(TableNewTicketEdit, nonRecurringId); got != nonRecurringPayload {
		t.Fatalf("non-recurring payload = %s, want untouched %s", got, nonRecurringPayload)
	}
	current := payloadFields(TableTicketEdit, currentId)
	assertNoLegacyWindowFields("current", current)

	migratedPayloads := map[string]string{
		TableTicketEdit + "/" + weeklyId:          readPayload(TableTicketEdit, weeklyId),
		TableNewTicketEdit + "/" + monthlyId:      readPayload(TableNewTicketEdit, monthlyId),
		TableTicketEdit + "/" + dailyId:           readPayload(TableTicketEdit, dailyId),
		TableNewTicketEdit + "/" + overnightId:    readPayload(TableNewTicketEdit, overnightId),
		TableTicketEdit + "/" + currentId:         readPayload(TableTicketEdit, currentId),
		TableNewTicketEdit + "/" + nonRecurringId: readPayload(TableNewTicketEdit, nonRecurringId),
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatalf("second AutoMigrate: %v", err)
	}
	for key, want := range migratedPayloads {
		parts := strings.SplitN(key, "/", 2)
		if got := readPayload(parts[0], parts[1]); got != want {
			t.Fatalf("second AutoMigrate changed %s payload = %s, want %s", key, got, want)
		}
	}
}

func TestSweepDeletesOldAndIneligibleTicketEdits(t *testing.T) {
	db, rail := newDB(t)
	now := int64(2_000_000_000_000)
	old := now - 7*24*60*60*1000 - 1

	save := func(tk ticket.Entry, recordId string, editedAt int64) {
		t.Helper()
		if _, err := SaveTicketEdit(rail, db, TicketEditParam{
			RecordId: recordId, TicketId: tk.RecordId, Title: "t", Home: "h", Description: "d", EditedAt: editedAt,
		}); err != nil {
			t.Fatalf("save %s: %v", recordId, err)
		}
	}
	assertPresent := func(ticketId string, want bool) {
		t.Helper()
		got, err := GetTicketEdit(rail, db, ticketId)
		if err != nil {
			t.Fatalf("get %s: %v", ticketId, err)
		}
		if (got != nil) != want {
			t.Fatalf("ticket %s edit present = %v, want %v", ticketId, got != nil, want)
		}
	}

	keepRecentDraft := seedTicketInStatus(t, db, ticket.StatusDraft)
	keepRecentReady := seedTicketInStatus(t, db, ticket.StatusReady)
	keepExactCutoff := seedTicketInStatus(t, db, ticket.StatusDraft)
	oldDraft := seedTicketInStatus(t, db, ticket.StatusDraft)
	oldReady := seedTicketInStatus(t, db, ticket.StatusReady)
	saveThenChangeStatus := func(status, recordId string, editedAt int64) ticket.Entry {
		t.Helper()
		tk := seedTicketInStatus(t, db, ticket.StatusDraft)
		save(tk, recordId, editedAt)
		if err := db.Model(&ticket.Ticket{}).Where("record_id = ?", tk.RecordId).Update("status", status).Error; err != nil {
			t.Fatalf("mark ticket %s: %v", status, err)
		}
		return tk
	}
	followed := saveThenChangeStatus(ticket.StatusFollowed, "20123456789ABCDEFGHJKMNPQR5", now-1000)
	done := saveThenChangeStatus(ticket.StatusDone, "20123456789ABCDEFGHJKMNPQR6", now-1000)
	closed := saveThenChangeStatus(ticket.StatusClosed, "20123456789ABCDEFGHJKMNPQR7", now-1000)
	deleted := seedTicketInStatus(t, db, ticket.StatusDraft)
	save(deleted, "20123456789ABCDEFGHJKMNPQR8", now-1000)
	if _, err := ticket.Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("delete ticket: %v", err)
	}
	missing := seedTicketInStatus(t, db, ticket.StatusDraft)
	save(missing, "20123456789ABCDEFGHJKMNPQR9", now-1000)

	save(keepRecentDraft, "20123456789ABCDEFGHJKMNPQR0", now-1000)
	save(keepRecentReady, "20123456789ABCDEFGHJKMNPQR1", now-2000)
	save(keepExactCutoff, "20123456789ABCDEFGHJKMNPQR2", now-7*24*60*60*1000)
	save(oldDraft, "20123456789ABCDEFGHJKMNPQR3", old)
	save(oldReady, "20123456789ABCDEFGHJKMNPQR4", old)

	if err := db.Exec("DELETE FROM "+ticket.TableTicket+" WHERE record_id = ?", missing.RecordId).Error; err != nil {
		t.Fatalf("remove ticket row: %v", err)
	}

	if err := Sweep(rail, db, now); err != nil {
		t.Fatalf("Sweep: %v", err)
	}

	assertPresent(keepRecentDraft.RecordId, true)
	assertPresent(keepRecentReady.RecordId, true)
	assertPresent(keepExactCutoff.RecordId, true)
	assertPresent(oldDraft.RecordId, false)
	assertPresent(oldReady.RecordId, false)
	assertPresent(followed.RecordId, false)
	assertPresent(done.RecordId, false)
	assertPresent(closed.RecordId, false)
	assertPresent(deleted.RecordId, false)
	assertPresent(missing.RecordId, false)
}
