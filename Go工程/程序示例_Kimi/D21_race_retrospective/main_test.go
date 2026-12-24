package main

import "testing"

func TestCounterConcurrent(t *testing.T) {
	counter := &Counter{}
	addConcurrently(counter, 8, 1250)
	if got := counter.Value(); got != 10000 {
		t.Fatalf("counter = %d, want 10000", got)
	}
}
