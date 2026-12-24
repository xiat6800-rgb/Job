package store

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Task struct {
	ID       string
	Priority int
}

func LoadCSV(reader io.Reader) ([]Task, error) {
	records := csv.NewReader(reader)
	header, err := records.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 2 || strings.TrimSpace(header[0]) != "id" || strings.TrimSpace(header[1]) != "priority" {
		return nil, fmt.Errorf("header must be id,priority")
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
		priority, err := strconv.Atoi(strings.TrimSpace(record[1]))
		id := strings.TrimSpace(record[0])
		if id == "" || err != nil {
			return nil, fmt.Errorf("line %d: invalid id or priority", line)
		}
		tasks = append(tasks, Task{ID: id, Priority: priority})
	}
}
