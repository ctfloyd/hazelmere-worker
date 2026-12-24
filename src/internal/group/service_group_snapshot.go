package group

import (
	"context"
	"errors"
	"fmt"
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

	resolved := make(map[string]int)

	for _, goal := range response.Goals {
		if goal.Type != api.GroupGoalTypeGroup || goal.IsAchieved() {
			continue
		}

		key := osrs.NormaliseGroupName(goal.TargetGroupName)
		rank, cached := resolved[key]
		if !cached {
			found, err := s.findRankByName(ctx, groupMode(group), group.Size, goal.TargetGroupName)
			if err != nil {
				s.monitor.Logger().WarnArgs(ctx, "Could not locate target group (%s) for goal (%s): %v", goal.TargetGroupName, goal.Id, err)
				continue
			}
			rank = found
			resolved[key] = found
		}

		if rank == goal.TargetGroupRank {
			continue
		}

		if _, err := s.hazelmere.GroupGoal.UpdateTargetGroupRank(goal.Id, rank); err != nil {
			s.monitor.Logger().WarnArgs(ctx, "Could not record target rank for goal (%s): %v", goal.Id, err)
		}
	}

	return nil
}

func (s *groupSnapshotService) findRankByName(ctx context.Context, mode osrs.GroupMode, groupSize int, name string) (int, error) {
	if osrs.IsPlaceholderGroupName(name) {
		return 0, fmt.Errorf("%q is the placeholder for an unnamed group and has no hiscore page", name)
	}

	detail, err := s.gim.GetGroup(ctx, mode, name)
	if err != nil {
		return 0, err
	}

	if detail.Size != groupSize {
		return 0, fmt.Errorf("group %q is size %d, which is a different leaderboard from size %d", name, detail.Size, groupSize)
	}

	return s.gim.FindGroupRank(ctx, mode, detail)
}

func (s *groupSnapshotService) buildSnapshot(ctx context.Context, group api.Group, detail osrs.GroupDetail) api.GroupHiscoreSnapshot {
	rank, err := s.gim.FindGroupRank(ctx, groupMode(group), detail)
	if err != nil {
		s.monitor.Logger().WarnArgs(ctx, "Could not determine rank for group (%s), recording it as unranked: %v", group.Name, err)
		rank = api.UnrankedGroupRank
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
	}
}

func groupMode(group api.Group) osrs.GroupMode {
	if group.IsHardcore() {
		return osrs.GroupModeHardcoreGroupIronman
	}

	return osrs.GroupModeGroupIronman
}
