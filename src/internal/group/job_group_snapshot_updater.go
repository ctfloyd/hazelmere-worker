package group

import (
	"context"
	"errors"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

type GroupSnapshotUpdaterJob struct {
	logger    hz_logger.Logger
	hazelmere *client.Hazelmere
	service   GroupSnapshotService
}

func NewGroupSnapshotUpdaterJob(logger hz_logger.Logger, hazelmere *client.Hazelmere, service GroupSnapshotService) *GroupSnapshotUpdaterJob {
	return &GroupSnapshotUpdaterJob{
		logger:    logger,
		hazelmere: hazelmere,
		service:   service,
	}
}

func (job *GroupSnapshotUpdaterJob) Run() {
	ctx := context.Background()

	job.logger.Info(ctx, "Running the group snapshot updater job.")

	response, err := job.hazelmere.Group.GetAllGroups()
	if err != nil {
		job.logger.ErrorArgs(ctx, "An error occurred while getting all groups: %v", err)
		return
	}

	for _, group := range response.Groups {
		if !group.IsTrackingEnabled() {
			job.logger.InfoArgs(ctx, "Skipping group %s because tracking is disabled.", group.Name)
			continue
		}

		job.logger.InfoArgs(ctx, "Generating snapshot for group: %s (size %d)", group.Name, group.Size)

		snapshot, err := job.service.MakeSnapshot(ctx, group)
		if err != nil {
			if errors.Is(err, ErrGroupNotFound) {
				job.logger.WarnArgs(ctx, "Group %s is not on the hiscores; check whether it was renamed.", group.Name)
				continue
			}

			job.logger.ErrorArgs(ctx, "Failed to create snapshot for group %s: %v", group.Name, err)
			continue
		}

		job.logger.InfoArgs(ctx, "Snapshot created for group %s at rank %d.", group.Name, snapshot.Rank)
	}
}
