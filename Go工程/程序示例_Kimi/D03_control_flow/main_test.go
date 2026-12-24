package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestFizzBuzz(t *testing.T) {
	want := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
	if got := fizzBuzz(15); !reflect.DeepEqual(got, want) {
		t.Fatalf("fizzBuzz(15) = %v, want %v", got, want)
	}
}

func TestPrimesUpTo(t *testing.T) {
	want := []int{2, 3, 5, 7, 11, 13}
	if got := primesUpTo(14); !reflect.DeepEqual(got, want) {
		t.Fatalf("primesUpTo(14) = %v, want %v", got, want)
	}
}

func TestBinarySearch(t *testing.T) {
	if index, ok := binarySearch([]int{1, 3, 7, 15}, 7); !ok || index != 2 {
		t.Fatalf("index = %d, ok = %v", index, ok)
	}
	if _, ok := binarySearch([]int{1, 3, 7, 15}, 8); ok {
		t.Fatal("unexpected match")
	}
}

func TestRunValidation(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-n", "0"}, &stdout, &stderr); code == 0 {
		t.Fatal("expected non-zero exit code")
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Fatalf("usage not printed: %q", stderr.String())
	}
}

func TestRunUpper(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-n", "3", "-upper"}, &stdout, &stderr); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "1 2 FIZZ") {
		t.Fatalf("unexpected output: %q", stdout.String())
	}
}
