package main

import (
	"strings"
	"testing"
)

func TestLoadCountsAndTop(t *testing.T) {
	counts, err := LoadCounts(strings.NewReader("word,count\ngo,2\ngo,3\npython,4\n"))
	if err != nil {
		t.Fatal(err)
	}
	top := TopEntries(counts, 2)
	if len(top) != 2 || top[0].Word != "go" || top[0].Count != 5 || top[1].Word != "python" {
		t.Fatalf("unexpected top entries: %+v", top)
	}
}

func TestNilSliceAndNilMap(t *testing.T) {
	var items []int
	items = append(items, 1)
	if len(items) != 1 {
		t.Fatal("append to nil slice failed")
	}
	var values map[string]int
	defer func() {
		if recover() == nil {
			t.Fatal("writing to nil map should panic")
		}
	}()
	values["go"] = 1
}
