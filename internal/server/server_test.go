// Seam: server bootstrap wiring — hourly and startup abandoned Ticket Image sweep registration and
// invocation against a temporary SQLite database, and the HTTPS URL opened on startup.
package server

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/editdraft"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

func serverErrorCode(err error) string {
	var misoErr *errs.MisoErr
	if errors.As(err, &misoErr) {
		return misoErr.Code()
	}
	return ""
}

func newServerTestDB(t *testing.T) *gorm.DB {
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
	if err := editdraft.AutoMigrate(db); err != nil {
		t.Fatalf("migrate editdraft: %v", err)
	}
	return db
}

func uploadExpiredSweepTestImage(t *testing.T, rail miso.Rail, db *gorm.DB, filename string, createdAtMillis int64) ticket.TicketImage {
	t.Helper()
	img, err := ticket.UploadImage(rail, db, ticket.UploadImageParam{
		Filename: filename,
		Data:     append([]byte("\x89PNG\r\n\x1a\n"), []byte(filename)...),
	})
	if err != nil {
		t.Fatalf("upload image %q: %v", filename, err)
	}
	if err := db.Table(ticket.TableTicketImage).
		Where("record_id = ?", img.RecordId).
		Update("created_at", atom.WrapTime(time.UnixMilli(createdAtMillis))).Error; err != nil {
		t.Fatalf("age image %s: %v", img.RecordId, err)
	}
	return img
}

func assertSweepTestImageDeleted(t *testing.T, rail miso.Rail, db *gorm.DB, id string) {
	t.Helper()
	_, err := ticket.DownloadImage(rail, db, id)
	var misoErr *errs.MisoErr
	if !errors.As(err, &misoErr) || misoErr.Code() != ticket.ErrCodeTicketImageNotFound {
		t.Fatalf("DownloadImage(%s) err = %v, want %s", id, err, ticket.ErrCodeTicketImageNotFound)
	}
}

func TestRegisterAbandonedImageSweepWiresHourlyAndStartupSweeps(t *testing.T) {
	db := newServerTestDB(t)
	rail := miso.EmptyRail()
	now := int64(2_000_000_000_000)
	expiredAt := now - editdraft.RetentionMillis - 1

	var jobs []miso.Job
	var posts []func(miso.Rail) error
	err := registerAbandonedImageSweep(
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
		t.Fatalf("registerAbandonedImageSweep: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("registered cron jobs = %d, want 1", len(jobs))
	}
	if len(posts) != 1 {
		t.Fatalf("registered startup sweep hooks = %d, want 1", len(posts))
	}
	job := jobs[0]
	if job.Name != "SweepUnsavedEdits" || job.Cron != miso.CronExprEveryXHour(1) || job.Run == nil {
		t.Fatalf("cron job = %+v, want hourly SweepUnsavedEdits with Run", job)
	}

	hourlyImage := uploadExpiredSweepTestImage(t, rail, db, "hourly.png", expiredAt)
	if err := job.Run(rail); err != nil {
		t.Fatalf("hourly sweep: %v", err)
	}
	assertSweepTestImageDeleted(t, rail, db, hourlyImage.RecordId)

	startupImage := uploadExpiredSweepTestImage(t, rail, db, "startup.png", expiredAt)
	if err := posts[0](rail); err != nil {
		t.Fatalf("startup sweep: %v", err)
	}
	assertSweepTestImageDeleted(t, rail, db, startupImage.RecordId)
}

func TestRegisterAbandonedImageSweepReturnsScheduleError(t *testing.T) {
	scheduleErr := errors.New("schedule failed")
	posts := 0
	err := registerAbandonedImageSweep(
		func() *gorm.DB { return nil },
		func() int64 { return 0 },
		func(miso.Job) error { return scheduleErr },
		func(...func(miso.Rail) error) { posts++ },
	)
	if !errors.Is(err, scheduleErr) {
		t.Fatalf("err = %v, want %v", err, scheduleErr)
	}
	if posts != 0 {
		t.Fatalf("startup sweep hooks registered = %d after schedule error, want 0", posts)
	}
}

func TestRegisterAbandonedImageSweepSweepsExpiredArtifactsHourlyAndOnStartup(t *testing.T) {
	db := newServerTestDB(t)
	rail := miso.EmptyRail()
	now := int64(2_000_000_000_000)
	expiredAt := now - editdraft.RetentionMillis - 1

	jobs := 0
	posts := 0
	var job miso.Job
	var post func(miso.Rail) error
	err := registerAbandonedImageSweep(
		func() *gorm.DB { return db },
		func() int64 { return now },
		func(j miso.Job) error {
			jobs++
			job = j
			return nil
		},
		func(cbs ...func(miso.Rail) error) {
			posts += len(cbs)
			post = cbs[0]
		},
	)
	if err != nil {
		t.Fatalf("registerAbandonedImageSweep: %v", err)
	}
	if jobs != 1 || posts != 1 {
		t.Fatalf("registered cron=%d startup=%d, want 1 and 1", jobs, posts)
	}

	uploadArtifact := func(filename string) ticket.TicketArtifact {
		t.Helper()
		artifact, err := ticket.UploadArtifact(rail, db, ticket.UploadArtifactParam{
			Filename: filename,
			Data:     []byte("<!DOCTYPE html><html><body>" + filename + "</body></html>"),
		})
		if err != nil {
			t.Fatalf("upload artifact %q: %v", filename, err)
		}
		if err := db.Table(ticket.TableTicketArtifact).
			Where("record_id = ?", artifact.RecordId).
			Update("created_at", atom.WrapTime(time.UnixMilli(expiredAt))).Error; err != nil {
			t.Fatalf("age artifact %s: %v", artifact.RecordId, err)
		}
		return artifact
	}
	assertDeleted := func(id string) {
		t.Helper()
		if _, err := ticket.DownloadArtifact(rail, db, id); serverErrorCode(err) != ticket.ErrCodeTicketArtifactNotFound {
			t.Fatalf("artifact %s err = %v (code %q), want %s", id, err, serverErrorCode(err), ticket.ErrCodeTicketArtifactNotFound)
		}
	}

	hourly := uploadArtifact("hourly.html")
	if err := job.Run(rail); err != nil {
		t.Fatalf("hourly sweep: %v", err)
	}
	assertDeleted(hourly.RecordId)

	startup := uploadArtifact("startup.html")
	if err := post(rail); err != nil {
		t.Fatalf("startup sweep: %v", err)
	}
	assertDeleted(startup.RecordId)
}

func TestOpenURLUsesHTTPS(t *testing.T) {
	for _, tc := range []struct {
		host string
		port int
		want string
	}{
		{host: "127.0.0.1", port: 7788, want: "https://127.0.0.1:7788"},
		{host: "0.0.0.0", port: 17788, want: "https://0.0.0.0:17788"},
	} {
		if got := openURL(tc.host, tc.port); got != tc.want {
			t.Fatalf("openURL(%q, %d) = %q, want %q", tc.host, tc.port, got, tc.want)
		}
	}
}
