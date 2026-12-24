package osrs

import "testing"

func TestGroupAtRankPageMath(t *testing.T) {
	cases := map[int]int{1: 1, 20: 1, 21: 2, 300: 15, 341: 18, 350: 18, 360: 18, 361: 19}

	for rank, want := range cases {
		if got := ((rank - 1) / rankingPageSize) + 1; got != want {
			t.Fatalf("rank %d should be on page %d, got %d", rank, want, got)
		}
	}
}

func TestGroupAtRankFindsHolderInFixture(t *testing.T) {
	page, err := parseRankingPage(fixture(t, "ranking_hardcore_death_rows.html"))
	if err != nil {
		t.Fatalf("expected the fixture to parse, got %v", err)
	}

	// Page 13 covers ranks 241-260; rank 250 sits on a death row, which is
	// exactly the case the old parser dropped.
	var found *GroupRankingRow
	for i := range page.Rows {
		if page.Rows[i].Rank == 250 {
			found = &page.Rows[i]
		}
	}

	if found == nil {
		t.Fatal("expected rank 250 to be present on the page")
	}
	if found.Name == "" || found.TotalLevel <= 0 {
		t.Fatalf("expected a usable holder, got %+v", *found)
	}
}
