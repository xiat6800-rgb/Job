package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func fizzBuzz(n int) []string {
	result := make([]string, 0, max(n, 0))
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			result = append(result, "FizzBuzz")
		case i%3 == 0:
			result = append(result, "Fizz")
		case i%5 == 0:
			result = append(result, "Buzz")
		default:
			result = append(result, fmt.Sprint(i))
		}
	}
	return result
}

func primesUpTo(limit int) []int {
	if limit < 2 {
		return nil
	}
	composite := make([]bool, limit+1)
	primes := make([]int, 0)
	for n := 2; n <= limit; n++ {
		if composite[n] {
			continue
		}
		primes = append(primes, n)
		for multiple := n * n; multiple <= limit; multiple += n {
			composite[multiple] = true
		}
	}
	return primes
}

func binarySearch(sortedValues []int, target int) (int, bool) {
	low, high := 0, len(sortedValues)-1
	for low <= high {
		middle := low + (high-low)/2
		switch {
		case sortedValues[middle] < target:
			low = middle + 1
		case sortedValues[middle] > target:
			high = middle - 1
		default:
			return middle, true
		}
	}
	return -1, false
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("control-flow", flag.ContinueOnError)
	flags.SetOutput(stderr)
	n := flags.Int("n", 15, "FizzBuzz length and binary search target")
	upper := flags.Bool("upper", false, "uppercase FizzBuzz output")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "Usage: control-flow [-n positive-number] [-upper]\n")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		flags.Usage()
		return 2
	}
	if *n <= 0 {
		fmt.Fprintln(stderr, "n must be positive")
		flags.Usage()
		return 2
	}

	lines := fizzBuzz(*n)
	if *upper {
		for i := range lines {
			lines[i] = strings.ToUpper(lines[i])
		}
	}
	fmt.Fprintln(stdout, strings.Join(lines, " "))
	fmt.Fprintln(stdout, "primes <= 30:", primesUpTo(30))
	index, ok := binarySearch([]int{1, 3, 7, 15, 21}, *n)
	fmt.Fprintf(stdout, "binary search %d: index=%d found=%v\n", *n, index, ok)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
