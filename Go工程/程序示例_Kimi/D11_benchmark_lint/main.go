// Command benchmark_lint compares map counting and sorting workloads.
package main

import (
	"fmt"
	"sort"
)

type Count struct {
	Word  string
	Value int
}

func CountByMap(words []string) map[string]int {
	counts := make(map[string]int, len(words))
	for _, word := range words {
		counts[word]++
	}
	return counts
}

func RankBySort(counts map[string]int) []Count {
	ranked := make([]Count, 0, len(counts))
	for word, value := range counts {
		ranked = append(ranked, Count{Word: word, Value: value})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Value != ranked[j].Value {
			return ranked[i].Value > ranked[j].Value
		}
		return ranked[i].Word < ranked[j].Word
	})
	return ranked
}

func main() {
	words := []string{"go", "python", "go", "rust", "go", "python"}
	counts := CountByMap(words)
	fmt.Println(RankBySort(counts))
}
