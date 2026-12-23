package osrs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()

	bytes, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("could not read fixture %s: %v", name, err)
	}

	return string(bytes)
}

func TestParseRankingPageReadsEveryRow(t *testing.T) {
	page, err := parseRankingPage(fixture(t, "ranking_page_1.html"))
	if err != nil {
		t.Fatalf("expected the captured leaderboard page to parse, got %v", err)
	}

	if len(page.Rows) != rankingPageSize {
		t.Fatalf("expected %d rows per page, got %d", rankingPageSize, len(page.Rows))
	}

	first := page.Rows[0]
	if first.Rank != 1 {
		t.Fatalf("expected the first row to be rank 1, got %d", first.Rank)
	}
	if first.Name != "G0blinslayer" {
		t.Fatalf("unexpected first group name: %q", first.Name)
	}
	if first.GroupId != "19707" {
		t.Fatalf("unexpected group id: %q", first.GroupId)
	}
	if first.TotalLevel != 11880 {
		t.Fatalf("expected total level 11880, got %d", first.TotalLevel)
	}
	if first.TotalExperience != 6160393395 {
		t.Fatalf("expected total experience 6160393395, got %d", first.TotalExperience)
	}
	if !first.Prestiged {
		t.Fatal("expected the prestige marker on the first group")
	}
	if page.Rows[1].Prestiged {
		t.Fatal("expected no prestige marker on a group without the icon")
	}
}

func TestParseRankingPageReadsLastPage(t *testing.T) {
	page, err := parseRankingPage(fixture(t, "ranking_page_1.html"))
	if err != nil {
		t.Fatalf("expected the page to parse, got %v", err)
	}

	if page.LastPage < 100 {
		t.Fatalf("expected a multi-thousand page board, got last page %d", page.LastPage)
	}
}

func TestParseRankingPageIsOrderedByLevelThenExperience(t *testing.T) {
	for _, name := range []string{"ranking_page_1.html", "ranking_page_700.html"} {
		page, err := parseRankingPage(fixture(t, name))
		if err != nil {
			t.Fatalf("expected %s to parse, got %v", name, err)
		}

		for i := 1; i < len(page.Rows); i++ {
			previous, current := page.Rows[i-1], page.Rows[i]

			if current.TotalLevel > previous.TotalLevel {
				t.Fatalf("%s row %d: total level increased down the board (%d after %d)",
					name, i, current.TotalLevel, previous.TotalLevel)
			}
			if current.TotalLevel == previous.TotalLevel && current.TotalExperience > previous.TotalExperience {
				t.Fatalf("%s row %d: experience increased within a level tie (%d after %d)",
					name, i, current.TotalExperience, previous.TotalExperience)
			}
			if current.Rank != previous.Rank+1 {
				t.Fatalf("%s row %d: expected consecutive ranks, got %d after %d",
					name, i, current.Rank, previous.Rank)
			}
		}
	}
}

func TestParseGroupDetail(t *testing.T) {
	detail, err := parseGroupDetail(fixture(t, "group_pid.html"))
	if err != nil {
		t.Fatalf("expected the captured group page to parse, got %v", err)
	}

	if detail.Name != "pid" {
		t.Fatalf("unexpected group name: %q", detail.Name)
	}
	if detail.GroupId != "26019" {
		t.Fatalf("unexpected group id: %q", detail.GroupId)
	}
	if detail.Size != 5 {
		t.Fatalf("expected size 5, got %d", detail.Size)
	}
	if detail.TotalLevel != 11880 {
		t.Fatalf("expected total level 11880, got %d", detail.TotalLevel)
	}
	if len(detail.Members) != 5 {
		t.Fatalf("expected 5 members, got %d", len(detail.Members))
	}
}

func TestParseGroupDetailTotalExperienceMatchesLeaderboard(t *testing.T) {
	detail, err := parseGroupDetail(fixture(t, "group_pid.html"))
	if err != nil {
		t.Fatalf("expected the group page to parse, got %v", err)
	}

	const expectedFromLeaderboardRow = 3354099651
	if detail.TotalExperience != expectedFromLeaderboardRow {
		t.Fatalf("expected summed member experience to match the leaderboard row %d, got %d",
			expectedFromLeaderboardRow, detail.TotalExperience)
	}

	var summed int64
	for _, member := range detail.Members {
		summed += member.Experience
	}
	if summed != detail.TotalExperience {
		t.Fatalf("expected the total to be the sum of members, got %d from %d", detail.TotalExperience, summed)
	}
}

func TestParseGroupDetailReadsMembers(t *testing.T) {
	detail, err := parseGroupDetail(fixture(t, "group_pid.html"))
	if err != nil {
		t.Fatalf("expected the group page to parse, got %v", err)
	}

	byName := make(map[string]GroupMember)
	for _, member := range detail.Members {
		byName[member.RunescapeName] = member
	}

	deli, ok := byName["Deli Cashier"]
	if !ok {
		t.Fatalf("expected a member with a space in their name, got %v", byName)
	}
	if deli.Level != 2376 {
		t.Fatalf("expected level 2376, got %d", deli.Level)
	}
	if deli.Experience != 533499057 {
		t.Fatalf("expected experience 533499057, got %d", deli.Experience)
	}
}

func TestParseGroupDetailReadsSkills(t *testing.T) {
	detail, err := parseGroupDetail(fixture(t, "group_pid.html"))
	if err != nil {
		t.Fatalf("expected the group page to parse, got %v", err)
	}

	if len(detail.Skills) == 0 {
		t.Fatal("expected group-wide skill totals")
	}

	for _, skill := range detail.Skills {
		if skill.Name == "" {
			t.Fatalf("expected every skill to be named, got %+v", skill)
		}
		if skill.Level <= 0 {
			t.Fatalf("expected a positive level for %s, got %d", skill.Name, skill.Level)
		}

		if skill.Experience <= 0 {
			t.Fatalf("expected a positive experience total for %s, got %d", skill.Name, skill.Experience)
		}
	}
}

func TestParseGroupDetailReportsMissingGroup(t *testing.T) {
	_, err := parseGroupDetail(fixture(t, "group_missing.html"))
	if !errors.Is(err, ErrGroupNotFound) {
		t.Fatalf("expected ErrGroupNotFound for an unknown group, got %v", err)
	}
}

func TestParseNumberHandlesThousandsSeparators(t *testing.T) {
	value, err := parseNumber("6,160,393,395")
	if err != nil {
		t.Fatalf("expected a separated figure to parse, got %v", err)
	}
	if value != 6160393395 {
		t.Fatalf("expected 6160393395, got %d", value)
	}

	if _, err := parseNumber("   "); err == nil {
		t.Fatal("expected an empty value to fail rather than parse as zero")
	}
}

func TestDecodeTextUnescapesAndWidensLatin1(t *testing.T) {
	if got := decodeText("don&#039;t"); got != "don't" {
		t.Fatalf("expected HTML entities to be unescaped, got %q", got)
	}

	if got := decodeText("Bj\xf8rn"); got != "Bjørn" {
		t.Fatalf("expected Latin-1 bytes to be widened, got %q", got)
	}
}

func TestRanksAboveAndBelowFollowBoardOrder(t *testing.T) {
	row := GroupRankingRow{TotalLevel: 6633, TotalExperience: 580495630}

	higherLevel := GroupDetail{TotalLevel: 6634, TotalExperience: 1}
	if !higherLevel.ranksAbove(row) || higherLevel.ranksBelow(row) {
		t.Fatal("expected a higher total level to rank above regardless of experience")
	}

	sameLevelMoreXp := GroupDetail{TotalLevel: 6633, TotalExperience: 580495631}
	if !sameLevelMoreXp.ranksAbove(row) {
		t.Fatal("expected more experience at an equal level to rank above")
	}

	tied := GroupDetail{TotalLevel: 6633, TotalExperience: 580495630}
	if tied.ranksAbove(row) || tied.ranksBelow(row) {
		t.Fatal("expected an exact tie to be neither above nor below, so the search scans the tie band")
	}
}
