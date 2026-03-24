package util

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentRunner_Success(t *testing.T) {
	var sum atomic.Int32
	runnerFunc := func(ctx context.Context, item int) error {
		sum.Add(int32(item))
		return nil
	}

	runner := NewConcurrentRunner("test-success", 3, runnerFunc)
	input := []int{1, 2, 3, 4, 5}

	err := runner.Run(context.Background(), input)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if sum.Load() != 15 {
		t.Errorf("Expected sum to be 15, got %d", sum.Load())
	}
}

func TestConcurrentRunner_ConcurrencyLevel(t *testing.T) {
	var currentWorkers atomic.Int32
	var maxWorkers atomic.Int32
	var mu sync.Mutex

	runnerFunc := func(ctx context.Context, item int) error {
		current := currentWorkers.Add(1)

		mu.Lock()
		if current > maxWorkers.Load() {
			maxWorkers.Store(current)
		}
		mu.Unlock()

		time.Sleep(50 * time.Millisecond) // Ensure overlap
		currentWorkers.Add(-1)
		return nil
	}

	concurrency := 2
	runner := NewConcurrentRunner("test-concurrency", concurrency, runnerFunc)
	input := []int{1, 2, 3, 4, 5, 6}

	err := runner.Run(context.Background(), input)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if maxWorkers.Load() > int32(concurrency) {
		t.Errorf("Expected max workers to be <= %d, got %d", concurrency, maxWorkers.Load())
	}
}

// Note: Testing panic and log.Fatalf in concurrentJob is tricky because log.Fatalf exits the entire process.
// For a complete robust implementation, concurrentJob should probably return errors instead of using log.Fatalf.
// We will test a modified version if the implementation changes to return errors.

// Temporary mock to show how an error returning runner could be tested if implemented.
func TestConcurrentRunner_WithCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var processedCount atomic.Int32

	runnerFunc := func(ctx context.Context, item int) error {
		select {
		case <-ctx.Done():
			// Instead of returning error which causes log.Fatalf and test failure,
			// we just return nil here to simulate a graceful stop.
			return nil
		default:
			processedCount.Add(1)
			if item == 3 {
				cancel() // simulate an early exit
			}
			time.Sleep(10 * time.Millisecond)
			return nil
		}
	}

	runner := NewConcurrentRunner("test-cancel", 2, runnerFunc)
	input := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// It should still wait and return nil since our Run ignores inner runner errors (calls log.Fatalf)
	// But because of cancel, context aware runners will stop processing
	_ = runner.Run(ctx, input)

	if processedCount.Load() == int32(len(input)) {
		t.Errorf("Expected early exit, but processed all items")
	}
}
