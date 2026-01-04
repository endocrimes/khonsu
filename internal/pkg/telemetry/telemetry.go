// Package telemetry provides OpenTelemetry-based observability primitives
// for tracing, metrics, and logging.
package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

// Telemetry provides an interface for observability operations.
type Telemetry interface {
	// StartSpan starts a new Span in the provided context. Callers _MUST_ call
	// `.End()` on the returned Span. Options can be used to add attributes, links,
	// or other span properties at creation time.
	StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span)

	// Shutdown shuts down the telemetry backend, flushing data to the server as
	// necessary.
	Shutdown(ctx context.Context) error
}

// EndSpan conveniently allows for defer-ing the end of a span when using a pre
// defined error variable or named return.
//
// e.g:
//
//	func MyFunc(ctx context.Context) (err error) {
//	    _, span := telemetry.StartSpan(ctx, "span")
//	    defer telemetry.EndSpan(span, &err)
//	    return errors.New("convenient!")
//	}
func EndSpan(span trace.Span, err *error) {
	if err != nil {
		span.RecordError(*err)
	}
	span.End()
}

var _ Telemetry = &otelImpl{}
var _ Telemetry = &noopImpl{}

type ctxKey struct{}

// WithContext returns a new context with the given Telemetry instance attached.
func WithContext(ctx context.Context, t Telemetry) context.Context {
	return context.WithValue(ctx, ctxKey{}, t)
}

// FromContext retrieves the Telemetry instance from the context.
// Returns a noop implementation if no Telemetry is present.
func FromContext(ctx context.Context) Telemetry {
	if t, ok := ctx.Value(ctxKey{}).(Telemetry); ok {
		return t
	}
	return &noopImpl{}
}

// StartSpan starts a new span using the Telemetry instance from the context.
// If no Telemetry is present, a noop span is returned.
// Callers _MUST_ call `.End()` on the returned Span.
//
// Use trace.WithAttributes() to add attributes at span creation:
//
//	ctx, span := telemetry.StartSpan(ctx, "operation",
//	    trace.WithAttributes(attribute.String("key", "value")))
func StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	return FromContext(ctx).StartSpan(ctx, name, opts...)
}
