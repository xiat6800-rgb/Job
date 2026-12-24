package main

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerPoolResults(t *testing.T) {
	items := make([]int, 100)
	for i := range items {
		items[i] = i
	}
	results, err := runPool(context.Background(), items, 8, 4, func(ctx context.Context, value int) (int, error) {
		return value * value, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, got := range results {
		if got != i*i {
			t.Fatalf("results[%d] = %d, want %d", i, got, i*i)
		}
	}
}

func TestWorkerStuckUntilCancellation(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := runPool(ctx, make([]int, 100), 4, 2, func(ctx context.Context, value int) (int, error) {
		if value == 0 {
			<-ctx.Done()
			return 0, ctx.Err()
		}
		return value, nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want deadline exceeded", err)
	}
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
		if runtime.NumGoroutine() <= before+2 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("goroutines did not exit: before=%d after=%d", before, runtime.NumGoroutine())
}

func TestErrgroupErrorCancelsPeers(t *testing.T) {
	sentinel := errors.New("worker failed")
	items := make([]int, 50)
	for i := range items {
		items[i] = i
	}
	_, err := runPool(context.Background(), items, 4, 4, func(ctx context.Context, value int) (int, error) {
		if value == 1 {
			return 0, sentinel
		}
		<-ctx.Done()
		return 0, ctx.Err()
	})
	if err == nil {
		t.Fatal("expected worker error")
	}
}

func TestRetryLimitAndBackoff(t *testing.T) {
	var attempts atomic.Int32
	err := retry(context.Background(), 4, time.Millisecond, func(context.Context) error {
		attempts.Add(1)
		return errors.New("temporary")
	})
	if err == nil || attempts.Load() != 4 {
		t.Fatalf("err=%v attempts=%d", err, attempts.Load())
	}

	attempts.Store(0)
	err = retry(context.Background(), 4, time.Millisecond, func(context.Context) error {
		if attempts.Add(1) < 3 {
			return errors.New("retry")
		}
		return nil
	})
	if err != nil || attempts.Load() != 3 {
		t.Fatalf("retry success case: err=%v attempts=%d", err, attempts.Load())
	}
}
