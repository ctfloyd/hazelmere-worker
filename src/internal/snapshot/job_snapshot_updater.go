package snapshot

import (
	"context"
	"fmt"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-worker/src/internal/foundation/monitor"
)

type SnapshotUpdaterJob struct {
	monitor         *monitor.Monitor
	hazelmere       *client.Hazelmere
	snapshotService SnapshotService
}

func NewSnapshotUpdaterJob(mon *monitor.Monitor, hazelmere *client.Hazelmere, snapshotService SnapshotService) *SnapshotUpdaterJob {
	return &SnapshotUpdaterJob{
		monitor:         mon,
		hazelmere:       hazelmere,
		snapshotService: snapshotService,
	}
}

func (job *SnapshotUpdaterJob) Run() error {
	ctx, span := job.monitor.StartSpan(context.Background(), "SnapshotUpdaterJob.Run")
	defer span.End()

	job.monitor.Logger().Info(ctx, "Running the snapshot updater job.")

	usersResponse, err := job.hazelmere.User.GetAllUsers()
	if err != nil {
		job.monitor.Logger().ErrorArgs(ctx, "An error occurred while getting all users: %v", err)
		return fmt.Errorf("failed to get all users: %w", err)
	}

	for _, user := range usersResponse.Users {
		if user.IsTrackingEnabled() {
			job.monitor.Logger().InfoArgs(ctx, "Generating snapshot for user: %s", user.RunescapeName)

			_, err := job.snapshotService.MakeSnapshot(user)
			if err != nil {
				job.monitor.Logger().ErrorArgs(ctx, "Failed to create snapshot for user %v: %v.", user, err)
			} else {
				job.monitor.Logger().Info(ctx, "Snapshot created successfully!")
			}
		} else {
			job.monitor.Logger().InfoArgs(ctx, "Skipping generating snapshot for user: "+user.RunescapeName+" because tracking is disabled.")
		}
	}

	return nil
}
