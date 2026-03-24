package util

import (
	"context"
	"testing"
	"time"
)

func TestRateLimiter_Wait(t *testing.T) {
	// Create a limiter that allows 10 events per second, burst of 1
	limiter := NewRateLimiter(10, 1)

	ctx := context.Background()

	start := time.Now()

	// Perform 5 operations
	for i := 0; i < 5; i++ {
		err := limiter.Wait(ctx)
		if err != nil {
			t.Fatalf("Unexpected error from Wait: %v", err)
		}
	}

	elapsed := time.Since(start)

	// Since rate is 10/s, 5 operations (after the first immediate one) should take roughly:
	// 4 * 100ms = 400ms
	// Allow some small buffer for execution time
	if elapsed < 350*time.Millisecond {
		t.Errorf("Rate limiter did not throttle enough, elapsed time: %v", elapsed)
	}
}

func TestRateLimiter_Cancel(t *testing.T) {
	limiter := NewRateLimiter(1, 1)

	ctx, cancel := context.WithCancel(context.Background())

	// Consume the initial token
	err := limiter.Wait(ctx)
	if err != nil {
		t.Fatalf("Unexpected error on first wait: %v", err)
	}

	// Cancel the context in the background before the next token is available
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	// This should block until canceled (because next token is 1s away)
	err = limiter.Wait(ctx)
	if err == nil {
		t.Fatal("Expected an error due to context cancellation, got nil")
	}
}
