// Package system provides service lifecycle coordination for khonsu processes.
package system

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/endocrimes/khonsu/internal/pkg/telemetry"
	"go.opentelemetry.io/otel/attribute"
	"golang.org/x/sync/errgroup"
)

// CleanupFunc is a function that performs cleanup during shutdown.
type CleanupFunc func(ctx context.Context) error

type cleanupEntry struct {
	name string
	fn   CleanupFunc
}

func (c cleanupEntry) Run(ctx context.Context) error {
	return c.fn(ctx)
}

// System abstracts the useful work that is performed by various components
// within a process as a list of long-lived concurrent "services" (goroutines).
// It coordinates health checks and cleanup/shutdown signaling.
type System struct {
	services []func(context.Context) error
	// healthChecks []HealthCheckable
	cleanups []cleanupEntry
}

// New create a new, empty system.
func New() *System {
	return &System{}
}

// AddService registers a long-running service function to be run by the system.
// Services are started concurrently when Run is called.
func (s *System) AddService(fn func(context.Context) error) {
	s.services = append(s.services, fn)
}

// AddCleanup registers a cleanup function to be called during shutdown.
// Cleanup functions are called in reverse order of registration.
func (s *System) AddCleanup(name string, fn CleanupFunc) {
	s.cleanups = append(s.cleanups, cleanupEntry{name: name, fn: fn})
}

// Run runs all the services added to the system. The context should already have
// a configured Telemetry instance.
//
// Run is blocking and returns when all services have shut down.
// The returned error is from the "first" failed service.
// The terminationDelay is the time waited between receiving a signal and
// cancelling the system context.
func (s *System) Run(ctx context.Context, terminationDelay time.Duration) error {
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		return handleTermination(ctx, terminationDelay)
	})

	for _, f := range s.services {
		g.Go(func() error {
			return f(ctx)
		})
	}

	return g.Wait()
}

// Cleanup runs all registered cleanup functions in reverse order.
func (s *System) Cleanup(ctx context.Context) {
	ctx, span := telemetry.StartSpan(ctx, "system: cleanup",
		telemetry.WithAttributes(
			telemetry.AppAttrInt("cleanups.len", len(s.cleanups)),
		))
	defer span.End()

	for _, cleanup := range slices.Backward(s.cleanups) {
		ctx, span := telemetry.StartSpan(ctx, "system: cleanup_item",
			telemetry.WithAttributes(
				telemetry.AppAttrString("cleanup.name", cleanup.name),
			))
		err := cleanup.Run(ctx)
		span.RecordError(err)
		span.End()
	}
}

// ErrTerminated is used to indicate that the HandleTermination func received a shutdown signal.
var ErrTerminated = errors.New("terminated")

// handleTermination is function that will return ErrTerminated when a signal is received.
// If the context is cancelled it will return nil.
// It is intended to be used with a x/sync/errgroup.WithContext.
func handleTermination(ctx context.Context, delay time.Duration) error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	select {
	case s := <-quit:
		_, span := telemetry.StartSpan(ctx, "termination: shutdown-signal",
			telemetry.WithAttributes(
				attribute.String("shutdown.signal", fmt.Sprintf("%v", s)),
				attribute.String("shutdown.delay", fmt.Sprintf("%v", delay)),
			),
		)
		defer span.End()
		time.Sleep(delay)
		return ErrTerminated
	case <-ctx.Done():
		return nil
	}
}
