package osrs

import "testing"

// The hardcore board marks groups that have lost a life with an extra class on
// the row. A pattern anchored to the exact class string silently drops them,
// which left the rank search navigating a page with most of its rows invisible.
func TestParseRankingPageKeepsHardcoreDeathRows(t *testing.T) {
	page, err := parseRankingPage(fixture(t, "ranking_hardcore_death_rows.html"))
	if err != nil {
		t.Fatalf("expected the hardcore page to parse, got %v", err)
	}

	if len(page.Rows) != rankingPageSize {
		t.Fatalf("expected all %d rows, got %d", rankingPageSize, len(page.Rows))
	}
}

func TestParseRankingPageRanksStayConsecutiveWithDeathRows(t *testing.T) {
	page, err := parseRankingPage(fixture(t, "ranking_hardcore_death_rows.html"))
	if err != nil {
		t.Fatalf("expected the hardcore page to parse, got %v", err)
	}

	// A gap here means rows are being dropped again, which is what made the
	// binary search unreliable on this board.
	for i := 1; i < len(page.Rows); i++ {
		if page.Rows[i].Rank != page.Rows[i-1].Rank+1 {
			t.Fatalf("rank gap at row %d: %d follows %d", i, page.Rows[i].Rank, page.Rows[i-1].Rank)
		}
	}
}

func TestParseRankingPageReadsDeathRowFields(t *testing.T) {
	page, err := parseRankingPage(fixture(t, "ranking_hardcore_death_rows.html"))
	if err != nil {
		t.Fatalf("expected the hardcore page to parse, got %v", err)
	}

	for _, row := range page.Rows {
		if row.Name == "" {
			t.Fatalf("row at rank %d has no name", row.Rank)
		}
		if row.TotalLevel <= 0 {
			t.Fatalf("row at rank %d has no total level", row.Rank)
		}
	}
}
