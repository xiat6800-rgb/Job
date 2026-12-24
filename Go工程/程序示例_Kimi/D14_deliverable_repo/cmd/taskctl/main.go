// Command taskctl prints prioritized tasks from a CSV file.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"example/goprograms/D14_deliverable_repo/internal/report"
	"example/goprograms/D14_deliverable_repo/internal/store"
)

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("taskctl", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("file", "D14_deliverable_repo/tasks.csv", "input CSV")
	limit := flags.Int("limit", 10, "maximum tasks to print")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	file, err := os.Open(*path)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = file.Close() }()
	tasks, err := store.LoadCSV(file)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	if err := json.NewEncoder(stdout).Encode(report.Top(tasks, *limit)); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
