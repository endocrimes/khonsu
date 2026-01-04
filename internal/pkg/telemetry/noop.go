package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

type noopImpl struct {
}

// NewNoop returns a no-op Telemetry implementation that discards all telemetry data.
func NewNoop() Telemetry {
	return &noopImpl{}
}

// Shutdown shuts down the telemetry backend, flushing data to the server as
// necessary.
func (n *noopImpl) Shutdown(_ context.Context) error {
	return nil
}

func (n *noopImpl) StartSpan(ctx context.Context, _ string, _ ...trace.SpanStartOption) (context.Context, trace.Span) {
	return ctx, trace.SpanFromContext(ctx) /* SpanFromContext gives us a noop-span */
}
