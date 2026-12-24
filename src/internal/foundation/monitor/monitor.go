package monitor

import (
	"context"

	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type Monitor struct {
	tracer  trace.Tracer
	logger  hz_logger.Logger
	metrics *Metrics
}

func New(logger hz_logger.Logger) *Monitor {
	return &Monitor{
		tracer:  otel.Tracer("hazelmere-worker"),
		logger:  logger,
		metrics: NewMetrics(),
	}
}

func (m *Monitor) Tracer() trace.Tracer {
	return m.tracer
}

func (m *Monitor) Logger() hz_logger.Logger {
	return m.logger
}

func (m *Monitor) Metrics() *Metrics {
	return m.metrics
}

func (m *Monitor) StartSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return m.tracer.Start(ctx, name)
}
