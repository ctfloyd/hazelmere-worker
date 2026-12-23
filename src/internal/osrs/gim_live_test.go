package osrs

import (
	"os"
	"testing"
)

func liveClient(t *testing.T) *GimHiscoreClient {
	t.Helper()

	if os.Getenv("HAZELMERE_LIVE_HISCORE_TESTS") != "1" {
		t.Skip("set HAZELMERE_LIVE_HISCORE_TESTS=1 to run tests against the live hiscores")
	}

	return NewGimHiscoreClient(HtmlClientConfig{
		Host:           "https://secure.runescape.com",
		TimeoutMs:      20000,
		Retries:        2,
		RetryWaitMs:    50,
		RetryMaxWaitMs: 500,
	})
}

func TestLiveFindGroupRankMatchesLeaderboard(t *testing.T) {
	client := liveClient(t)

	const probePage = 700
	page, err := client.GetRankingPage(t.Context(), GroupModeGroupIronman, 5, probePage)
	if err != nil {
		t.Fatalf("could not read leaderboard page %d: %v", probePage, err)
	}
	if len(page.Rows) == 0 {
		t.Fatalf("leaderboard page %d was empty", probePage)
	}

	var expected GroupRankingRow
	for _, row := range page.Rows {
		if !IsPlaceholderGroupName(row.Name) {
			expected = row
			break
		}
	}
	if expected.GroupId == "" {
		t.Fatalf("leaderboard page %d had no named groups to probe", probePage)
	}

	detail, err := client.GetGroup(t.Context(), GroupModeGroupIronman, expected.Name)
	if err != nil {
		t.Fatalf("could not read group %q: %v", expected.Name, err)
	}

	if detail.TotalLevel != expected.TotalLevel {
		t.Fatalf("group page reports total level %d but the board says %d", detail.TotalLevel, expected.TotalLevel)
	}
	if detail.TotalExperience != expected.TotalExperience {
		t.Fatalf("group page reports experience %d but the board says %d", detail.TotalExperience, expected.TotalExperience)
	}

	rank, err := client.FindGroupRank(t.Context(), GroupModeGroupIronman, detail)
	if err != nil {
		t.Fatalf("could not find rank for %q: %v", expected.Name, err)
	}
	if rank != expected.Rank {
		t.Fatalf("expected rank %d for %q, got %d", expected.Rank, expected.Name, rank)
	}
}

func TestLiveGetGroupReportsMissingGroup(t *testing.T) {
	client := liveClient(t)

	if _, err := client.GetGroup(t.Context(), GroupModeGroupIronman, "zzzznotarealgroupzzz"); err == nil {
		t.Fatal("expected an unknown group to be reported as missing")
	}
}

func TestLiveHardcoreBoardIsReadable(t *testing.T) {
	client := liveClient(t)

	page, err := client.GetRankingPage(t.Context(), GroupModeHardcoreGroupIronman, 5, 1)
	if err != nil {
		t.Fatalf("could not read the hardcore leaderboard: %v", err)
	}
	if len(page.Rows) == 0 {
		t.Fatal("expected the hardcore leaderboard to have groups")
	}
}
