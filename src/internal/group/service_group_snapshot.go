package group

import (
	"context"
	"errors"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-worker/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-worker/src/internal/osrs"
)

var ErrGroupSnapshotService = errors.New("group snapshot service error")
var ErrGroupNotFound = errors.New("group not found")

type GroupSnapshotService interface {
	MakeSnapshotForGroup(ctx context.Context, groupId string) (api.GroupHiscoreSnapshot, error)
	MakeSnapshot(ctx context.Context, group api.Group) (api.GroupHiscoreSnapshot, error)
	RefreshGoalTargetRanks(ctx context.Context, group api.Group) error
}

type groupSnapshotService struct {
	monitor   *monitor.Monitor
	gim       *osrs.GimHiscoreClient
	hazelmere *client.Hazelmere
}

func NewGroupSnapshotService(mon *monitor.Monitor, gim *osrs.GimHiscoreClient, hazelmere *client.Hazelmere) GroupSnapshotService {
	return &groupSnapshotService{
		monitor:   mon,
		gim:       gim,
		hazelmere: hazelmere,
	}
}

func (s *groupSnapshotService) MakeSnapshotForGroup(ctx context.Context, groupId string) (api.GroupHiscoreSnapshot, error) {
	response, err := s.hazelmere.Group.GetGroupById(groupId)
	if err != nil {
		if errors.Is(err, client.ErrGroupNotFound) {
			return api.GroupHiscoreSnapshot{}, ErrGroupNotFound
		}
		return api.GroupHiscoreSnapshot{}, errors.Join(ErrGroupSnapshotService, err)
	}

	return s.MakeSnapshot(ctx, response.Group)
}

func (s *groupSnapshotService) MakeSnapshot(ctx context.Context, group api.Group) (api.GroupHiscoreSnapshot, error) {
	if err := s.RefreshGoalTargetRanks(ctx, group); err != nil {
		s.monitor.Logger().WarnArgs(ctx, "Could not refresh goal target ranks for group (%s): %v", group.Name, err)
	}

	detail, err := s.gim.GetGroup(ctx, groupMode(group), group.Name)
	if err != nil {
		if errors.Is(err, osrs.ErrGroupNotFound) {
			s.monitor.Metrics().RecordSnapshotAttempted(ctx, "group", "not_found")
			return api.GroupHiscoreSnapshot{}, ErrGroupNotFound
		}
		s.monitor.Metrics().RecordSnapshotAttempted(ctx, "group", "error")
		return api.GroupHiscoreSnapshot{}, errors.Join(ErrGroupSnapshotService, err)
	}

	snapshot := s.buildSnapshot(ctx, group, detail)

	response, err := s.hazelmere.GroupSnapshot.CreateSnapshot(group.Id, api.CreateGroupSnapshotRequest{Snapshot: snapshot})
	if err != nil {
		s.monitor.Metrics().RecordSnapshotAttempted(ctx, "group", "error")
		return api.GroupHiscoreSnapshot{}, errors.Join(ErrGroupSnapshotService, err)
	}

	s.monitor.Metrics().RecordSnapshotAttempted(ctx, "group", "success")
	return response.Snapshot, nil
}

func (s *groupSnapshotService) RefreshGoalTargetRanks(ctx context.Context, group api.Group) error {
	response, err := s.hazelmere.GroupGoal.GetGoalsForGroup(group.Id)
	if err != nil {
		return err
	}

	rivals := make(map[string]osrs.GroupDetail)
	holders := make(map[int]osrs.GroupRankingRow)

	for _, goal := range response.Goals {
		if goal.IsAchieved() {
			continue
		}

		switch goal.Type {
		case api.GroupGoalTypeGroup:
			s.refreshRivalTarget(ctx, group, goal, rivals)
		default:
			s.refreshPositionTarget(ctx, group, goal, holders)
		}
	}

	return nil
}

func (s *groupSnapshotService) refreshRivalTarget(ctx context.Context, group api.Group, goal api.GroupGoal, cache map[string]osrs.GroupDetail) {
	key := osrs.NormaliseGroupName(goal.TargetGroupName)

	rival, cached := cache[key]
	if !cached {
		if osrs.IsPlaceholderGroupName(goal.TargetGroupName) {
			s.monitor.Logger().WarnArgs(ctx, "Goal (%s) targets the unnamed-group placeholder, which has no hiscore page.", goal.Id)
			return
		}

		found, err := s.gim.GetGroup(ctx, groupMode(group), goal.TargetGroupName)
		if err != nil {
			s.monitor.Logger().WarnArgs(ctx, "Could not read target group (%s) for goal (%s): %v", goal.TargetGroupName, goal.Id, err)
			return
		}
		if found.Size != group.Size {
			s.monitor.Logger().WarnArgs(ctx, "Target group (%s) is size %d, a different leaderboard from size %d.", goal.TargetGroupName, found.Size, group.Size)
			return
		}
		rival = found
		cache[key] = found
	}

	rank, err := s.gim.FindGroupRank(ctx, groupMode(group), rival)
	if err != nil {
		s.monitor.Logger().WarnArgs(ctx, "Could not locate target group (%s) for goal (%s): %v", goal.TargetGroupName, goal.Id, err)
		return
	}

	if rank == goal.TargetGroupRank && rival.Name == goal.TargetHolderName && rival.TotalLevel == goal.TargetHolderTotalLevel {
		return
	}

	s.recordTarget(ctx, goal, api.UpdateGroupGoalTargetRequest{
		TargetGroupRank:        rank,
		TargetHolderName:       rival.Name,
		TargetHolderTotalLevel: rival.TotalLevel,
	})
}

func (s *groupSnapshotService) refreshPositionTarget(ctx context.Context, group api.Group, goal api.GroupGoal, cache map[int]osrs.GroupRankingRow) {
	if goal.TargetRank < 1 {
		return
	}

	holder, cached := cache[goal.TargetRank]
	if !cached {
		found, err := s.gim.GetGroupAtRank(ctx, groupMode(group), group.Size, goal.TargetRank)
		if err != nil {
			s.monitor.Logger().WarnArgs(ctx, "Could not read the group at rank %d for goal (%s): %v", goal.TargetRank, goal.Id, err)
			return
		}
		holder = found
		cache[goal.TargetRank] = found
	}

	if holder.Name == goal.TargetHolderName && holder.TotalLevel == goal.TargetHolderTotalLevel {
		return
	}

	s.recordTarget(ctx, goal, api.UpdateGroupGoalTargetRequest{
		TargetHolderName:       holder.Name,
		TargetHolderTotalLevel: holder.TotalLevel,
	})
}

func (s *groupSnapshotService) recordTarget(ctx context.Context, goal api.GroupGoal, request api.UpdateGroupGoalTargetRequest) {
	if _, err := s.hazelmere.GroupGoal.UpdateTarget(goal.Id, request); err != nil {
		s.monitor.Logger().WarnArgs(ctx, "Could not record target for goal (%s): %v", goal.Id, err)
	}
}

func (s *groupSnapshotService) buildSnapshot(ctx context.Context, group api.Group, detail osrs.GroupDetail) api.GroupHiscoreSnapshot {
	rank := api.UnrankedGroupRank
	var neighbours []api.GroupNeighbour

	standing, err := s.gim.FindGroupStanding(ctx, groupMode(group), detail)
	if err != nil {
		s.monitor.Logger().WarnArgs(ctx, "Could not determine rank for group (%s), recording it as unranked: %v", group.Name, err)
	} else {
		rank = standing.Rank
		neighbours = make([]api.GroupNeighbour, 0, len(standing.Neighbours))
		for _, neighbour := range standing.Neighbours {
			neighbours = append(neighbours, api.GroupNeighbour{
				Rank:            neighbour.Rank,
				Name:            neighbour.Name,
				TotalLevel:      neighbour.TotalLevel,
				TotalExperience: neighbour.TotalExperience,
			})
		}
	}

	members := make([]api.GroupMemberSnapshot, 0, len(detail.Members))
	for _, member := range detail.Members {
		members = append(members, api.GroupMemberSnapshot{
			RunescapeName: member.RunescapeName,
			Level:         member.Level,
			Experience:    member.Experience,
		})
	}

	skills := make([]api.GroupSkillSnapshot, 0, len(detail.Skills))
	for _, skill := range detail.Skills {
		skills = append(skills, api.GroupSkillSnapshot{
			ActivityType: api.ActivityTypeFromValue(toActivityTypeValue(skill.Name)),
			Name:         skill.Name,
			Level:        skill.Level,
			Experience:   skill.Experience,
		})
	}

	return api.GroupHiscoreSnapshot{
		GroupId:         group.Id,
		Rank:            rank,
		TotalLevel:      detail.TotalLevel,
		TotalExperience: detail.TotalExperience,
		Members:         members,
		Skills:          skills,
		Neighbours:      neighbours,
	}
}

func groupMode(group api.Group) osrs.GroupMode {
	if group.IsHardcore() {
		return osrs.GroupModeHardcoreGroupIronman
	}

	return osrs.GroupModeGroupIronman
}
