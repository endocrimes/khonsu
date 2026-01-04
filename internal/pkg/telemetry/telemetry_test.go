package telemetry

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
)

func TestNewNoop(t *testing.T) {
	t.Parallel()

	telem := NewNoop()
	require.NotNil(t, telem)

	ctx := context.Background()
	ctx, span := telem.StartSpan(ctx, "test-span")
	require.NotNil(t, span)
	span.End()

	err := telem.Shutdown(ctx)
	require.NoError(t, err)
}

func TestWithContext(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	telem := NewNoop()

	ctx = WithContext(ctx, telem)
	retrieved := FromContext(ctx)

	require.Equal(t, telem, retrieved)
}

func TestFromContext_ReturnsNoopWhenMissing(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	retrieved := FromContext(ctx)

	require.NotNil(t, retrieved)

	// Verify it's functional (noop)
	_, span := retrieved.StartSpan(ctx, "test")
	require.NotNil(t, span)
	span.End()
}

func TestStartSpan(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	telem := NewNoop()
	ctx = WithContext(ctx, telem)

	ctx, span := StartSpan(ctx, "test-span")
	require.NotNil(t, span)
	require.NotNil(t, ctx)
	span.End()
}

func TestStartSpan_WithAttributes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	telem := NewNoop()
	ctx = WithContext(ctx, telem)

	ctx, span := StartSpan(ctx, "test-span",
		WithAttributes(
			AppAttrString("test.key", "value"),
			AppAttrInt("test.count", 42),
		))
	require.NotNil(t, span)
	require.NotNil(t, ctx)
	span.End()
}

func TestStartSpan_WithoutTelemetryInContext(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Should not panic, returns noop span
	ctx, span := StartSpan(ctx, "test-span")
	require.NotNil(t, span)
	require.NotNil(t, ctx)
	span.End()
}

func TestEndSpan_WithNilError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	telem := NewNoop()
	ctx = WithContext(ctx, telem)

	_, span := StartSpan(ctx, "test-span")

	// Should not panic
	EndSpan(span, nil)
}

func TestEndSpan_WithError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	telem := NewNoop()
	ctx = WithContext(ctx, telem)

	_, span := StartSpan(ctx, "test-span")

	err := errors.New("test error")
	// Should not panic and should record the error
	EndSpan(span, &err)
}

func TestWithAttributes(t *testing.T) {
	t.Parallel()

	opt := WithAttributes(attribute.String("key", "value"))
	require.NotNil(t, opt)
}
