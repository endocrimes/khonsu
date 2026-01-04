package telemetry

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew_RequiresExporter(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cfg := Config{
		ServiceName: "test-service",
		// No OTLP or Stdout config
	}

	telem, err := New(ctx, cfg)
	require.Error(t, err)
	require.Nil(t, telem)
	require.Contains(t, err.Error(), "at least one exporter")
}

func TestNew_WithStdoutExporter(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cfg := Config{
		ServiceName: "test-service",
		Stdout:      &StdoutConfig{},
	}

	telem, err := New(ctx, cfg)
	require.NoError(t, err)
	require.NotNil(t, telem)

	// Verify it's functional
	ctx, span := telem.StartSpan(ctx, "test-span")
	require.NotNil(t, span)
	span.End()

	err = telem.Shutdown(ctx)
	require.NoError(t, err)
}
