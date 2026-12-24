package initialize

import (
	"github.com/ctfloyd/hazelmere-worker/src/internal/group"
	"github.com/ctfloyd/hazelmere-worker/src/internal/snapshot"
	"github.com/go-co-op/gocron/v2"
	"time"
)

func InitializeScheduler(
	snapshotUpdater *snapshot.SnapshotUpdaterJob,
	groupSnapshotUpdater *group.GroupSnapshotUpdaterJob,
) gocron.Scheduler {
	scheduler, err := gocron.NewScheduler()
	if err != nil {
		panic(err)
	}

	topOfNextHour := time.Now().Truncate(time.Hour).Add(1 * time.Hour)
	_, err = scheduler.NewJob(
		gocron.DurationJob(60*time.Minute),
		gocron.NewTask(snapshotUpdater.Run),
		gocron.WithStartAt(gocron.WithStartDateTime(topOfNextHour)),
	)
	if err != nil {
		panic(err)
	}

	_, err = scheduler.NewJob(
		gocron.DurationJob(60*time.Minute),
		gocron.NewTask(groupSnapshotUpdater.Run),
		gocron.WithStartAt(gocron.WithStartDateTime(topOfNextHour.Add(30*time.Minute))),
	)
	if err != nil {
		panic(err)
	}

	return scheduler
}
