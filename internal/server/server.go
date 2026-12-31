package server

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/config"
	"github.com/CurtisNewbie/ticketbox/internal/editdraft"
	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/remote"
	"github.com/CurtisNewbie/ticketbox/internal/static"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/CurtisNewbie/ticketbox/internal/web"
	"github.com/CurtisNewbie/ticketbox/internal/worker"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/cli"
	"gorm.io/gorm"
)

func init() {

	// default name of the app
	miso.SetDefProp(miso.PropAppName, "ticketbox")

	// ticket is the only table with the audit columns; the hooks write created_by/updated_by and
	// trace_id, and must be registered before miso bootstraps
	onlyTicket := func(table string) bool { return table == ticket.TableTicket }
	dbquery.PrepareCreateModelHook(onlyTicket)
	dbquery.PrepareUpdateModelHook(onlyTicket)

	// apply the ticket, edit and home option table schemas once the sqlite component is connected
	miso.RegisterBootstrapCallback(miso.ComponentBootstrap{
		Name: "Bootstrap Ticket Table",
		Bootstrap: func(rail miso.Rail) error {
			if err := ticket.AutoMigrate(sqlite.GetDB()); err != nil {
				return err
			}
			if err := editdraft.AutoMigrate(sqlite.GetDB()); err != nil {
				return err
			}
			if err := homeoption.AutoMigrate(sqlite.GetDB()); err != nil {
				return err
			}
			if err := remote.AutoMigrate(sqlite.GetDB()); err != nil {
				return err
			}
			if err := worker.AutoMigrate(sqlite.GetDB()); err != nil {
				return err
			}
			return ticket.CleanupLegacyArtifacts(rail, sqlite.GetDB())
		},
		Condition: func(rail miso.Rail) (bool, error) {
			return miso.GetPropStr(sqlite.PropSqliteFile) != "", nil
		},
		Order: miso.BootstrapOrderL1 + 1,
	})

	// locate the sqlite database and HTTPS certificate before the components bootstrap
	miso.PreServerBootstrap(func(rail miso.Rail) error {
		if err := config.PrepareSqlite(); err != nil {
			return err
		}
		rail.Infof("SQLite database: %v", miso.GetPropStr(sqlite.PropSqliteFile))
		if err := config.PrepareTLS(rail); err != nil {
			return err
		}
		rail.Infof("HTTPS certificate: %v", miso.GetPropStr(miso.PropServerHttpsCertFile))
		return nil
	})

	// log app's name on startup
	miso.PreServerBootstrap(func(rail miso.Rail) error {
		rail.Infof("%v version: %v", miso.GetPropStr(miso.PropAppName), Version)
		return nil
	})

	miso.PreServerBootstrap(func(rail miso.Rail) error {
		if raw := strings.TrimSpace(miso.GetPropStr(config.PropRemoteBaseUrl)); raw != "" {
			if _, ok := remote.NormalizeBaseUrl(raw); !ok {
				rail.Warnf("Ignoring invalid %s %q, using auto-detected LAN addresses", config.PropRemoteBaseUrl, raw)
			}
		}
		return nil
	})
}

func openURL(host string, port int) string {
	return fmt.Sprintf("https://%v:%v", host, port)
}

func registerAbandonedImageSweep(
	getDB func() *gorm.DB,
	now func() int64,
	scheduleCron func(miso.Job) error,
	postBootstrap func(...func(miso.Rail) error),
) error {
	sweepAbandoned := func(rail miso.Rail) error {
		return editdraft.Sweep(rail, getDB(), now())
	}
	if err := scheduleCron(miso.Job{
		Name:       "SweepUnsavedEdits",
		Cron:       miso.CronExprEveryXHour(1),
		LogJobExec: true,
		Run:        sweepAbandoned,
	}); err != nil {
		return err
	}
	// the schema is migrated by an L1 bootstrap callback, so the database is ready here
	postBootstrap(func(rail miso.Rail) error {
		if err := sweepAbandoned(rail); err != nil {
			rail.Warnf("Failed to sweep unsaved edits and abandoned Ticket Images on startup: %v", err)
		}
		return nil
	})
	return nil
}

// BootstrapServer starts the app. embeddedConf is the bundled conf.yml; it is loaded as the base
// configuration, then miso reads conf.yml (if present), environment variables and cli args, which
// all override it.
func BootstrapServer(embeddedConf string) {
	// load the bundled config first: it does not mark the config as loaded, so miso still merges
	// the file, environment and cli args on top of it
	if embeddedConf != "" {
		if err := miso.App().Config().LoadConfigFromStr(embeddedConf); err != nil {
			miso.EmptyRail().Fatalf("failed to load embedded conf.yml, %v", err)
		}
	}

	// host static files, the UI is served at '/'
	static.PrepareWebStaticFs()

	// declare http endpoints, jobs/tasks, and other components here
	if err := registerAbandonedImageSweep(
		sqlite.GetDB,
		func() int64 { return time.Now().UnixMilli() },
		miso.ScheduleCron,
		miso.PostServerBootstrap,
	); err != nil {
		miso.EmptyRail().Fatalf("failed to schedule unsaved edit sweep, %v", err)
	}
	if err := registerRecurrenceScheduler(
		sqlite.GetDB,
		func() int64 { return time.Now().UnixMilli() },
		miso.ScheduleCron,
		miso.PostServerBootstrap,
	); err != nil {
		miso.EmptyRail().Fatalf("failed to schedule recurring ticket spawner, %v", err)
	}
	miso.PreServerBootstrap(web.PrepareWebServer)

	var stopAgentChecker func()
	var stopAgentChatEvents func()
	var stopWorkers func()
	miso.AddAsyncShutdownHook(func() {
		if stopAgentChecker != nil {
			stopAgentChecker()
		}
		if stopAgentChatEvents != nil {
			stopAgentChatEvents()
		}
		if stopWorkers != nil {
			stopWorkers()
		}
	})
	miso.PostServerBootstrap(func(rail miso.Rail) error {
		stopAgentChecker = web.StartAgentChecker(rail)
		stopAgentChatEvents = web.StartAgentChatEvents(rail)
		stopWorkers = web.StartWorkers(rail)
		return nil
	})

	// open the frontend page once the server is up
	miso.PostServerBootstrap(func(rail miso.Rail) error {
		if !miso.GetPropBool(config.PropOpenUrl) {
			return nil
		}
		url := openURL(miso.GetPropStr(miso.PropServerHost), miso.GetPropInt(miso.PropServerActualPort))
		time.Sleep(time.Second)
		rail.Infof("Opening %v", url)
		if err := cli.TermOpenUrl(url); err != nil {
			rail.Warnf("Failed to open %v: %v", url, err)
		}
		return nil
	})

	miso.BootstrapServer(os.Args)
}
