// Seam: Home Option domain service — create, list/search/paging, update and delete against a real
// temporary SQLite database.
package homeoption_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func errorCode(err error) string {
	var me *errs.MisoErr
	if errors.As(err, &me) {
		return me.Code()
	}
	return ""
}

func newDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := sqlite.NewConn(filepath.Join(t.TempDir(), "ticketbox.db"), false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := ticket.AutoMigrate(db); err != nil {
		t.Fatalf("migrate ticket: %v", err)
	}
	if err := homeoption.AutoMigrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestFreshTableStartsEmptyAndUsesListDefaults(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Page != 1 || res.Size != homeoption.DefaultSize {
		t.Fatalf("defaults = page %d size %d, want 1/%d", res.Page, res.Size, homeoption.DefaultSize)
	}
	if res.Total != 0 {
		t.Fatalf("total = %d, want 0", res.Total)
	}
	if res.HomeOptions == nil || len(res.HomeOptions) != 0 {
		t.Fatalf("homeOptions = %#v, want empty non-nil slice", res.HomeOptions)
	}
}

func TestAutoMigrateDoesNotSeedFromExistingTickets(t *testing.T) {
	db, err := sqlite.NewConn(filepath.Join(t.TempDir(), "ticketbox.db"), false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := ticket.AutoMigrate(db); err != nil {
		t.Fatalf("migrate ticket: %v", err)
	}
	rail := miso.EmptyRail()
	if err := db.Create(&ticket.Ticket{
		RecordId: idutil.New(), Title: "Existing", Home: "ticketbox", Description: "d", Status: ticket.StatusDraft,
	}).Error; err != nil {
		t.Fatalf("seed existing ticket: %v", err)
	}
	if err := homeoption.AutoMigrate(db); err != nil {
		t.Fatalf("migrate homeoption: %v", err)
	}
	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 0 || len(res.HomeOptions) != 0 {
		t.Fatalf("home options = %+v, want none seeded from existing tickets", res.HomeOptions)
	}
}

func TestCreateTrimsPreservesCasingAndGivesUniqueIds(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	first, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "  TICKETBOX  ", AbsolutePath: "/work/ticketbox"})
	if err != nil {
		t.Fatalf("Create first: %v", err)
	}
	if first.RecordId == "" || len(first.RecordId) != 27 {
		t.Fatalf("id = %q, want 27 characters", first.RecordId)
	}
	if first.Name != "TICKETBOX" {
		t.Fatalf("name = %q, want trimmed %q", first.Name, "TICKETBOX")
	}
	if first.CreatedAt.IsZero() || first.UpdatedAt.IsZero() {
		t.Fatalf("timestamps not set: createdAt=%v updatedAt=%v", first.CreatedAt, first.UpdatedAt)
	}

	second, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "portal", AbsolutePath: "/work/portal"})
	if err != nil {
		t.Fatalf("Create second: %v", err)
	}
	if second.RecordId == first.RecordId {
		t.Fatalf("both creates returned id %q, want distinct ids", first.RecordId)
	}
}

func TestCreateRejectsBlankAndOverlongNames(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	for _, name := range []string{"", "   ", "\t\n"} {
		if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: name, AbsolutePath: "/work/blank"}); errorCode(err) != homeoption.ErrCodeValidationFailed {
			t.Fatalf("Create %q err = %v (code %q), want %q", name, err, errorCode(err), homeoption.ErrCodeValidationFailed)
		}
	}

	atLimit := strings.Repeat("x", homeoption.MaxNameLen)
	if utf8.RuneCountInString(atLimit) != homeoption.MaxNameLen {
		t.Fatal("test fixture length mismatch")
	}
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: atLimit, AbsolutePath: "/work/at-limit"}); err != nil {
		t.Fatalf("Create at %d characters: %v", homeoption.MaxNameLen, err)
	}
	tooLong := strings.Repeat("x", homeoption.MaxNameLen+1)
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: tooLong, AbsolutePath: "/work/too-long"}); errorCode(err) != homeoption.ErrCodeValidationFailed {
		t.Fatalf("long name err = %v (code %q), want %q", err, errorCode(err), homeoption.ErrCodeValidationFailed)
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 {
		t.Fatalf("total = %d, want only the at-limit row stored", res.Total)
	}
}

func TestCreateRejectsDuplicateActiveNameIgnoringCaseAndWhitespace(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "ticketbox", AbsolutePath: "/work/ticketbox"}); err != nil {
		t.Fatalf("Create ticketbox: %v", err)
	}
	for _, name := range []string{"ticketbox", "TICKETBOX", "  Ticketbox  "} {
		if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: name, AbsolutePath: "/work/duplicate"}); errorCode(err) != homeoption.ErrCodeValidationFailed {
			t.Fatalf("Create duplicate %q err = %v (code %q), want %q", name, err, errorCode(err), homeoption.ErrCodeValidationFailed)
		}
	}
}

func TestCreateRejectsDuplicateActiveNameIgnoringUnicodeCase(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "Ärger", AbsolutePath: "/work/ärger"}); err != nil {
		t.Fatalf("Create Ärger: %v", err)
	}
	for _, name := range []string{"ärger", "ÄRGER", "  äRger  "} {
		if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: name, AbsolutePath: "/work/duplicate"}); errorCode(err) != homeoption.ErrCodeValidationFailed {
			t.Fatalf("Create duplicate %q err = %v (code %q), want %q", name, err, errorCode(err), homeoption.ErrCodeValidationFailed)
		}
	}
}

func createOptions(t *testing.T, db *gorm.DB, names ...string) []homeoption.Entry {
	t.Helper()
	rail := miso.EmptyRail()
	entries := make([]homeoption.Entry, 0, len(names))
	for _, name := range names {
		entry, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: name, AbsolutePath: "/work/" + name})
		if err != nil {
			t.Fatalf("Create %q: %v", name, err)
		}
		entries = append(entries, entry)
	}
	return entries
}

func TestListOrdersNewestFirstAndPages(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	entries := createOptions(t, db, "one", "two", "three", "four", "five")

	res, err := homeoption.List(rail, db, homeoption.ListParam{Page: 1, Size: 2})
	if err != nil {
		t.Fatalf("List page 1: %v", err)
	}
	if res.Total != 5 || len(res.HomeOptions) != 2 {
		t.Fatalf("page 1 = %d rows, total %d, want 2 of 5", len(res.HomeOptions), res.Total)
	}
	wantFirst := []string{entries[4].RecordId, entries[3].RecordId}
	for i, id := range wantFirst {
		if res.HomeOptions[i].RecordId != id {
			t.Fatalf("page 1 entry[%d] = %q, want %q", i, res.HomeOptions[i].RecordId, id)
		}
	}

	last, err := homeoption.List(rail, db, homeoption.ListParam{Page: 3, Size: 2})
	if err != nil {
		t.Fatalf("List page 3: %v", err)
	}
	if last.Total != 5 || len(last.HomeOptions) != 1 || last.HomeOptions[0].RecordId != entries[0].RecordId {
		t.Fatalf("page 3 = %+v, total %d, want oldest entry %q", last.HomeOptions, last.Total, entries[0].RecordId)
	}

	beyond, err := homeoption.List(rail, db, homeoption.ListParam{Page: 4, Size: 2})
	if err != nil {
		t.Fatalf("List page 4: %v", err)
	}
	if len(beyond.HomeOptions) != 0 || beyond.Total != 5 || beyond.HomeOptions == nil {
		t.Fatalf("page 4 = %#v, total %d, want empty non-nil page with total 5", beyond.HomeOptions, beyond.Total)
	}
}

func TestListOrdersEqualTimestampsByRecordIdDescending(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	entries := createOptions(t, db, "alpha", "beta", "gamma")
	if err := db.Exec("UPDATE "+homeoption.TableHomeOption+" SET updated_at = ?", entries[0].UpdatedAt).Error; err != nil {
		t.Fatalf("equalize updated_at: %v", err)
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(res.HomeOptions) != 3 {
		t.Fatalf("entries = %d, want 3", len(res.HomeOptions))
	}
	if res.HomeOptions[0].RecordId < res.HomeOptions[1].RecordId ||
		res.HomeOptions[1].RecordId < res.HomeOptions[2].RecordId {
		t.Fatalf("ids = [%q %q %q], want descending record_id on equal updated_at",
			res.HomeOptions[0].RecordId, res.HomeOptions[1].RecordId, res.HomeOptions[2].RecordId)
	}
}

func TestListSearchesCaseInsensitiveLiteralSubstrings(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	entries := createOptions(t, db, "Save 100% now", "Save 1000 now", "under_score", "underXscore", `back\slash`, "backslash")

	cases := []struct {
		name    string
		keyword string
		want    []homeoption.Entry
	}{
		{"case-insensitive substring", "  SAVE 1000  ", []homeoption.Entry{entries[1]}},
		{"percent literal", "100%", []homeoption.Entry{entries[0]}},
		{"underscore literal", "under_score", []homeoption.Entry{entries[2]}},
		{"backslash literal", `back\slash`, []homeoption.Entry{entries[4]}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := homeoption.List(rail, db, homeoption.ListParam{Keyword: c.keyword})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if res.Total != int64(len(c.want)) || len(res.HomeOptions) != len(c.want) {
				t.Fatalf("search %q = %d rows, total %d, want %d", c.keyword, len(res.HomeOptions), res.Total, len(c.want))
			}
			for i, want := range c.want {
				if res.HomeOptions[i].RecordId != want.RecordId {
					t.Fatalf("entry[%d] = %+v, want %q", i, res.HomeOptions[i], want.RecordId)
				}
			}
		})
	}
}

func TestListSearchesUnicodeCaseInsensitively(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	entries := createOptions(t, db, "Ärger", "Übung")

	cases := []struct {
		keyword string
		want    homeoption.Entry
	}{
		{"ärger", entries[0]},
		{"ÄRGER", entries[0]},
		{"übung", entries[1]},
		{"ÜBUNG", entries[1]},
	}
	for _, c := range cases {
		t.Run(c.keyword, func(t *testing.T) {
			res, err := homeoption.List(rail, db, homeoption.ListParam{Keyword: c.keyword})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if res.Total != 1 || len(res.HomeOptions) != 1 || res.HomeOptions[0].RecordId != c.want.RecordId {
				t.Fatalf("search %q = %+v, total %d, want %q", c.keyword, res.HomeOptions, res.Total, c.want.RecordId)
			}
		})
	}
}

func TestListRejectsInvalidPagingAndAcceptsMaxSize(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	if _, err := homeoption.List(rail, db, homeoption.ListParam{Page: 1, Size: homeoption.MaxSize}); err != nil {
		t.Fatalf("List at max size: %v", err)
	}
	for _, p := range []homeoption.ListParam{{Page: -1}, {Size: -1}, {Page: 1, Size: homeoption.MaxSize + 1}} {
		if _, err := homeoption.List(rail, db, p); errorCode(err) != homeoption.ErrCodeValidationFailed {
			t.Fatalf("List %+v err = %v (code %q), want %q", p, err, errorCode(err), homeoption.ErrCodeValidationFailed)
		}
	}
}

func TestUpdateRenamesActiveOptionAndAllowsOwnCaseChange(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	created := createOptions(t, db, "ticketbox")[0]
	time.Sleep(10 * time.Millisecond)

	updated, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: created.RecordId, Name: "  Portal  ", AbsolutePath: "/work/ticketbox"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.RecordId != created.RecordId || updated.Name != "Portal" {
		t.Fatalf("updated = %+v, want id %q named Portal", updated, created.RecordId)
	}
	if updated.CreatedAt.Compare(created.CreatedAt) != 0 {
		t.Fatalf("createdAt = %v, want unchanged %v", updated.CreatedAt, created.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("updatedAt = %v, want after %v", updated.UpdatedAt, created.UpdatedAt)
	}

	sameCase, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: created.RecordId, Name: "PORTAL", AbsolutePath: "/work/ticketbox"})
	if err != nil {
		t.Fatalf("Update own case: %v", err)
	}
	if sameCase.Name != "PORTAL" {
		t.Fatalf("name = %q, want %q", sameCase.Name, "PORTAL")
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 || len(res.HomeOptions) != 1 || res.HomeOptions[0].Name != "PORTAL" {
		t.Fatalf("list = %+v, want only PORTAL", res.HomeOptions)
	}
}

func TestUpdateReplacesFieldsAndRequiresAbsolutePath(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	created, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name:         "ticketbox",
		AbsolutePath: "  /Users/me/ticketbox  ",
		ExtraPrompt:  "  Load skill\nFollow steps  ",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.AbsolutePath != "/Users/me/ticketbox" || created.ExtraPrompt != "Load skill\nFollow steps" {
		t.Fatalf("created fields = %q / %q, want trimmed with newline", created.AbsolutePath, created.ExtraPrompt)
	}

	updated, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId:     created.RecordId,
		Name:         "ticketbox",
		AbsolutePath: "  /new/path  ",
		ExtraPrompt:  "  prompt A\nprompt B  ",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.AbsolutePath != "/new/path" || updated.ExtraPrompt != "prompt A\nprompt B" {
		t.Fatalf("updated fields = %q / %q, want trimmed values with newline", updated.AbsolutePath, updated.ExtraPrompt)
	}

	clearedPrompt, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: created.RecordId, Name: "ticketbox", AbsolutePath: "/only"})
	if err != nil {
		t.Fatalf("Update without extraPrompt: %v", err)
	}
	if clearedPrompt.AbsolutePath != "/only" || clearedPrompt.ExtraPrompt != "" {
		t.Fatalf("cleared prompt fields = %q / %q, want /only and empty", clearedPrompt.AbsolutePath, clearedPrompt.ExtraPrompt)
	}

	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: created.RecordId, Name: "ticketbox"}); errorCode(err) != homeoption.ErrCodeValidationFailed {
		t.Fatalf("Update without absolutePath err = %v (code %q), want %q", err, errorCode(err), homeoption.ErrCodeValidationFailed)
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 || res.HomeOptions[0].AbsolutePath != "/only" || res.HomeOptions[0].ExtraPrompt != "" {
		t.Fatalf("list after rejected update = %+v, want /only and empty prompt unchanged", res.HomeOptions)
	}
}

func TestUpdateRejectsInvalidNamesDuplicatesAndMissingIds(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	entries := createOptions(t, db, "ticketbox", "portal")
	tooLong := strings.Repeat("x", homeoption.MaxNameLen+1)

	cases := []struct {
		name string
		p    homeoption.UpdateParam
		code string
	}{
		{"blank name", homeoption.UpdateParam{RecordId: entries[0].RecordId, Name: "   ", AbsolutePath: "/work/valid"}, homeoption.ErrCodeValidationFailed},
		{"long name", homeoption.UpdateParam{RecordId: entries[0].RecordId, Name: tooLong, AbsolutePath: "/work/valid"}, homeoption.ErrCodeValidationFailed},
		{"duplicate name", homeoption.UpdateParam{RecordId: entries[0].RecordId, Name: "  PORTAL  ", AbsolutePath: "/work/valid"}, homeoption.ErrCodeValidationFailed},
		{"unknown id", homeoption.UpdateParam{RecordId: "nosuchid", Name: "valid", AbsolutePath: "/work/valid"}, homeoption.ErrCodeHomeOptionNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := homeoption.Update(rail, db, c.p)
			if errorCode(err) != c.code {
				t.Fatalf("Update %+v err = %v (code %q), want %q", c.p, err, errorCode(err), c.code)
			}
		})
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 2 {
		t.Fatalf("list total = %d, want unchanged 2", res.Total)
	}
}

func TestUpdateRejectsDuplicateNameIgnoringUnicodeCase(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	entries := createOptions(t, db, "Ärger", "portal")

	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: entries[1].RecordId, Name: "ärger", AbsolutePath: "/work/valid"}); errorCode(err) != homeoption.ErrCodeValidationFailed {
		t.Fatalf("Update duplicate err = %v (code %q), want %q", err, errorCode(err), homeoption.ErrCodeValidationFailed)
	}
	ownCase, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: entries[0].RecordId, Name: "ärger", AbsolutePath: "/work/ärger"})
	if err != nil {
		t.Fatalf("Update own unicode case: %v", err)
	}
	if ownCase.Name != "ärger" {
		t.Fatalf("name = %q, want %q", ownCase.Name, "ärger")
	}
}

func TestDeleteHidesOptionIsIdempotentAndAllowsReAddWithNewId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	entries := createOptions(t, db, "ticketbox", "portal")

	deleted, err := homeoption.Delete(rail, db, entries[0].RecordId)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if deleted.RecordId != entries[0].RecordId || deleted.Name != "ticketbox" {
		t.Fatalf("deleted entry = %+v, want original id/name", deleted)
	}
	again, err := homeoption.Delete(rail, db, entries[0].RecordId)
	if err != nil {
		t.Fatalf("Delete again: %v", err)
	}
	if again.RecordId != deleted.RecordId || again.UpdatedAt.Compare(deleted.UpdatedAt) != 0 {
		t.Fatalf("second delete = %+v, want idempotent no-op of %+v", again, deleted)
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 || len(res.HomeOptions) != 1 || res.HomeOptions[0].RecordId != entries[1].RecordId {
		t.Fatalf("list = %+v, want only portal", res.HomeOptions)
	}
	search, err := homeoption.List(rail, db, homeoption.ListParam{Keyword: "ticketbox"})
	if err != nil {
		t.Fatalf("List search: %v", err)
	}
	if search.Total != 0 {
		t.Fatalf("search ticketbox = %d, want deleted hidden", search.Total)
	}
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: entries[0].RecordId, Name: "renamed", AbsolutePath: "/work/renamed"}); errorCode(err) != homeoption.ErrCodeHomeOptionNotFound {
		t.Fatalf("Update deleted err = %v (code %q), want %q", err, errorCode(err), homeoption.ErrCodeHomeOptionNotFound)
	}

	reAdded, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "TICKETBOX", AbsolutePath: "/work/ticketbox"})
	if err != nil {
		t.Fatalf("re-add deleted name: %v", err)
	}
	if reAdded.RecordId == entries[0].RecordId {
		t.Fatalf("re-added id = %q, want a new id", reAdded.RecordId)
	}
	if reAdded.Name != "TICKETBOX" {
		t.Fatalf("re-added name = %q, want %q", reAdded.Name, "TICKETBOX")
	}
	res, err = homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List after re-add: %v", err)
	}
	if res.Total != 2 || res.HomeOptions[0].RecordId != reAdded.RecordId {
		t.Fatalf("list after re-add = %+v, want new TICKETBOX newest first plus portal", res.HomeOptions)
	}
}

func TestFindActiveByNameMatchesActiveOptionIgnoringCaseAndWhitespace(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	created, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name:         "Ärger",
		AbsolutePath: "/work/ärger",
		ExtraPrompt:  "load skill",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	for _, name := range []string{"Ärger", "ärger", "ÄRGER", "  äRGER  "} {
		t.Run(name, func(t *testing.T) {
			got, found, err := homeoption.FindActiveByName(rail, db, name)
			if err != nil {
				t.Fatalf("FindActiveByName: %v", err)
			}
			if !found {
				t.Fatalf("FindActiveByName(%q) found = false, want active option", name)
			}
			if got.RecordId != created.RecordId || got.Name != created.Name ||
				got.AbsolutePath != created.AbsolutePath || got.ExtraPrompt != created.ExtraPrompt {
				t.Fatalf("FindActiveByName(%q) = %+v, want %+v", name, got, created)
			}
		})
	}

	missing, found, err := homeoption.FindActiveByName(rail, db, "nowhere")
	if err != nil {
		t.Fatalf("FindActiveByName missing: %v", err)
	}
	if found || missing.RecordId != "" {
		t.Fatalf("FindActiveByName missing = %+v found %v, want not found cleanly", missing, found)
	}

	if _, err := homeoption.Delete(rail, db, created.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	deleted, found, err := homeoption.FindActiveByName(rail, db, "ärger")
	if err != nil {
		t.Fatalf("FindActiveByName deleted: %v", err)
	}
	if found || deleted.RecordId != "" {
		t.Fatalf("FindActiveByName deleted = %+v found %v, want deleted excluded", deleted, found)
	}
}

func TestFindActiveByExactNameMatchesStoredNameExactlyIgnoringSurroundingWhitespace(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	created, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "TicketBox", AbsolutePath: "/work/ticketbox"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	for _, name := range []string{"TicketBox", "  TicketBox  "} {
		got, found, err := homeoption.FindActiveByExactName(rail, db, name)
		if err != nil {
			t.Fatalf("FindActiveByExactName(%q): %v", name, err)
		}
		if !found || got.RecordId != created.RecordId || got.Name != created.Name {
			t.Fatalf("FindActiveByExactName(%q) = %+v found %v, want %+v", name, got, found, created)
		}
	}

	for _, name := range []string{"ticketbox", "TICKETBOX", "missing"} {
		got, found, err := homeoption.FindActiveByExactName(rail, db, name)
		if err != nil {
			t.Fatalf("FindActiveByExactName(%q): %v", name, err)
		}
		if found || got.RecordId != "" {
			t.Fatalf("FindActiveByExactName(%q) = %+v found %v, want not found", name, got, found)
		}
	}

	if _, err := homeoption.Delete(rail, db, created.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	deleted, found, err := homeoption.FindActiveByExactName(rail, db, "TicketBox")
	if err != nil {
		t.Fatalf("FindActiveByExactName deleted: %v", err)
	}
	if found || deleted.RecordId != "" {
		t.Fatalf("FindActiveByExactName deleted = %+v found %v, want deleted excluded", deleted, found)
	}
}

func TestFindActiveByAbsolutePathMatchesCleanedStoredPaths(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	created, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "Trailing", AbsolutePath: "/work/app/"})
	if err != nil {
		t.Fatalf("Create trailing: %v", err)
	}
	clean, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "Clean", AbsolutePath: "/work/clean"})
	if err != nil {
		t.Fatalf("Create clean: %v", err)
	}

	for _, c := range []struct {
		name string
		path string
		want homeoption.Entry
	}{
		{"stored trailing slash", "/work/app", created},
		{"query trailing slash", "/work/clean/", clean},
		{"query redundant segments", "/work/./clean", clean},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, found, err := homeoption.FindActiveByAbsolutePath(rail, db, c.path)
			if err != nil {
				t.Fatalf("FindActiveByAbsolutePath(%q): %v", c.path, err)
			}
			if !found || got.RecordId != c.want.RecordId {
				t.Fatalf("FindActiveByAbsolutePath(%q) = %+v found %v, want %q", c.path, got, found, c.want.RecordId)
			}
		})
	}
	for _, path := range []string{"", "   ", "/work/missing"} {
		got, found, err := homeoption.FindActiveByAbsolutePath(rail, db, path)
		if err != nil {
			t.Fatalf("FindActiveByAbsolutePath(%q): %v", path, err)
		}
		if found || got.RecordId != "" {
			t.Fatalf("FindActiveByAbsolutePath(%q) = %+v found %v, want not found", path, got, found)
		}
	}
	if _, err := homeoption.Delete(rail, db, created.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got, found, err := homeoption.FindActiveByAbsolutePath(rail, db, "/work/app")
	if err != nil {
		t.Fatalf("FindActiveByAbsolutePath deleted: %v", err)
	}
	if found || got.RecordId != "" {
		t.Fatalf("FindActiveByAbsolutePath deleted = %+v found %v, want not found", got, found)
	}
}

func TestDeleteRejectsUnknownId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	if _, err := homeoption.Delete(rail, db, "nosuchid"); errorCode(err) != homeoption.ErrCodeHomeOptionNotFound {
		t.Fatalf("Delete unknown err = %v (code %q), want %q", err, errorCode(err), homeoption.ErrCodeHomeOptionNotFound)
	}
}

func TestRenameAndDeleteLeaveTicketsUnchanged(t *testing.T) {
	db := newDB(t)
	if err := ticket.AutoMigrate(db); err != nil {
		t.Fatalf("migrate ticket: %v", err)
	}
	rail := miso.EmptyRail()

	option := createOptions(t, db, "ticketbox")[0]
	createdTicket, err := ticket.Create(rail, db, ticket.CreateParam{
		Title: "Ticket", Home: "ticketbox", Description: "d", Status: ticket.StatusDraft,
	})
	if err != nil {
		t.Fatalf("ticket Create: %v", err)
	}

	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: option.RecordId, Name: "portal", AbsolutePath: "/work/ticketbox"}); err != nil {
		t.Fatalf("option Update: %v", err)
	}
	assertTicketHome(t, rail, db, createdTicket.RecordId, "ticketbox")

	if _, err := homeoption.Delete(rail, db, option.RecordId); err != nil {
		t.Fatalf("option Delete: %v", err)
	}
	assertTicketHome(t, rail, db, createdTicket.RecordId, "ticketbox")
}

func assertTicketHome(t *testing.T, rail miso.Rail, db *gorm.DB, ticketId, wantHome string) {
	t.Helper()
	res, err := ticket.List(rail, db, ticket.ListParam{})
	if err != nil {
		t.Fatalf("ticket List: %v", err)
	}
	if res.Total != 1 || len(res.Tickets) != 1 || res.Tickets[0].RecordId != ticketId {
		t.Fatalf("tickets = %+v, want only %q", res.Tickets, ticketId)
	}
	if res.Tickets[0].Home != wantHome || res.Tickets[0].Title != "Ticket" || res.Tickets[0].Description != "d" {
		t.Fatalf("ticket = %+v, want unchanged Home %q", res.Tickets[0], wantHome)
	}
}

func TestConcurrentCreatesOfSameNameAllowOnlyOne(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	const attempts = 8
	var wg sync.WaitGroup
	results := make(chan string, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "Race", AbsolutePath: "/work/race"})
			results <- errorCode(err)
		}()
	}
	wg.Wait()
	close(results)

	succeeded, rejected := 0, 0
	for code := range results {
		switch code {
		case "":
			succeeded++
		case homeoption.ErrCodeValidationFailed:
			rejected++
		default:
			t.Fatalf("unexpected create result: %q", code)
		}
	}
	if succeeded != 1 || rejected != attempts-1 {
		t.Fatalf("creates = %d succeeded / %d rejected, want 1 / %d", succeeded, rejected, attempts-1)
	}
	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 {
		t.Fatalf("list total = %d, want 1", res.Total)
	}
}

func intPtr(v int) *int {
	return &v
}

type legacyHomeOption struct {
	RecordId     string    `gorm:"primaryKey;size:27"`
	Name         string    `gorm:"not null"`
	NameFolded   string    `gorm:"not null;default:''"`
	AbsolutePath string    `gorm:"not null;default:''"`
	ExtraPrompt  string    `gorm:"not null;default:''"`
	Deleted      bool      `gorm:"not null;default:0"`
	CreatedAt    atom.Time `gorm:"autoCreateTime"`
	UpdatedAt    atom.Time `gorm:"autoUpdateTime"`
}

func (legacyHomeOption) TableName() string {
	return homeoption.TableHomeOption
}

func TestAutoMigrateAddsMaxWorkersDefaultingExistingRowsTo1(t *testing.T) {
	db, err := sqlite.NewConn(filepath.Join(t.TempDir(), "ticketbox.db"), false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&legacyHomeOption{}); err != nil {
		t.Fatalf("migrate legacy home_option: %v", err)
	}
	now := atom.Now()
	legacy := legacyHomeOption{
		RecordId:   "legacy-record-id-0000000001",
		Name:       "legacy",
		NameFolded: "legacy",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := db.Create(&legacy).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	if err := homeoption.AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}

	var got homeoption.HomeOption
	if err := db.First(&got, "record_id = ?", legacy.RecordId).Error; err != nil {
		t.Fatalf("load migrated row: %v", err)
	}
	if got.MaxWorkers != homeoption.DefaultMaxWorkers {
		t.Fatalf("migrated maxWorkers = %d, want %d", got.MaxWorkers, homeoption.DefaultMaxWorkers)
	}

	type columnInfo struct {
		Name    string  `gorm:"column:name"`
		NotNull int     `gorm:"column:notnull"`
		Dflt    *string `gorm:"column:dflt_value"`
	}
	cols := make([]columnInfo, 0)
	if err := db.Raw("PRAGMA table_info(home_option)").Scan(&cols).Error; err != nil {
		t.Fatalf("table_info: %v", err)
	}
	found := false
	for _, col := range cols {
		if col.Name != "max_workers" {
			continue
		}
		found = true
		if col.NotNull != 1 {
			t.Fatalf("max_workers notnull = %d, want 1", col.NotNull)
		}
		if col.Dflt == nil || *col.Dflt != "1" {
			t.Fatalf("max_workers default = %v, want 1", col.Dflt)
		}
	}
	if !found {
		t.Fatal("max_workers column missing after migrate")
	}
}

func TestCreateMaxWorkersDefaultsAndValidatesRange(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	omitted, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "omitted", AbsolutePath: "/work/omitted"})
	if err != nil {
		t.Fatalf("Create omitted: %v", err)
	}
	if omitted.MaxWorkers != homeoption.DefaultMaxWorkers {
		t.Fatalf("omitted maxWorkers = %d, want %d", omitted.MaxWorkers, homeoption.DefaultMaxWorkers)
	}

	for _, want := range []int{homeoption.MinWorkers, 5, homeoption.MaxWorkers} {
		created, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: fmt.Sprintf("workers-%d", want), AbsolutePath: fmt.Sprintf("/work/workers-%d", want), MaxWorkers: intPtr(want)})
		if err != nil {
			t.Fatalf("Create maxWorkers %d: %v", want, err)
		}
		if created.MaxWorkers != want {
			t.Fatalf("created maxWorkers = %d, want %d", created.MaxWorkers, want)
		}
	}

	for _, bad := range []int{0, -1, homeoption.MaxWorkers + 1} {
		name := fmt.Sprintf("bad-%d", bad)
		if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: name, AbsolutePath: "/work/" + name, MaxWorkers: intPtr(bad)}); errorCode(err) != homeoption.ErrCodeValidationFailed {
			t.Fatalf("Create maxWorkers %d err = %v (code %q), want %q", bad, err, errorCode(err), homeoption.ErrCodeValidationFailed)
		}
		var count int64
		if err := db.Table(homeoption.TableHomeOption).Where("name = ?", name).Count(&count).Error; err != nil {
			t.Fatalf("count: %v", err)
		}
		if count != 0 {
			t.Fatalf("invalid maxWorkers %d persisted %d rows, want 0", bad, count)
		}
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != int64(1+len([]int{homeoption.MinWorkers, 5, homeoption.MaxWorkers})) {
		t.Fatalf("total = %d, want only valid rows", res.Total)
	}
	byName := map[string]int{}
	for _, entry := range res.HomeOptions {
		byName[entry.Name] = entry.MaxWorkers
	}
	if byName["omitted"] != homeoption.DefaultMaxWorkers || byName["workers-1"] != homeoption.MinWorkers ||
		byName["workers-5"] != 5 || byName["workers-10"] != homeoption.MaxWorkers {
		t.Fatalf("stored maxWorkers = %+v, want persisted values", byName)
	}
}

func TestUpdateMaxWorkersPreservesWhenOmittedChangesWhenPresentAndRejectsInvalid(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	created, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "ticketbox", AbsolutePath: "/work/ticketbox", MaxWorkers: intPtr(3)})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	preserved, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: created.RecordId, Name: "ticketbox", AbsolutePath: "/work/ticketbox"})
	if err != nil {
		t.Fatalf("Update omitted: %v", err)
	}
	if preserved.MaxWorkers != 3 {
		t.Fatalf("omitted update maxWorkers = %d, want preserved 3", preserved.MaxWorkers)
	}

	changed, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: created.RecordId, Name: "ticketbox", AbsolutePath: "/work/ticketbox", MaxWorkers: intPtr(homeoption.MaxWorkers)})
	if err != nil {
		t.Fatalf("Update present: %v", err)
	}
	if changed.MaxWorkers != homeoption.MaxWorkers {
		t.Fatalf("changed maxWorkers = %d, want %d", changed.MaxWorkers, homeoption.MaxWorkers)
	}

	for _, bad := range []int{0, -1, homeoption.MaxWorkers + 1} {
		_, err := homeoption.Update(rail, db, homeoption.UpdateParam{
			RecordId:     created.RecordId,
			Name:         "renamed-with-invalid-workers",
			AbsolutePath: "/work/ticketbox",
			MaxWorkers:   intPtr(bad),
		})
		if errorCode(err) != homeoption.ErrCodeValidationFailed {
			t.Fatalf("Update maxWorkers %d err = %v (code %q), want %q", bad, err, errorCode(err), homeoption.ErrCodeValidationFailed)
		}
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 || len(res.HomeOptions) != 1 {
		t.Fatalf("list = %+v, want one entry", res.HomeOptions)
	}
	got := res.HomeOptions[0]
	if got.Name != "ticketbox" || got.MaxWorkers != homeoption.MaxWorkers {
		t.Fatalf("after invalid updates = %+v, want name ticketbox and maxWorkers %d unchanged", got, homeoption.MaxWorkers)
	}
}

func TestCreateAndUpdateNormalizeValidAbsolutePaths(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Fatalf("UserHomeDir: %v", err)
	}

	cases := []struct {
		name     string
		input    string
		wantPath string
	}{
		{"trimmed and cleaned", "  /Users/me/ticketbox/./app/  ", "/Users/me/ticketbox/app"},
		{"hyphenated segment", "/Users/me/ticketbox-worker-7J83R7QZ", "/Users/me/ticketbox-worker-7J83R7QZ"},
		{"tilde root", "~", filepath.Clean(home)},
		{"tilde path", "  ~/repo/app  ", filepath.Join(home, "repo", "app")},
		{"root", "/", "/"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			created, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "home " + c.name, AbsolutePath: c.input})
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if created.AbsolutePath != c.wantPath {
				t.Fatalf("created path = %q, want %q", created.AbsolutePath, c.wantPath)
			}
			updated, err := homeoption.Update(rail, db, homeoption.UpdateParam{
				RecordId:     created.RecordId,
				Name:         "home updated " + c.name,
				AbsolutePath: c.input,
			})
			if err != nil {
				t.Fatalf("Update: %v", err)
			}
			if updated.AbsolutePath != c.wantPath {
				t.Fatalf("updated path = %q, want %q", updated.AbsolutePath, c.wantPath)
			}
		})
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != int64(len(cases)) {
		t.Fatalf("total = %d, want %d", res.Total, len(cases))
	}
}

func TestCreateAndUpdateRejectInvalidAbsolutePathsWithoutPersisting(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	created, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "existing", AbsolutePath: "/work/existing"})
	if err != nil {
		t.Fatalf("Create existing: %v", err)
	}

	invalid := []string{
		"",
		"   ",
		"relative/path",
		"./relative",
		"/work/../escape",
		"/work/..",
		"../relative",
		"/-leading-hyphen",
		"/work/-segment",
		"~user",
		"~user/repo",
		"~/../escape",
		"~/-leading",
	}

	for _, path := range invalid {
		t.Run("create "+path, func(t *testing.T) {
			if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "new " + path, AbsolutePath: path}); errorCode(err) != homeoption.ErrCodeValidationFailed {
				t.Fatalf("Create %q err = %v (code %q), want %q", path, err, errorCode(err), homeoption.ErrCodeValidationFailed)
			}
		})
		t.Run("update "+path, func(t *testing.T) {
			if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: created.RecordId, Name: "existing", AbsolutePath: path}); errorCode(err) != homeoption.ErrCodeValidationFailed {
				t.Fatalf("Update %q err = %v (code %q), want %q", path, err, errorCode(err), homeoption.ErrCodeValidationFailed)
			}
		})
	}

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 || len(res.HomeOptions) != 1 {
		t.Fatalf("list = %+v, want only existing", res.HomeOptions)
	}
	if got := res.HomeOptions[0]; got.Name != "existing" || got.AbsolutePath != "/work/existing" {
		t.Fatalf("existing = %+v, want unchanged", got)
	}
}

func TestPathValidationRejectsUnsupportedTildeAndMissingUpdatePath(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	created, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "existing", AbsolutePath: "/work/existing"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	for _, path := range []string{"~root", "~root/repo", "~~", "~ /repo", "~-x"} {
		if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "tilde " + path, AbsolutePath: path}); errorCode(err) != homeoption.ErrCodeValidationFailed {
			t.Fatalf("Create tilde %q err = %v (code %q), want %q", path, err, errorCode(err), homeoption.ErrCodeValidationFailed)
		}
	}
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: created.RecordId, Name: "existing"}); errorCode(err) != homeoption.ErrCodeValidationFailed {
		t.Fatalf("Update missing path err = %v (code %q), want %q", err, errorCode(err), homeoption.ErrCodeValidationFailed)
	}
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: created.RecordId, Name: "existing", AbsolutePath: "~/-bad"}); errorCode(err) != homeoption.ErrCodeValidationFailed {
		t.Fatalf("Update tilde hyphen err = %v (code %q), want %q", err, errorCode(err), homeoption.ErrCodeValidationFailed)
	}
}

func TestExistingPathlessOptionStaysListableAndUsableForTicketLookup(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	now := atom.Now()
	legacy := homeoption.HomeOption{
		RecordId:   "legacy-record-id-0000000001",
		Name:       "legacy",
		NameFolded: "legacy",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := db.Create(&legacy).Error; err != nil {
		t.Fatalf("insert legacy: %v", err)
	}
	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 1 || len(res.HomeOptions) != 1 || res.HomeOptions[0].AbsolutePath != "" {
		t.Fatalf("list = %+v, want legacy pathless entry", res.HomeOptions)
	}
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: legacy.RecordId, Name: "legacy"}); errorCode(err) != homeoption.ErrCodeValidationFailed {
		t.Fatalf("Update pathless err = %v (code %q), want %q", err, errorCode(err), homeoption.ErrCodeValidationFailed)
	}
	updated, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: legacy.RecordId, Name: "legacy", AbsolutePath: "/work/legacy"})
	if err != nil {
		t.Fatalf("Update with path: %v", err)
	}
	if updated.AbsolutePath != "/work/legacy" {
		t.Fatalf("updated path = %q, want /work/legacy", updated.AbsolutePath)
	}
}

func createTicketWithHome(t *testing.T, db *gorm.DB, home string) ticket.Entry {
	t.Helper()
	tk := ticket.Ticket{
		RecordId: idutil.New(), Title: "Ticket " + home, Home: home, Description: "d", Status: ticket.StatusDraft,
	}
	if err := db.Create(&tk).Error; err != nil {
		t.Fatalf("seed ticket home %q: %v", home, err)
	}
	return ticket.Entry{RecordId: tk.RecordId, Title: tk.Title, Home: tk.Home, Description: tk.Description, Status: tk.Status}
}

func setTicketStatus(t *testing.T, db *gorm.DB, id, status string) {
	t.Helper()
	if err := db.Exec("UPDATE "+ticket.TableTicket+" SET status = ? WHERE record_id = ?", status, id).Error; err != nil {
		t.Fatalf("set ticket status %q: %v", status, err)
	}
}

func setTicketHome(t *testing.T, db *gorm.DB, id, home string) {
	t.Helper()
	if err := db.Exec("UPDATE "+ticket.TableTicket+" SET home = ? WHERE record_id = ?", home, id).Error; err != nil {
		t.Fatalf("set ticket home %q: %v", home, err)
	}
}

func setHomeOptionUpdatedAt(t *testing.T, db *gorm.DB, id string, at atom.Time) {
	t.Helper()
	if err := db.Exec("UPDATE "+homeoption.TableHomeOption+" SET updated_at = ? WHERE record_id = ?", at, id).Error; err != nil {
		t.Fatalf("set home option updated_at: %v", err)
	}
}

func homeOptionNames(entries []homeoption.Entry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	return names
}

func assertNames(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("names = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("names = %v, want %v", got, want)
		}
	}
}

func TestListRanksByNonDeletedTicketCount(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	options := createOptions(t, db, "all-statuses", "two-active", "used-with-deleted", "one", "deleted-only", "unused", "hidden")
	byName := map[string]homeoption.Entry{}
	for _, option := range options {
		byName[option.Name] = option
	}

	for _, status := range []string{ticket.StatusDraft, ticket.StatusReady, ticket.StatusFollowed, ticket.StatusDone, ticket.StatusClosed} {
		created := createTicketWithHome(t, db, "all-statuses")
		setTicketStatus(t, db, created.RecordId, status)
	}

	createTicketWithHome(t, db, "two-active")
	t2 := createTicketWithHome(t, db, "two-active")
	setTicketStatus(t, db, t2.RecordId, ticket.StatusDone)

	createTicketWithHome(t, db, "used-with-deleted")
	t2 = createTicketWithHome(t, db, "used-with-deleted")
	setTicketStatus(t, db, t2.RecordId, ticket.StatusClosed)
	deletedTicket := createTicketWithHome(t, db, "used-with-deleted")
	if _, err := ticket.Delete(rail, db, deletedTicket.RecordId); err != nil {
		t.Fatalf("delete ticket: %v", err)
	}

	one := createTicketWithHome(t, db, "ONE")
	setTicketHome(t, db, one.RecordId, "  OnE  ")

	deletedOnly := createTicketWithHome(t, db, "deleted-only")
	if _, err := ticket.Delete(rail, db, deletedOnly.RecordId); err != nil {
		t.Fatalf("delete ticket: %v", err)
	}

	hiddenTicket := createTicketWithHome(t, db, "hidden")
	setTicketStatus(t, db, hiddenTicket.RecordId, ticket.StatusDone)
	if _, err := homeoption.Delete(rail, db, byName["hidden"].RecordId); err != nil {
		t.Fatalf("delete home option: %v", err)
	}

	base := atom.WrapTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	setHomeOptionUpdatedAt(t, db, byName["used-with-deleted"].RecordId, base.Add(1*time.Minute))
	setHomeOptionUpdatedAt(t, db, byName["two-active"].RecordId, base.Add(2*time.Minute))
	setHomeOptionUpdatedAt(t, db, byName["deleted-only"].RecordId, base.Add(5*time.Minute))
	setHomeOptionUpdatedAt(t, db, byName["unused"].RecordId, base.Add(4*time.Minute))
	setHomeOptionUpdatedAt(t, db, byName["one"].RecordId, base.Add(3*time.Minute))

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 6 {
		t.Fatalf("total = %d, want 6 active options (hidden excluded)", res.Total)
	}
	assertNames(t, homeOptionNames(res.HomeOptions),
		"all-statuses", "two-active", "used-with-deleted", "one", "deleted-only", "unused")
}

func TestListAggregatesHomeVariantsAcrossCaseAndWhitespace(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	createOptions(t, db, "ticketbox", "portal")

	createTicketWithHome(t, db, "ticketbox")
	createTicketWithHome(t, db, "Ticketbox")
	createTicketWithHome(t, db, "  TICKETBOX  ")
	createTicketWithHome(t, db, "portal")
	createTicketWithHome(t, db, "portal")

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertNames(t, homeOptionNames(res.HomeOptions), "ticketbox", "portal")
}

func TestListRanksTiesByUpdatedAtThenRecordId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	options := createOptions(t, db, "newest", "tie-a", "tie-b", "oldest")
	byName := map[string]homeoption.Entry{}
	for _, option := range options {
		byName[option.Name] = option
		createTicketWithHome(t, db, option.Name)
	}

	base := atom.WrapTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	setHomeOptionUpdatedAt(t, db, byName["newest"].RecordId, base.Add(4*time.Minute))
	setHomeOptionUpdatedAt(t, db, byName["tie-a"].RecordId, base.Add(2*time.Minute))
	setHomeOptionUpdatedAt(t, db, byName["tie-b"].RecordId, base.Add(2*time.Minute))
	setHomeOptionUpdatedAt(t, db, byName["oldest"].RecordId, base.Add(1*time.Minute))

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	first, second := "tie-a", "tie-b"
	if byName[second].RecordId > byName[first].RecordId {
		first, second = second, first
	}
	assertNames(t, homeOptionNames(res.HomeOptions), "newest", first, second, "oldest")
}

func TestListFiltersByKeywordBeforeRankingAndPaging(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	createOptions(t, db, "proj-alpha", "proj-beta", "proj-gamma", "other")
	for i := 0; i < 3; i++ {
		createTicketWithHome(t, db, "other")
	}
	createTicketWithHome(t, db, "proj-alpha")
	createTicketWithHome(t, db, "proj-alpha")
	createTicketWithHome(t, db, "proj-beta")

	pageOne, err := homeoption.List(rail, db, homeoption.ListParam{Page: 1, Size: 2, Keyword: "  PROJ  "})
	if err != nil {
		t.Fatalf("List page 1: %v", err)
	}
	if pageOne.Total != 3 {
		t.Fatalf("page 1 total = %d, want 3", pageOne.Total)
	}
	assertNames(t, homeOptionNames(pageOne.HomeOptions), "proj-alpha", "proj-beta")

	pageTwo, err := homeoption.List(rail, db, homeoption.ListParam{Page: 2, Size: 2, Keyword: "proj"})
	if err != nil {
		t.Fatalf("List page 2: %v", err)
	}
	if pageTwo.Total != 3 {
		t.Fatalf("page 2 total = %d, want 3", pageTwo.Total)
	}
	assertNames(t, homeOptionNames(pageTwo.HomeOptions), "proj-gamma")

	none, err := homeoption.List(rail, db, homeoption.ListParam{Page: 1, Size: 2, Keyword: "missing"})
	if err != nil {
		t.Fatalf("List no match: %v", err)
	}
	if none.Total != 0 || len(none.HomeOptions) != 0 {
		t.Fatalf("no match = %+v, want empty total 0", none)
	}
}

func TestListRankingReflectsHomeOptionUpdateWithoutRewritingTickets(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	options := createOptions(t, db, "alpha", "beta")
	byName := map[string]homeoption.Entry{}
	for _, option := range options {
		byName[option.Name] = option
	}
	createTicketWithHome(t, db, "alpha")
	createTicketWithHome(t, db, "beta")

	base := atom.WrapTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	setHomeOptionUpdatedAt(t, db, byName["alpha"].RecordId, base.Add(1*time.Minute))
	setHomeOptionUpdatedAt(t, db, byName["beta"].RecordId, base.Add(2*time.Minute))

	res, err := homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List initial: %v", err)
	}
	assertNames(t, homeOptionNames(res.HomeOptions), "beta", "alpha")

	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: byName["alpha"].RecordId, Name: "alpha", AbsolutePath: "/work/alpha-edited"}); err != nil {
		t.Fatalf("Update path: %v", err)
	}
	res, err = homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List after edit: %v", err)
	}
	assertNames(t, homeOptionNames(res.HomeOptions), "alpha", "beta")

	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{RecordId: byName["alpha"].RecordId, Name: "gamma", AbsolutePath: "/work/alpha-edited"}); err != nil {
		t.Fatalf("Update rename: %v", err)
	}
	res, err = homeoption.List(rail, db, homeoption.ListParam{})
	if err != nil {
		t.Fatalf("List after rename: %v", err)
	}
	assertNames(t, homeOptionNames(res.HomeOptions), "beta", "gamma")

	tickets, err := ticket.List(rail, db, ticket.ListParam{})
	if err != nil {
		t.Fatalf("ticket List: %v", err)
	}
	gotHomes := map[string]int{}
	for _, entry := range tickets.Tickets {
		gotHomes[entry.Home]++
	}
	if gotHomes["alpha"] != 1 || gotHomes["beta"] != 1 || len(gotHomes) != 2 {
		t.Fatalf("ticket homes = %v, want alpha and beta unchanged", gotHomes)
	}

	if _, err := homeoption.Delete(rail, db, byName["alpha"].RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	tickets, err = ticket.List(rail, db, ticket.ListParam{})
	if err != nil {
		t.Fatalf("ticket List after delete: %v", err)
	}
	deletedHomes := map[string]int{}
	for _, entry := range tickets.Tickets {
		deletedHomes[entry.Home]++
	}
	if deletedHomes["alpha"] != 1 || deletedHomes["beta"] != 1 || len(deletedHomes) != 2 {
		t.Fatalf("ticket homes after delete = %v, want alpha and beta unchanged", deletedHomes)
	}
}
