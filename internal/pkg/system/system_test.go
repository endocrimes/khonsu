package system

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()

	sys := New()
	require.NotNil(t, sys)
	require.Empty(t, sys.services)
	require.Empty(t, sys.cleanups)
}

func TestAddService(t *testing.T) {
	t.Parallel()

	sys := New()

	sys.AddService(func(_ context.Context) error {
		return nil
	})

	require.Len(t, sys.services, 1)
}

func TestAddService_Multiple(t *testing.T) {
	t.Parallel()

	sys := New()

	sys.AddService(func(_ context.Context) error { return nil })
	sys.AddService(func(_ context.Context) error { return nil })
	sys.AddService(func(_ context.Context) error { return nil })

	require.Len(t, sys.services, 3)
}

func TestAddCleanup(t *testing.T) {
	t.Parallel()

	sys := New()

	sys.AddCleanup("test-cleanup", func(_ context.Context) error {
		return nil
	})

	require.Len(t, sys.cleanups, 1)
	require.Equal(t, "test-cleanup", sys.cleanups[0].name)
}

func TestAddCleanup_Multiple(t *testing.T) {
	t.Parallel()

	sys := New()

	sys.AddCleanup("cleanup-1", func(_ context.Context) error { return nil })
	sys.AddCleanup("cleanup-2", func(_ context.Context) error { return nil })
	sys.AddCleanup("cleanup-3", func(_ context.Context) error { return nil })

	require.Len(t, sys.cleanups, 3)
}

func TestCleanup_RunsInReverseOrder(t *testing.T) {
	t.Parallel()

	sys := New()
	var order []string

	sys.AddCleanup("first", func(_ context.Context) error {
		order = append(order, "first")
		return nil
	})
	sys.AddCleanup("second", func(_ context.Context) error {
		order = append(order, "second")
		return nil
	})
	sys.AddCleanup("third", func(_ context.Context) error {
		order = append(order, "third")
		return nil
	})

	ctx := context.Background()
	sys.Cleanup(ctx)

	require.Equal(t, []string{"third", "second", "first"}, order)
}

func TestCleanup_ContinuesOnError(t *testing.T) {
	t.Parallel()

	sys := New()
	var callCount atomic.Int32

	sys.AddCleanup("first", func(_ context.Context) error {
		callCount.Add(1)
		return nil
	})
	sys.AddCleanup("second", func(_ context.Context) error {
		callCount.Add(1)
		return errors.New("cleanup error")
	})
	sys.AddCleanup("third", func(_ context.Context) error {
		callCount.Add(1)
		return nil
	})

	ctx := context.Background()
	sys.Cleanup(ctx)

	// All cleanups should be called even if one fails
	require.Equal(t, int32(3), callCount.Load())
}

func TestCleanupEntry_Run(t *testing.T) {
	t.Parallel()

	called := false
	entry := cleanupEntry{
		name: "test",
		fn: func(_ context.Context) error {
			called = true
			return nil
		},
	}

	err := entry.Run(context.Background())
	require.NoError(t, err)
	require.True(t, called)
}

func TestCleanupEntry_Run_ReturnsError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")
	entry := cleanupEntry{
		name: "test",
		fn: func(_ context.Context) error {
			return expectedErr
		},
	}

	err := entry.Run(context.Background())
	require.Equal(t, expectedErr, err)
}
