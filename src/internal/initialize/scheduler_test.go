package initialize

import (
	"testing"
	"time"

	"github.com/go-co-op/gocron/v2"
)

func nextTwoRuns(t *testing.T, crontab string) []time.Time {
	t.Helper()

	scheduler, err := gocron.NewScheduler()
	if err != nil {
		t.Fatalf("could not build a scheduler: %v", err)
	}
	defer func() { _ = scheduler.Shutdown() }()

	job, err := scheduler.NewJob(gocron.CronJob(crontab, false), gocron.NewTask(func() {}))
	if err != nil {
		t.Fatalf("crontab %q was rejected: %v", crontab, err)
	}

	scheduler.Start()

	runs, err := job.NextRuns(2)
	if err != nil {
		t.Fatalf("could not read the next runs for %q: %v", crontab, err)
	}

	return runs
}

func TestSnapshotSchedulesRunOnTheWallClock(t *testing.T) {
	cases := []struct {
		name    string
		crontab string
		minute  int
	}{
		{"user snapshots on the hour", snapshotSchedule, 0},
		{"group snapshots on the half hour", groupSnapshotSchedule, 30},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			runs := nextTwoRuns(t, test.crontab)

			for _, run := range runs {
				if run.Minute() != test.minute {
					t.Fatalf("expected %q to run at minute %d, got %s", test.crontab, test.minute, run)
				}
				if run.Second() != 0 {
					t.Fatalf("expected %q to run on the minute, got %s", test.crontab, run)
				}
			}

			if gap := runs[1].Sub(runs[0]); gap != time.Hour {
				t.Fatalf("expected %q to repeat hourly, got a gap of %s", test.crontab, gap)
			}
		})
	}
}
