package monitor

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type Metrics struct {
	snapshotAttempted metric.Int64Counter
}

func NewMetrics() *Metrics {
	meter := otel.Meter("hazelmere-worker")

	snapshotAttempted, _ := meter.Int64Counter(
		"hazelmere.snapshot.attempted",
		metric.WithDescription("Count of snapshot attempts made by the worker against the OSRS hiscores, labelled by kind and outcome."),
	)

	return &Metrics{snapshotAttempted: snapshotAttempted}
}

func (m *Metrics) RecordSnapshotAttempted(ctx context.Context, kind string, outcome string) {
	m.snapshotAttempted.Add(ctx, 1, metric.WithAttributes(
		attribute.String("kind", kind),
		attribute.String("outcome", outcome),
	))
}
