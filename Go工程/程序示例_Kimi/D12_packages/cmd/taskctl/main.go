package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"example/goprograms/D12_packages/internal/report"
	"example/goprograms/D12_packages/internal/store"
)

func run(args []string) error {
	flags := flag.NewFlagSet("taskctl", flag.ContinueOnError)
	path := flags.String("file", "tasks.csv", "input CSV")
	limit := flags.Int("limit", 10, "maximum tasks")
	if err := flags.Parse(args); err != nil {
		return err
	}
	file, err := os.Open(*path)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer file.Close()

	tasks, err := store.LoadCSV(file)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report.Top(tasks, *limit))
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
