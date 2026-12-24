package store

import (
	"strings"
	"testing"
)

func TestLoadCSV(t *testing.T) {
	tasks, err := LoadCSV(strings.NewReader("id,priority\na,2\nb,5\n"))
	if err != nil || len(tasks) != 2 || tasks[1].Priority != 5 {
		t.Fatalf("tasks=%v err=%v", tasks, err)
	}
	if _, err := LoadCSV(strings.NewReader("id\na\n")); err == nil {
		t.Fatal("expected missing-column error")
	}
}
