package osrs

import (
	"context"
	"errors"
	"fmt"
)

var ErrRankUnoccupied = errors.New("no group occupies that rank")

func (c *GimHiscoreClient) GetGroupAtRank(ctx context.Context, mode GroupMode, groupSize int, rank int) (GroupRankingRow, error) {
	if rank < 1 {
		return GroupRankingRow{}, fmt.Errorf("rank must be positive, got %d", rank)
	}

	page := ((rank - 1) / rankingPageSize) + 1

	result, err := c.GetRankingPage(ctx, mode, groupSize, page)
	if err != nil {
		return GroupRankingRow{}, err
	}

	for _, row := range result.Rows {
		if row.Rank == rank {
			return row, nil
		}
	}

	return GroupRankingRow{}, errors.Join(ErrRankUnoccupied,
		fmt.Errorf("rank %d was not on page %d of the size %d leaderboard", rank, page, groupSize))
}
