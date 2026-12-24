package main

import (
	"flag"
	"fmt"
	"sync"
)

type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Add(delta int) {
	c.mu.Lock()
	c.value += delta
	c.mu.Unlock()
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func addConcurrently(counter *Counter, workers, perWorker int) {
	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for i := 0; i < perWorker; i++ {
				counter.Add(1)
			}
		}()
	}
	group.Wait()
}

func runIntentionalRace() int {
	shared := 0
	var group sync.WaitGroup
	for worker := 0; worker < 2; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for i := 0; i < 10000; i++ {
				shared++
			}
		}()
	}
	group.Wait()
	return shared
}

func main() {
	demoRace := flag.Bool("demo-race", false, "intentionally run unsafe code; use with -race and expect a report")
	flag.Parse()
	if *demoRace {
		fmt.Println("unsafe shared counter result (nondeterministic):", runIntentionalRace())
		return
	}
	counter := &Counter{}
	addConcurrently(counter, 8, 1250)
	fmt.Println("safe synchronized counter:", counter.Value())
}
