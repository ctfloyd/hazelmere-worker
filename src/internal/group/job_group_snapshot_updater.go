package group

import (
	"context"
	"errors"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-worker/src/internal/foundation/monitor"
)

type GroupSnapshotUpdaterJob struct {
	monitor   *monitor.Monitor
	hazelmere *client.Hazelmere
	service   GroupSnapshotService
}

func NewGroupSnapshotUpdaterJob(mon *monitor.Monitor, hazelmere *client.Hazelmere, service GroupSnapshotService) *GroupSnapshotUpdaterJob {
	return &GroupSnapshotUpdaterJob{
		monitor:   mon,
		hazelmere: hazelmere,
		service:   service,
	}
}

func (job *GroupSnapshotUpdaterJob) Run() error {
	ctx, span := job.monitor.StartSpan(context.Background(), "GroupSnapshotUpdaterJob.Run")
	defer span.End()

	job.monitor.Logger().Info(ctx, "Running the group snapshot updater job.")

	response, err := job.hazelmere.Group.GetAllGroups()
	if err != nil {
		job.monitor.Logger().ErrorArgs(ctx, "An error occurred while getting all groups: %v", err)
		return err
	}

	for _, group := range response.Groups {
		if !group.IsTrackingEnabled() {
			job.monitor.Logger().InfoArgs(ctx, "Skipping group %s because tracking is disabled.", group.Name)
			continue
		}

		job.monitor.Logger().InfoArgs(ctx, "Generating snapshot for group: %s (size %d)", group.Name, group.Size)

		snapshot, err := job.service.MakeSnapshot(ctx, group)
		if err != nil {
			if errors.Is(err, ErrGroupNotFound) {
				job.monitor.Logger().WarnArgs(ctx, "Group %s is not on the hiscores; check whether it was renamed.", group.Name)
				continue
			}

			job.monitor.Logger().ErrorArgs(ctx, "Failed to create snapshot for group %s: %v", group.Name, err)
			continue
		}

		job.monitor.Logger().InfoArgs(ctx, "Snapshot created for group %s at rank %d.", group.Name, snapshot.Rank)
	}

	return nil
}
