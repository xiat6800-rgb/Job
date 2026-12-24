package main

import (
	"strconv"
	"testing"
)

func TestCountAndRank(t *testing.T) {
	counts := CountByMap([]string{"b", "a", "b"})
	ranked := RankBySort(counts)
	if len(ranked) != 2 || ranked[0].Word != "b" || ranked[0].Value != 2 {
		t.Fatalf("unexpected ranking: %+v", ranked)
	}
}

func BenchmarkCountByMap(b *testing.B) {
	words := benchmarkWords(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CountByMap(words)
	}
}

func BenchmarkRankBySort(b *testing.B) {
	words := benchmarkWords(1000)
	counts := CountByMap(words)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RankBySort(counts)
	}
}

func benchmarkWords(n int) []string {
	words := make([]string, n)
	for i := range words {
		words[i] = "word-" + strconv.Itoa(i%50)
	}
	return words
}
