package osrs

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type boardServer struct {
	mu    sync.Mutex
	pages []int
	rows  []GroupRankingRow
	last  int
	url   string
}

func newBoardServer(t *testing.T, rows []GroupRankingRow, lastPage int) *boardServer {
	t.Helper()

	srv := &boardServer{rows: rows, last: lastPage}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))

		srv.mu.Lock()
		srv.pages = append(srv.pages, page)
		srv.mu.Unlock()

		_, _ = w.Write([]byte(renderBoardPage(rowsForPage(srv.rows, page), srv.last)))
	}))
	t.Cleanup(server.Close)

	srv.url = server.URL
	return srv
}

func (s *boardServer) client() *GimHiscoreClient {
	return NewGimHiscoreClient(HtmlClientConfig{
		Host:           s.url,
		TimeoutMs:      5000,
		Retries:        0,
		RetryWaitMs:    1,
		RetryMaxWaitMs: 1,
	})
}

func (s *boardServer) requestedPages() []int {
	s.mu.Lock()
	defer s.mu.Unlock()

	pages := make([]int, len(s.pages))
	copy(pages, s.pages)
	return pages
}

func (s *boardServer) wasRequested(page int) bool {
	for _, requested := range s.requestedPages() {
		if requested == page {
			return true
		}
	}
	return false
}

func rowsForPage(rows []GroupRankingRow, page int) []GroupRankingRow {
	if page < 1 {
		return nil
	}

	start := (page - 1) * rankingPageSize
	end := start + rankingPageSize
	if start >= len(rows) {
		return nil
	}
	if end > len(rows) {
		end = len(rows)
	}

	return rows[start:end]
}

func renderBoardPage(rows []GroupRankingRow, lastPage int) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<!-- page=%d -->", lastPage))
	for _, row := range rows {
		sb.WriteString(fmt.Sprintf(
			"<tr class='uc-scroll__table-row' data-test='group-%s'>"+
				"<td class='uc-scroll__table-cell'>%d</td>"+
				"<td class='uc-scroll__table-cell'><a class='uc-scroll__link'>%s</a></td>"+
				"<td class='uc-scroll__table-cell'><span>%d</span></td>"+
				"<td class='uc-scroll__table-cell'>%d</td>"+
				"</tr>",
			row.GroupId, row.Rank, row.Name, row.TotalLevel, row.TotalExperience))
	}
	return sb.String()
}

func buildDistinctBoard(n int) []GroupRankingRow {
	rows := make([]GroupRankingRow, n)
	for i := 0; i < n; i++ {
		rank := i + 1
		rows[i] = GroupRankingRow{
			GroupId:         strconv.Itoa(rank),
			Rank:            rank,
			Name:            fmt.Sprintf("group%d", rank),
			TotalLevel:      1_000_000 - rank,
			TotalExperience: int64(1_000_000_000 - rank),
		}
	}
	return rows
}

func buildTiedBoard(n int) []GroupRankingRow {
	rows := make([]GroupRankingRow, n)
	for i := 0; i < n; i++ {
		rank := i + 1
		rows[i] = GroupRankingRow{
			GroupId:         strconv.Itoa(rank),
			Rank:            rank,
			Name:            fmt.Sprintf("group%d", rank),
			TotalLevel:      5000,
			TotalExperience: 1_000_000,
		}
	}
	return rows
}

func detailForRank(rows []GroupRankingRow, rank int, size int) GroupDetail {
	row := rows[rank-1]
	return GroupDetail{
		GroupId:         row.GroupId,
		Name:            row.Name,
		Size:            size,
		TotalLevel:      row.TotalLevel,
		TotalExperience: row.TotalExperience,
	}
}

func neighbourRanks(neighbours []GroupRankingRow) []int {
	ranks := make([]int, len(neighbours))
	for i, n := range neighbours {
		ranks[i] = n.Rank
	}
	return ranks
}

func containsRank(ranks []int, rank int) bool {
	for _, r := range ranks {
		if r == rank {
			return true
		}
	}
	return false
}

func TestFindGroupStandingMidPageDoesNotFetchAdjacentPages(t *testing.T) {
	rows := buildDistinctBoard(60)
	server := newBoardServer(t, rows, 3)
	client := server.client()

	standing, err := client.FindGroupStanding(t.Context(), GroupModeGroupIronman, detailForRank(rows, 30, 5))
	if err != nil {
		t.Fatalf("expected to find the group, got %v", err)
	}
	if standing.Rank != 30 {
		t.Fatalf("expected rank 30, got %d", standing.Rank)
	}

	ranks := neighbourRanks(standing.Neighbours)
	if len(ranks) != 12 {
		t.Fatalf("expected 12 neighbours (6 either side), got %d: %v", len(ranks), ranks)
	}
	for rank := 24; rank <= 36; rank++ {
		if rank == 30 {
			continue
		}
		if !containsRank(ranks, rank) {
			t.Fatalf("expected rank %d among the neighbours, got %v", rank, ranks)
		}
	}
	if containsRank(ranks, 30) {
		t.Fatal("expected our own row to be excluded from the neighbours")
	}

	if server.wasRequested(3) {
		t.Fatal("expected no fetch of the third page when the window sits entirely inside page 2")
	}
}

func TestFindGroupStandingNearTopOfPageExtendsToPreviousPage(t *testing.T) {
	rows := buildDistinctBoard(80)
	server := newBoardServer(t, rows, 4)
	client := server.client()

	// Rank 42 sits near the top of page 3 (ranks 41-60); the +/-6 window
	// reaches back into page 2 (ranks 21-40).
	standing, err := client.FindGroupStanding(t.Context(), GroupModeGroupIronman, detailForRank(rows, 42, 5))
	if err != nil {
		t.Fatalf("expected to find the group, got %v", err)
	}
	if standing.Rank != 42 {
		t.Fatalf("expected rank 42, got %d", standing.Rank)
	}

	ranks := neighbourRanks(standing.Neighbours)
	for rank := 36; rank <= 48; rank++ {
		if rank == 42 {
			continue
		}
		if !containsRank(ranks, rank) {
			t.Fatalf("expected rank %d among the neighbours, got %v", rank, ranks)
		}
	}

	if !server.wasRequested(2) {
		t.Fatal("expected the window to extend into the previous page")
	}
}

func TestFindGroupStandingNearBottomOfPageExtendsToNextPage(t *testing.T) {
	rows := buildDistinctBoard(80)
	server := newBoardServer(t, rows, 4)
	client := server.client()

	// Rank 59 sits near the bottom of page 3 (ranks 41-60); the +/-6 window
	// reaches forward into page 4 (ranks 61-80).
	standing, err := client.FindGroupStanding(t.Context(), GroupModeGroupIronman, detailForRank(rows, 59, 5))
	if err != nil {
		t.Fatalf("expected to find the group, got %v", err)
	}
	if standing.Rank != 59 {
		t.Fatalf("expected rank 59, got %d", standing.Rank)
	}

	ranks := neighbourRanks(standing.Neighbours)
	for rank := 53; rank <= 65; rank++ {
		if rank == 59 {
			continue
		}
		if !containsRank(ranks, rank) {
			t.Fatalf("expected rank %d among the neighbours, got %v", rank, ranks)
		}
	}

	if !server.wasRequested(4) {
		t.Fatal("expected the window to extend into the next page")
	}
}

func TestFindGroupStandingClampsOnFirstPage(t *testing.T) {
	rows := buildDistinctBoard(80)
	server := newBoardServer(t, rows, 4)
	client := server.client()

	standing, err := client.FindGroupStanding(t.Context(), GroupModeGroupIronman, detailForRank(rows, 3, 5))
	if err != nil {
		t.Fatalf("expected to find the group, got %v", err)
	}

	ranks := neighbourRanks(standing.Neighbours)
	for rank := 1; rank <= 9; rank++ {
		if rank == 3 {
			continue
		}
		if !containsRank(ranks, rank) {
			t.Fatalf("expected rank %d among the neighbours, got %v", rank, ranks)
		}
	}
	if len(ranks) != 8 {
		t.Fatalf("expected the window to clamp at the top of the board, got %d neighbours: %v", len(ranks), ranks)
	}
}

func TestFindGroupStandingClampsOnLastPage(t *testing.T) {
	rows := buildDistinctBoard(80)
	server := newBoardServer(t, rows, 4)
	client := server.client()

	standing, err := client.FindGroupStanding(t.Context(), GroupModeGroupIronman, detailForRank(rows, 78, 5))
	if err != nil {
		t.Fatalf("expected to find the group, got %v", err)
	}

	ranks := neighbourRanks(standing.Neighbours)
	for rank := 72; rank <= 80; rank++ {
		if rank == 78 {
			continue
		}
		if !containsRank(ranks, rank) {
			t.Fatalf("expected rank %d among the neighbours, got %v", rank, ranks)
		}
	}
	if len(ranks) != 8 {
		t.Fatalf("expected the window to clamp at the bottom of the board, got %d neighbours: %v", len(ranks), ranks)
	}
}

func TestFindGroupStandingPopulatesNeighboursWhenFoundThroughTieScan(t *testing.T) {
	rows := buildTiedBoard(60)
	server := newBoardServer(t, rows, 3)
	client := server.client()

	standing, err := client.FindGroupStanding(t.Context(), GroupModeGroupIronman, detailForRank(rows, 50, 5))
	if err != nil {
		t.Fatalf("expected the tie scan to find the group, got %v", err)
	}
	if standing.Rank != 50 {
		t.Fatalf("expected rank 50, got %d", standing.Rank)
	}

	ranks := neighbourRanks(standing.Neighbours)
	for rank := 44; rank <= 56; rank++ {
		if rank == 50 {
			continue
		}
		if !containsRank(ranks, rank) {
			t.Fatalf("expected rank %d among the neighbours, got %v", rank, ranks)
		}
	}
}

func TestHtmlRequestsAreRecordedWithTheirRoute(t *testing.T) {
	rows := buildDistinctBoard(5)
	server := newBoardServer(t, rows, 1)
	client := server.client()

	var mu sync.Mutex
	var routes []string

	original := recordHtmlRequest
	recordHtmlRequest = func(route string, outcome string, duration time.Duration) {
		mu.Lock()
		routes = append(routes, route)
		mu.Unlock()
		original(route, outcome, duration)
	}
	t.Cleanup(func() { recordHtmlRequest = original })

	if _, err := client.GetRankingPage(t.Context(), GroupModeGroupIronman, 5, 1); err != nil {
		t.Fatalf("expected the ranking page fetch to succeed, got %v", err)
	}

	groupServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("Unable to find group"))
	}))
	t.Cleanup(groupServer.Close)
	groupClient := NewGimHiscoreClient(HtmlClientConfig{
		Host:           groupServer.URL,
		TimeoutMs:      5000,
		Retries:        0,
		RetryWaitMs:    1,
		RetryMaxWaitMs: 1,
	})
	if _, err := groupClient.GetGroup(t.Context(), GroupModeGroupIronman, "some group"); err == nil {
		t.Fatal("expected the group lookup to report not found")
	}

	mu.Lock()
	defer mu.Unlock()
	if !containsString(routes, "/group-ironman/ranking") {
		t.Fatalf("expected a recorded request for the ranking route, got %v", routes)
	}
	if !containsString(routes, "/group-ironman/view-group") {
		t.Fatalf("expected a recorded request for the view-group route, got %v", routes)
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func TestFindGroupRankIsAThinWrapperAroundFindGroupStanding(t *testing.T) {
	rows := buildDistinctBoard(60)
	server := newBoardServer(t, rows, 3)
	client := server.client()

	rank, err := client.FindGroupRank(t.Context(), GroupModeGroupIronman, detailForRank(rows, 30, 5))
	if err != nil {
		t.Fatalf("expected to find the group, got %v", err)
	}
	if rank != 30 {
		t.Fatalf("expected rank 30, got %d", rank)
	}
}
