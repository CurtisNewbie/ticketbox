package server

import (
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func registerRecurrenceScheduler(
	getDB func() *gorm.DB,
	now func() int64,
	scheduleCron func(miso.Job) error,
	postBootstrap func(...func(miso.Rail) error),
) error {
	runScheduler := func(rail miso.Rail) error {
		return ticket.RunRecurrenceScheduler(rail, getDB(), now())
	}
	if err := scheduleCron(miso.Job{
		Name:       "SpawnRecurringTickets",
		Cron:       miso.CronExprEveryXMin(1),
		LogJobExec: true,
		Run:        runScheduler,
	}); err != nil {
		return err
	}
	postBootstrap(func(rail miso.Rail) error {
		if err := runScheduler(rail); err != nil {
			rail.Warnf("Failed to spawn due recurring tickets on startup: %v", err)
		}
		return nil
	})
	return nil
}
