// Package store loads task data from external formats.
package store

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Task is a task with a stable identifier and numeric priority.
type Task struct {
	ID       string
	Priority int
}

// LoadCSV parses and validates id,priority records.
func LoadCSV(reader io.Reader) ([]Task, error) {
	records := csv.NewReader(reader)
	header, err := records.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 2 || strings.TrimSpace(header[0]) != "id" || strings.TrimSpace(header[1]) != "priority" {
		return nil, fmt.Errorf("CSV header must be id,priority")
	}
	tasks := make([]Task, 0)
	for line := 2; ; line++ {
		record, err := records.Read()
		if err == io.EOF {
			return tasks, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read line %d: %w", line, err)
		}
		if len(record) < 2 {
			return nil, fmt.Errorf("line %d: missing fields", line)
		}
		id := strings.TrimSpace(record[0])
		priority, err := strconv.Atoi(strings.TrimSpace(record[1]))
		if id == "" || err != nil {
			return nil, fmt.Errorf("line %d: invalid task", line)
		}
		tasks = append(tasks, Task{ID: id, Priority: priority})
	}
}
