package initialize

import (
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_otel"
	"github.com/ctfloyd/hazelmere-worker/src/internal/group"
	"github.com/ctfloyd/hazelmere-worker/src/internal/snapshot"
	"github.com/go-co-op/gocron/v2"
)

const (
	snapshotSchedule      = "0 * * * *"
	groupSnapshotSchedule = "30 * * * *"
)

func InitializeScheduler(
	jobMonitor *hz_otel.JobMonitor,
	snapshotUpdater *snapshot.SnapshotUpdaterJob,
	groupSnapshotUpdater *group.GroupSnapshotUpdaterJob,
) gocron.Scheduler {
	scheduler, err := gocron.NewScheduler()
	if err != nil {
		panic(err)
	}

	_, err = scheduler.NewJob(
		gocron.CronJob(snapshotSchedule, false),
		gocron.NewTask(jobMonitor.Wrap("snapshot_updater", snapshotUpdater.Run)),
	)
	if err != nil {
		panic(err)
	}

	_, err = scheduler.NewJob(
		gocron.CronJob(groupSnapshotSchedule, false),
		gocron.NewTask(jobMonitor.Wrap("group_snapshot_updater", groupSnapshotUpdater.Run)),
	)
	if err != nil {
		panic(err)
	}

	return scheduler
}
