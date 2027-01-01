// Seam: server bootstrap wiring — minute recurrence scheduler job registration and startup run
// against a temporary SQLite database.
package server

import (
	"errors"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func followServerTemplate(t *testing.T, rail miso.Rail, db *gorm.DB, title string, start, end int64) ticket.Entry {
	t.Helper()
	if _, found, err := homeoption.FindActiveByExactName(rail, db, "ticketbox"); err != nil {
		t.Fatalf("find home option: %v", err)
	} else if !found {
		if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: "ticketbox", AbsolutePath: "/work/home"}); err != nil {
			t.Fatalf("create home option: %v", err)
		}
	}
	startTime := time.UnixMilli(start).In(time.Local).Format("15:04")
	endTime := time.UnixMilli(end).In(time.Local).Format("15:04")
	entry, err := ticket.Create(rail, db, ticket.CreateParam{
		Title: title, Home: "ticketbox", Description: "d", Status: ticket.StatusDraft,
		Recurrence: ticket.RecurrenceDaily, RecurrenceStartTime: startTime, RecurrenceEndTime: endTime,
	})
	if err != nil {
		t.Fatalf("Create template: %v", err)
	}
	if err := db.Exec("UPDATE ticket SET recurrence_window_start = ?, recurrence_window_end = ? WHERE record_id = ?", start, end, entry.RecordId).Error; err != nil {
		t.Fatalf("Set template window: %v", err)
	}
	followed, err := ticket.Transition(rail, db, entry.RecordId, ticket.StatusFollowed, "")
	if err != nil {
		t.Fatalf("Follow template: %v", err)
	}
	return followed
}

func TestRegisterRecurrenceSchedulerWiresMinuteAndStartupRuns(t *testing.T) {
	db := newServerTestDB(t)
	rail := miso.EmptyRail()
	start := time.Date(2026, time.January, 31, 9, 0, 0, 0, time.Local).UnixMilli()
	end := start + 60*60*1000
	now := start + 30*60*1000

	var jobs []miso.Job
	var posts []func(miso.Rail) error
	err := registerRecurrenceScheduler(
		func() *gorm.DB { return db },
		func() int64 { return now },
		func(job miso.Job) error {
			jobs = append(jobs, job)
			return nil
		},
		func(cbs ...func(miso.Rail) error) {
			posts = append(posts, cbs...)
		},
	)
	if err != nil {
		t.Fatalf("registerRecurrenceScheduler: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("registered cron jobs = %d, want 1", len(jobs))
	}
	if len(posts) != 1 {
		t.Fatalf("registered startup hooks = %d, want 1", len(posts))
	}
	job := jobs[0]
	if job.Name != "SpawnRecurringTickets" || job.Cron != miso.CronExprEveryXMin(1) || job.Run == nil {
		t.Fatalf("cron job = %+v, want every-minute SpawnRecurringTickets with Run", job)
	}

	first := followServerTemplate(t, rail, db, "First", start, end)
	if err := job.Run(rail); err != nil {
		t.Fatalf("cron run: %v", err)
	}
	assertServerSpawned(t, rail, db, first.RecordId, "First", 1)

	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusClosed, ""); err != nil {
		t.Fatalf("Close first template: %v", err)
	}
	second := followServerTemplate(t, rail, db, "Second", start, end)
	if err := posts[0](rail); err != nil {
		t.Fatalf("startup run: %v", err)
	}
	assertServerSpawned(t, rail, db, second.RecordId, "Second", 1)
}

func assertServerSpawned(t *testing.T, rail miso.Rail, db *gorm.DB, templateId, title string, want int) {
	t.Helper()
	res, err := ticket.List(rail, db, ticket.ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	count := 0
	for _, entry := range res.Tickets {
		if entry.RecordId != templateId && entry.Title == title && entry.Status == ticket.StatusReady {
			count++
		}
	}
	if count != want {
		t.Fatalf("ready spawned copies of %q = %d, want %d", title, count, want)
	}
}

func TestRegisterRecurrenceSchedulerReturnsScheduleError(t *testing.T) {
	scheduleErr := errors.New("schedule failed")
	posts := 0
	err := registerRecurrenceScheduler(
		func() *gorm.DB { return nil },
		func() int64 { return 0 },
		func(miso.Job) error { return scheduleErr },
		func(...func(miso.Rail) error) { posts++ },
	)
	if !errors.Is(err, scheduleErr) {
		t.Fatalf("err = %v, want %v", err, scheduleErr)
	}
	if posts != 0 {
		t.Fatalf("startup hooks registered = %d after schedule error, want 0", posts)
	}
}
