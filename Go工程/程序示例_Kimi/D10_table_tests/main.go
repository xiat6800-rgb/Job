package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Entry struct {
	Word  string
	Count int
}

func LoadCounts(reader io.Reader) (map[string]int, error) {
	records := csv.NewReader(reader)
	header, err := records.Read()
	if err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("CSV is empty")
		}
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 2 || strings.TrimSpace(header[0]) != "word" || strings.TrimSpace(header[1]) != "count" {
		return nil, fmt.Errorf("missing required word,count columns")
	}
	counts := make(map[string]int)
	for line := 2; ; line++ {
		record, err := records.Read()
		if err == io.EOF {
			return counts, nil
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if len(record) < 2 {
			return nil, fmt.Errorf("line %d: missing fields", line)
		}
		word := strings.TrimSpace(record[0])
		count, err := strconv.Atoi(strings.TrimSpace(record[1]))
		if word == "" || err != nil || count < 0 {
			return nil, fmt.Errorf("line %d: invalid number %q", line, record[1])
		}
		counts[word] += count
	}
}

func TopEntries(counts map[string]int, limit int) []Entry {
	entries := make([]Entry, 0, len(counts))
	for word, count := range counts {
		entries = append(entries, Entry{Word: word, Count: count})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Count != entries[j].Count {
			return entries[i].Count > entries[j].Count
		}
		return entries[i].Word < entries[j].Word
	})
	if limit < 0 {
		limit = 0
	}
	if len(entries) > limit {
		entries = entries[:limit]
	}
	return entries
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "-file" {
		fmt.Fprintln(stderr, "usage: csv-count -file input.csv")
		return 2
	}
	file, err := os.Open(args[1])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer file.Close()
	counts, err := LoadCounts(file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	for _, entry := range TopEntries(counts, 10) {
		fmt.Fprintf(stdout, "%s=%d\n", entry.Word, entry.Count)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
