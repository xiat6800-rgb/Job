package main

import "testing"

func TestGreeting(t *testing.T) {
	if got := greeting(); got != "hello, go" {
		t.Fatalf("greeting() = %q, want %q", got, "hello, go")
	}
}
