package osrs

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var ErrRankNotFound = errors.New("group rank could not be determined")

const rankingPageSize = 20

const maxTieScanPages = 4

type GimHiscoreClient struct {
	html *htmlClient
}

func NewGimHiscoreClient(config HtmlClientConfig) *GimHiscoreClient {
	return &GimHiscoreClient{html: newHtmlClient(config)}
}

func (c *GimHiscoreClient) GetGroup(ctx context.Context, mode GroupMode, name string) (GroupDetail, error) {
	target := fmt.Sprintf("%s/%s/group-ironman/view-group?name=%s",
		c.html.config.Host, mode.hiscoreInstance(), url.QueryEscape(name))

	document, err := c.html.get(ctx, target)
	if err != nil {
		return GroupDetail{}, err
	}

	return parseGroupDetail(document)
}

func (c *GimHiscoreClient) GetRankingPage(ctx context.Context, mode GroupMode, groupSize int, page int) (GroupRankingPage, error) {
	target := fmt.Sprintf("%s/%s/group-ironman/?groupSize=%d&page=%d",
		c.html.config.Host, mode.hiscoreInstance(), groupSize, page)

	document, err := c.html.get(ctx, target)
	if err != nil {
		return GroupRankingPage{}, err
	}

	return parseRankingPage(document)
}

func (c *GimHiscoreClient) FindGroupRank(ctx context.Context, mode GroupMode, detail GroupDetail) (rank int, err error) {
	if detail.Size <= 0 {
		return 0, fmt.Errorf("cannot search for a group of size %d", detail.Size)
	}

	requests := 1
	defer func() {
		recordGroupRankSearch(requests, groupRankSearchOutcome(err))
	}()

	first, err := c.GetRankingPage(ctx, mode, detail.Size, 1)
	if err != nil {
		return 0, err
	}
	if len(first.Rows) == 0 {
		return 0, errors.Join(ErrRankNotFound, fmt.Errorf("size %d leaderboard is empty", detail.Size))
	}

	low, high := 1, first.LastPage
	for low <= high {
		middle := low + (high-low)/2

		page, err := c.pageAt(ctx, mode, detail.Size, middle, first, &requests)
		if err != nil {
			return 0, err
		}

		if len(page.Rows) == 0 {
			high = middle - 1
			continue
		}

		if row, ok := findGroup(page.Rows, detail.GroupId); ok {
			return row.Rank, nil
		}

		switch {
		case detail.ranksAbove(page.Rows[0]):
			high = middle - 1
		case detail.ranksBelow(page.Rows[len(page.Rows)-1]):
			low = middle + 1
		default:
			return c.scanNeighbouringPages(ctx, mode, detail, middle, first.LastPage, &requests)
		}
	}

	return 0, errors.Join(ErrRankNotFound,
		fmt.Errorf("group %q (%s) was not found on the size %d leaderboard", detail.Name, detail.GroupId, detail.Size))
}

func groupRankSearchOutcome(err error) string {
	if err == nil {
		return "found"
	}
	if errors.Is(err, ErrRankNotFound) {
		return "not_found"
	}
	return "error"
}

func (c *GimHiscoreClient) scanNeighbouringPages(ctx context.Context, mode GroupMode, detail GroupDetail, middle int, lastPage int, requests *int) (int, error) {
	for distance := 1; distance <= maxTieScanPages; distance++ {
		for _, candidate := range []int{middle - distance, middle + distance} {
			if candidate < 1 || candidate > lastPage {
				continue
			}

			*requests++
			page, err := c.GetRankingPage(ctx, mode, detail.Size, candidate)
			if err != nil {
				return 0, err
			}

			if row, ok := findGroup(page.Rows, detail.GroupId); ok {
				return row.Rank, nil
			}
		}
	}

	return 0, errors.Join(ErrRankNotFound,
		fmt.Errorf("group %q (%s) sits in a tie band wider than %d pages on the size %d leaderboard",
			detail.Name, detail.GroupId, maxTieScanPages, detail.Size))
}

func (c *GimHiscoreClient) pageAt(ctx context.Context, mode GroupMode, groupSize int, page int, first GroupRankingPage, requests *int) (GroupRankingPage, error) {
	if page == 1 {
		return first, nil
	}

	*requests++
	return c.GetRankingPage(ctx, mode, groupSize, page)
}

func findGroup(rows []GroupRankingRow, groupId string) (GroupRankingRow, bool) {
	for _, row := range rows {
		if row.GroupId == groupId {
			return row, true
		}
	}

	return GroupRankingRow{}, false
}

func NormaliseGroupName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

const placeholderGroupName = "group name not set"

func IsPlaceholderGroupName(name string) bool {
	return NormaliseGroupName(name) == placeholderGroupName
}
