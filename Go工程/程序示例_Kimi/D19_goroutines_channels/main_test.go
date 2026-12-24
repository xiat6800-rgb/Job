package main

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestPipelineProcessesAllJobs(t *testing.T) {
	results, err := runPipeline(context.Background(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1000 || results[25*25] != 25*25 {
		t.Fatalf("unexpected result count or value: len=%d", len(results))
	}
}

func TestPipelineCancellationAndGoroutineCleanup(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	results, err := runPipeline(ctx, 100000)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	_ = results
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
		if runtime.NumGoroutine() <= before+2 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("possible goroutine leak: before=%d after=%d", before, runtime.NumGoroutine())
}
