package main

import "testing"

func TestExercises(t *testing.T) {
	if got := len(exercises()); got != 15 {
		t.Fatalf("len(exercises()) = %d, want 15", got)
	}
}

func TestRuneCount(t *testing.T) {
	if got := runeCount("Go 语言"); got != 5 {
		t.Fatalf("runeCount() = %d, want 5", got)
	}
}
