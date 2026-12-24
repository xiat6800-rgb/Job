package report

import (
	"sort"

	"example/goprograms/D12_packages/internal/store"
)

func Top(tasks []store.Task, limit int) []store.Task {
	result := append([]store.Task(nil), tasks...)
	sort.Slice(result, func(i, j int) bool {
		if result[i].Priority != result[j].Priority {
			return result[i].Priority > result[j].Priority
		}
		return result[i].ID < result[j].ID
	})
	if limit < 0 {
		limit = 0
	}
	if len(result) > limit {
		result = result[:limit]
	}
	return result
}
