// Seam: ticket domain recurrence scheduler — due template selection, window advancement, spawned
// Ready ticket copies and idempotency against a real temporary SQLite database with injected now.
package ticket

import (
	"bytes"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func localMillis(year int, month time.Month, day, hour, min int) int64 {
	return time.Date(year, month, day, hour, min, 0, 0, time.Local).UnixMilli()
}

func addDaysMillis(ms int64, days int) int64 {
	return time.UnixMilli(ms).In(time.Local).AddDate(0, 0, days).UnixMilli()
}

func recurrenceWindowTimes(start, end int64) (string, string) {
	localStart := time.UnixMilli(start).In(time.Local)
	localEnd := time.UnixMilli(end).In(time.Local)
	return FormatRecurrenceTime(localStart.Hour()*60 + localStart.Minute()),
		FormatRecurrenceTime(localEnd.Hour()*60 + localEnd.Minute())
}

func createFollowedTemplate(t *testing.T, rail miso.Rail, db *gorm.DB, title, preset string, start, end int64) Entry {
	t.Helper()
	startTime, endTime := recurrenceWindowTimes(start, end)
	localStart := time.UnixMilli(start).In(time.Local)
	weekday, monthDay := 0, 0
	switch preset {
	case RecurrenceWeekly:
		weekday = isoWeekday(localStart)
	case RecurrenceMonthly:
		monthDay = localStart.Day()
	}
	entry, err := Create(rail, db, CreateParam{
		Title:               title,
		Home:                "ticketbox",
		Description:         "template description",
		Status:              StatusDraft,
		Recurrence:          preset,
		RecurrenceWeekday:   weekday,
		RecurrenceMonthDay:  monthDay,
		RecurrenceStartTime: startTime,
		RecurrenceEndTime:   endTime,
	})
	if err != nil {
		t.Fatalf("Create template %q: %v", title, err)
	}
	setTicketWindow(t, db, entry.RecordId, start, end)
	followed, err := Transition(rail, db, entry.RecordId, StatusFollowed, "")
	if err != nil {
		t.Fatalf("Follow template %q: %v", title, err)
	}
	return followed
}

func TestRecurrenceSchedulerSpawnsReadyCopyAndAdvancesDaily(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	start := localMillis(2026, time.January, 31, 9, 0)
	end := start + 60*60*1000
	now := start + 30*60*1000

	imgA := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	imgB := uploadDomainImage(t, rail, db, "b.jpg", imageTestJPEG())
	template, err := Create(rail, db, CreateParam{
		Title:               "Weekly deps",
		Home:                "ticketbox",
		Description:         "Update dependencies",
		Status:              StatusDraft,
		ImageIds:            []string{imgA.RecordId, imgB.RecordId},
		Recurrence:          RecurrenceDaily,
		RecurrenceStartTime: "09:00",
		RecurrenceEndTime:   "10:00",
	})
	if err != nil {
		t.Fatalf("Create template: %v", err)
	}
	setTicketWindow(t, db, template.RecordId, start, end)
	if _, err := Transition(rail, db, template.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Follow template: %v", err)
	}
	changes, unsubscribe := SubscribeTicketChanges()
	defer unsubscribe()

	if err := RunRecurrenceScheduler(rail, db, now); err != nil {
		t.Fatalf("RunRecurrenceScheduler: %v", err)
	}
	select {
	case <-changes:
	case <-time.After(time.Second):
		t.Fatal("spawn did not notify ticket changes")
	}

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if int(res.Total) != 2 {
		t.Fatalf("ticket total = %d, want 2 (template + one spawned)", res.Total)
	}
	var spawned Entry
	for _, entry := range res.Tickets {
		if entry.RecordId != template.RecordId {
			spawned = entry
		}
	}
	if spawned.RecordId == "" {
		t.Fatal("no spawned ticket found")
	}
	if spawned.Status != StatusReady || spawned.Title != "Weekly deps" || spawned.Home != "ticketbox" || spawned.Description != "Update dependencies" {
		t.Fatalf("spawned ticket = %+v, want ready copy of template fields", spawned)
	}
	if spawned.Recurrence != "" || spawned.RecurrenceWindowStart != 0 || spawned.RecurrenceWindowEnd != 0 || spawned.FollowUpOf != "" || spawned.Prioritized {
		t.Fatalf("spawned ticket recurrence/follow-up/prioritized = %+v, want empty recurrence, empty followUpOf, not prioritized", spawned)
	}
	if len(spawned.Images) != 2 {
		t.Fatalf("spawned image count = %d, want 2", len(spawned.Images))
	}
	if spawned.Images[0].Filename != "a.png" || spawned.Images[1].Filename != "b.jpg" {
		t.Fatalf("spawned image filenames = %q, %q; want a.png, b.jpg", spawned.Images[0].Filename, spawned.Images[1].Filename)
	}
	for i, wantMeta := range template.Images {
		got := spawned.Images[i]
		if got.RecordId == wantMeta.RecordId {
			t.Fatalf("spawned image %d reused template image id %s", i, got.RecordId)
		}
		if got.ContentType != wantMeta.ContentType || got.Size != wantMeta.Size {
			t.Fatalf("spawned image %d meta = %+v, want %+v", i, got, wantMeta)
		}
		gotDownload, err := DownloadImage(rail, db, got.RecordId)
		if err != nil {
			t.Fatalf("DownloadImage spawned %d: %v", i, err)
		}
		wantDownload, err := DownloadImage(rail, db, wantMeta.RecordId)
		if err != nil {
			t.Fatalf("DownloadImage template %d: %v", i, err)
		}
		if !bytes.Equal(gotDownload.Data, wantDownload.Data) {
			t.Fatalf("spawned image %d bytes differ from template", i)
		}
	}
	comments, err := ListComments(rail, db, spawned.RecordId)
	if err != nil {
		t.Fatalf("ListComments spawned: %v", err)
	}
	if len(comments) != 0 {
		t.Fatalf("spawned comments = %d, want 0", len(comments))
	}

	storedTemplate, err := loadTicket(rail, db, template.RecordId)
	if err != nil {
		t.Fatalf("load template: %v", err)
	}
	if storedTemplate.Status != StatusFollowed {
		t.Fatalf("template status = %q, want %q", storedTemplate.Status, StatusFollowed)
	}
	wantNextStart := addDaysMillis(start, 1)
	if storedTemplate.RecurrenceWindowStart != wantNextStart || storedTemplate.RecurrenceWindowEnd != wantNextStart+60*60*1000 {
		t.Fatalf("template window after spawn = %d/%d, want %d/%d", storedTemplate.RecurrenceWindowStart, storedTemplate.RecurrenceWindowEnd, wantNextStart, wantNextStart+60*60*1000)
	}

	if err := RunRecurrenceScheduler(rail, db, now); err != nil {
		t.Fatalf("Repeated RunRecurrenceScheduler: %v", err)
	}
	res, err = List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List after repeat: %v", err)
	}
	if int(res.Total) != 2 {
		t.Fatalf("ticket total after repeated run = %d, want 2", res.Total)
	}
	storedAgain, err := loadTicket(rail, db, template.RecordId)
	if err != nil {
		t.Fatalf("load template after repeat: %v", err)
	}
	if storedAgain.RecurrenceWindowStart != wantNextStart || storedAgain.RecurrenceWindowEnd != wantNextStart+60*60*1000 {
		t.Fatalf("template window changed on repeated run = %d/%d", storedAgain.RecurrenceWindowStart, storedAgain.RecurrenceWindowEnd)
	}
}

func TestRecurrenceSchedulerOnlySchedulesFollowedNonDeletedTemplates(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	start := localMillis(2026, time.January, 15, 9, 0)
	end := start + 60*60*1000
	now := start + 30*60*1000

	draft, err := Create(rail, db, CreateParam{
		Title: "Draft", Home: "ticketbox", Description: "d", Status: StatusDraft,
		Recurrence: RecurrenceDaily, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00",
	})
	if err != nil {
		t.Fatalf("Create draft: %v", err)
	}
	setTicketWindow(t, db, draft.RecordId, start, end)
	closedDraft, err := Create(rail, db, CreateParam{
		Title: "Closed", Home: "ticketbox", Description: "d", Status: StatusDraft,
		Recurrence: RecurrenceDaily, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00",
	})
	if err != nil {
		t.Fatalf("Create closed candidate: %v", err)
	}
	setTicketWindow(t, db, closedDraft.RecordId, start, end)
	if _, err := Transition(rail, db, closedDraft.RecordId, StatusClosed, ""); err != nil {
		t.Fatalf("Close candidate: %v", err)
	}
	deleted := createFollowedTemplate(t, rail, db, "Deleted", RecurrenceDaily, start, end)
	if _, err := Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("Delete followed template: %v", err)
	}
	futureStart := start + 2*60*60*1000
	future := createFollowedTemplate(t, rail, db, "Future", RecurrenceDaily, futureStart, futureStart+60*60*1000)
	ordinary, err := Create(rail, db, CreateParam{
		Title: "Ordinary", Home: "ticketbox", Description: "d", Status: StatusReady,
	})
	if err != nil {
		t.Fatalf("Create ordinary: %v", err)
	}
	if _, err := Transition(rail, db, ordinary.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Follow ordinary: %v", err)
	}
	due := createFollowedTemplate(t, rail, db, "Due", RecurrenceDaily, start, end)

	invalid := Ticket{
		RecordId: idutil.New(), Title: "Invalid", Home: "ticketbox", Description: "d",
		Status: StatusFollowed, Recurrence: RecurrenceMonthly,
		RecurrenceWindowStart: start, RecurrenceWindowEnd: end, RecurrenceAnchorDay: 0,
	}
	if err := db.Create(&invalid).Error; err != nil {
		t.Fatalf("seed invalid recurrence: %v", err)
	}

	if err := RunRecurrenceScheduler(rail, db, now); err != nil {
		t.Fatalf("RunRecurrenceScheduler: %v", err)
	}
	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	templateIds := map[string]bool{
		draft.RecordId: true, closedDraft.RecordId: true, deleted.RecordId: true,
		future.RecordId: true, ordinary.RecordId: true, due.RecordId: true, invalid.RecordId: true,
	}
	var spawned []Entry
	for _, entry := range res.Tickets {
		if !templateIds[entry.RecordId] {
			spawned = append(spawned, entry)
		}
	}
	if len(spawned) != 1 || spawned[0].Title != "Due" || spawned[0].Status != StatusReady {
		t.Fatalf("spawned tickets = %+v, want exactly one ready copy of Due", spawned)
	}
	for _, c := range []struct {
		name      string
		id        string
		wantStart int64
		wantEnd   int64
	}{
		{"draft", draft.RecordId, start, end},
		{"closed", closedDraft.RecordId, start, end},
		{"deleted", deleted.RecordId, start, end},
		{"future", future.RecordId, futureStart, futureStart + 60*60*1000},
		{"invalid", invalid.RecordId, start, end},
	} {
		stored, err := loadTicket(rail, db, c.id)
		if err != nil {
			t.Fatalf("load %s: %v", c.name, err)
		}
		if stored.RecurrenceWindowStart != c.wantStart || stored.RecurrenceWindowEnd != c.wantEnd {
			t.Fatalf("%s window = %d/%d, want unchanged %d/%d", c.name, stored.RecurrenceWindowStart, stored.RecurrenceWindowEnd, c.wantStart, c.wantEnd)
		}
	}
}

func TestRecurrenceSchedulerSkipsMissedWindowsAndWeeklyAdvances(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	dailyStart := localMillis(2026, time.January, 31, 9, 0)
	daily := createFollowedTemplate(t, rail, db, "Daily", RecurrenceDaily, dailyStart, dailyStart+60*60*1000)

	weeklyStart := localMillis(2026, time.January, 1, 9, 0)
	weekly := createFollowedTemplate(t, rail, db, "Weekly", RecurrenceWeekly, weeklyStart, weeklyStart+60*60*1000)

	monthlyStart := localMillis(2026, time.January, 31, 9, 0)
	monthly := createFollowedTemplate(t, rail, db, "Monthly", RecurrenceMonthly, monthlyStart, monthlyStart+60*60*1000)

	now := localMillis(2026, time.February, 3, 8, 0)
	if err := RunRecurrenceScheduler(rail, db, now); err != nil {
		t.Fatalf("RunRecurrenceScheduler: %v", err)
	}
	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if int(res.Total) != 3 {
		t.Fatalf("ticket total = %d, want 3 (no spawned tickets)", res.Total)
	}

	gotDaily, err := loadTicket(rail, db, daily.RecordId)
	if err != nil {
		t.Fatalf("load daily: %v", err)
	}
	wantDailyStart := localMillis(2026, time.February, 3, 9, 0)
	if gotDaily.RecurrenceWindowStart != wantDailyStart || gotDaily.RecurrenceWindowEnd != wantDailyStart+60*60*1000 {
		t.Fatalf("daily window = %d/%d, want %d/%d", gotDaily.RecurrenceWindowStart, gotDaily.RecurrenceWindowEnd, wantDailyStart, wantDailyStart+60*60*1000)
	}

	gotWeekly, err := loadTicket(rail, db, weekly.RecordId)
	if err != nil {
		t.Fatalf("load weekly: %v", err)
	}
	wantWeeklyStart := localMillis(2026, time.February, 5, 9, 0)
	if gotWeekly.RecurrenceWindowStart != wantWeeklyStart || gotWeekly.RecurrenceWindowEnd != wantWeeklyStart+60*60*1000 {
		t.Fatalf("weekly window = %d/%d, want %d/%d", gotWeekly.RecurrenceWindowStart, gotWeekly.RecurrenceWindowEnd, wantWeeklyStart, wantWeeklyStart+60*60*1000)
	}

	gotMonthly, err := loadTicket(rail, db, monthly.RecordId)
	if err != nil {
		t.Fatalf("load monthly: %v", err)
	}
	wantMonthlyStart := localMillis(2026, time.February, 28, 9, 0)
	if gotMonthly.RecurrenceWindowStart != wantMonthlyStart || gotMonthly.RecurrenceWindowEnd != wantMonthlyStart+60*60*1000 {
		t.Fatalf("monthly window = %d/%d, want %d/%d", gotMonthly.RecurrenceWindowStart, gotMonthly.RecurrenceWindowEnd, wantMonthlyStart, wantMonthlyStart+60*60*1000)
	}
	if gotMonthly.RecurrenceAnchorDay != 31 {
		t.Fatalf("monthly anchor day = %d, want 31", gotMonthly.RecurrenceAnchorDay)
	}
}

func TestRecurrenceSchedulerMonthlyClampsAndReturnsToAnchor(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	start := localMillis(2026, time.January, 31, 9, 0)
	template := createFollowedTemplate(t, rail, db, "Monthly", RecurrenceMonthly, start, start+60*60*1000)

	now := localMillis(2026, time.February, 28, 9, 30)
	if err := RunRecurrenceScheduler(rail, db, now); err != nil {
		t.Fatalf("RunRecurrenceScheduler: %v", err)
	}
	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if int(res.Total) != 2 {
		t.Fatalf("ticket total = %d, want 2 (template + one spawned)", res.Total)
	}
	stored, err := loadTicket(rail, db, template.RecordId)
	if err != nil {
		t.Fatalf("load template: %v", err)
	}
	wantNextStart := localMillis(2026, time.March, 31, 9, 0)
	if stored.RecurrenceWindowStart != wantNextStart || stored.RecurrenceWindowEnd != wantNextStart+60*60*1000 {
		t.Fatalf("monthly window after spawn = %d/%d, want %d/%d", stored.RecurrenceWindowStart, stored.RecurrenceWindowEnd, wantNextStart, wantNextStart+60*60*1000)
	}
	if stored.RecurrenceAnchorDay != 31 {
		t.Fatalf("monthly anchor day after spawn = %d, want 31", stored.RecurrenceAnchorDay)
	}
}

func TestRecurrenceSchedulerConcurrentRunsSpawnOncePerWindow(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	start := localMillis(2026, time.January, 31, 9, 0)
	end := start + 60*60*1000
	now := start + 30*60*1000
	template := createFollowedTemplate(t, rail, db, "Concurrent", RecurrenceDaily, start, end)

	const attempts = 8
	var wg sync.WaitGroup
	errsCh := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errsCh <- RunRecurrenceScheduler(rail, db, now)
		}()
	}
	wg.Wait()
	close(errsCh)
	for err := range errsCh {
		if err != nil {
			t.Fatalf("concurrent RunRecurrenceScheduler err = %v", err)
		}
	}

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if int(res.Total) != 2 {
		t.Fatalf("ticket total = %d, want 2", res.Total)
	}
	var readyCount int
	for _, entry := range res.Tickets {
		if entry.RecordId != template.RecordId {
			if entry.Status != StatusReady {
				t.Fatalf("spawned status = %q, want %q", entry.Status, StatusReady)
			}
			readyCount++
		}
	}
	if readyCount != 1 {
		t.Fatalf("spawned tickets = %d, want 1", readyCount)
	}
	stored, err := loadTicket(rail, db, template.RecordId)
	if err != nil {
		t.Fatalf("load template: %v", err)
	}
	wantNextStart := addDaysMillis(start, 1)
	if stored.RecurrenceWindowStart != wantNextStart {
		t.Fatalf("template window start = %d, want %d", stored.RecurrenceWindowStart, wantNextStart)
	}
}

func TestRecurrenceSchedulerSpawnsAcrossMultipleWindowsInOrder(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	start := localMillis(2026, time.January, 31, 9, 0)
	end := start + 60*60*1000
	template := createFollowedTemplate(t, rail, db, "Ordered", RecurrenceDaily, start, end)

	for day := 0; day < 2; day++ {
		now := addDaysMillis(start, day) + 30*60*1000
		if err := RunRecurrenceScheduler(rail, db, now); err != nil {
			t.Fatalf("run day %d: %v", day, err)
		}
	}
	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if int(res.Total) != 3 {
		t.Fatalf("ticket total after two windows = %d, want 3", res.Total)
	}
	stored, err := loadTicket(rail, db, template.RecordId)
	if err != nil {
		t.Fatalf("load template: %v", err)
	}
	wantNextStart := addDaysMillis(start, 2)
	if stored.RecurrenceWindowStart != wantNextStart || stored.RecurrenceWindowEnd != wantNextStart+60*60*1000 {
		t.Fatalf("template window after two spawns = %d/%d, want %d/%d", stored.RecurrenceWindowStart, stored.RecurrenceWindowEnd, wantNextStart, wantNextStart+60*60*1000)
	}
	var titles []string
	for _, entry := range res.Tickets {
		if entry.RecordId != template.RecordId {
			titles = append(titles, entry.Title)
		}
	}
	if !slices.Equal(titles, []string{"Ordered", "Ordered"}) {
		t.Fatalf("spawned titles = %v, want two Ordered copies", titles)
	}
}
