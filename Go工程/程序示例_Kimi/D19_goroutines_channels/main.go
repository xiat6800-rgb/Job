package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

func runPipeline(ctx context.Context, total int) (map[int]int, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := make(chan int)
	results := make(chan int)

	go func() {
		defer close(jobs)
		for i := 0; i < total; i++ {
			select {
			case jobs <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	var workers sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					select {
					case results <- job * job:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}
	go func() {
		workers.Wait()
		close(results)
	}()

	values := make(map[int]int)
	for {
		select {
		case square, ok := <-results:
			if !ok {
				return values, nil
			}
			values[square] = square
		case <-ctx.Done():
			for range results {
			}
			return values, ctx.Err()
		}
	}
}

func main() {
	results, err := runPipeline(context.Background(), 1000)
	fmt.Printf("processed=%d, square(25)=%d, error=%v\n", len(results), results[625], err)
	fmt.Println("cancel error recognized:", errors.Is(err, context.Canceled))
}
