package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

type indexedJob struct {
	index int
	value int
}

type indexedResult struct {
	index int
	value int
}

func runPool(ctx context.Context, items []int, workers, limit int, work func(context.Context, int) (int, error)) ([]int, error) {
	if workers < 1 || limit < 1 {
		return nil, errors.New("workers and limit must be positive")
	}
	if work == nil {
		return nil, errors.New("work function is nil")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan indexedJob)
	results := make(chan indexedResult, len(items))
	semaphore := make(chan struct{}, limit)
	group, groupCtx := errgroup.WithContext(ctx)

	group.Go(func() error {
		defer close(jobs)
		for index, value := range items {
			select {
			case jobs <- indexedJob{index: index, value: value}:
			case <-groupCtx.Done():
				return groupCtx.Err()
			}
		}
		return nil
	})

	for worker := 0; worker < workers; worker++ {
		group.Go(func() error {
			for {
				select {
				case <-groupCtx.Done():
					return groupCtx.Err()
				case job, ok := <-jobs:
					if !ok {
						return nil
					}
					select {
					case semaphore <- struct{}{}:
					case <-groupCtx.Done():
						return groupCtx.Err()
					}
					value, err := work(groupCtx, job.value)
					<-semaphore
					if err != nil {
						return err
					}
					select {
					case results <- indexedResult{index: job.index, value: value}:
					case <-groupCtx.Done():
						return groupCtx.Err()
					}
				}
			}
		})
	}

	err := group.Wait()
	close(results)
	if err != nil {
		return nil, err
	}
	ordered := make([]int, len(items))
	for result := range results {
		ordered[result.index] = result.value
	}
	return ordered, nil
}

func retry(ctx context.Context, maxAttempts int, baseDelay time.Duration, operation func(context.Context) error) error {
	if maxAttempts < 1 {
		return errors.New("maxAttempts must be positive")
	}
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err := operation(ctx)
		if err == nil {
			return nil
		}
		lastErr = err
		if attempt == maxAttempts {
			break
		}
		delay := baseDelay * time.Duration(1<<(min(attempt-1, 10)))
		timer := time.NewTimer(delay)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
	}
	return fmt.Errorf("operation failed after %d attempts: %w", maxAttempts, lastErr)
}

func main() {
	items := make([]int, 100)
	for i := range items {
		items[i] = i
	}
	results, err := runPool(context.Background(), items, 8, 4, func(ctx context.Context, value int) (int, error) {
		return value * 2, ctx.Err()
	})
	fmt.Printf("processed=%d, first=%d, last=%d, err=%v\n", len(results), results[0], results[len(results)-1], err)
}
