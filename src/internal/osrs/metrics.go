package osrs

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var htmlRequestDuration = func() metric.Float64Histogram {
	meter := otel.Meter("hazelmere-worker/osrs")
	histogram, _ := meter.Float64Histogram(
		"hazelmere.osrs.html_request.duration",
		metric.WithUnit("ms"),
		metric.WithDescription("Duration of a single HTML GET against the OSRS group ironman hiscores."),
	)
	return histogram
}()

var groupRankSearchRequests = func() metric.Float64Histogram {
	meter := otel.Meter("hazelmere-worker/osrs")
	histogram, _ := meter.Float64Histogram(
		"hazelmere.osrs.group_rank_search.requests",
		metric.WithDescription("Number of ranking-page requests FindGroupRank made for one group, by outcome."),
	)
	return histogram
}()

var recordHtmlRequest = func(route string, outcome string, duration time.Duration) {
	htmlRequestDuration.Record(context.Background(), float64(duration.Milliseconds()), metric.WithAttributes(
		attribute.String("http.route", route),
		attribute.String("outcome", outcome),
	))
}

func recordGroupRankSearch(requests int, outcome string) {
	groupRankSearchRequests.Record(context.Background(), float64(requests), metric.WithAttributes(
		attribute.String("outcome", outcome),
	))
}
