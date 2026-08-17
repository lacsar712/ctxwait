package wait_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/ctxwait/internal/wait"
)

// TestUntilReturnsOnCancel ensures Until returns ctx.Err() promptly when the
// context is canceled, rather than waiting for the timer to expire.
func TestUntilReturnsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- wait.Until(ctx, time.Hour) }()

	// Give the goroutine time to enter the select, then cancel.
	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Until did not return promptly after cancel")
	}
}

// TestUntilRespectsPreCanceledContext ensures that a context already canceled
// before the call returns immediately with the cancellation error.
func TestUntilRespectsPreCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	err := wait.Until(ctx, time.Hour)
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if elapsed > time.Second {
		t.Fatalf("returned late after %v; should be immediate for a pre-canceled ctx", elapsed)
	}
}

// TestUntilReturnsOnTimeout ensures the normal (non-canceled) path still
// returns nil when the timer fires.
func TestUntilReturnsOnTimeout(t *testing.T) {
	err := wait.Until(context.Background(), 10*time.Millisecond)
	if err != nil {
		t.Fatalf("expected nil on timer expiry, got %v", err)
	}
}

// TestUntilReturnsOnDeadline ensures a context with a deadline shorter than d
// causes Until to return context.DeadlineExceeded.
func TestUntilReturnsOnDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	err := wait.Until(ctx, time.Hour)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}
