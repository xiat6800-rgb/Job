package store

import (
	"strings"
	"testing"
)

func TestLoadCSV(t *testing.T) {
	tasks, err := LoadCSV(strings.NewReader("id,priority\nt1,3\nt2,1\n"))
	if err != nil || len(tasks) != 2 || tasks[0].Priority != 3 {
		t.Fatalf("tasks=%+v err=%v", tasks, err)
	}
	if _, err := LoadCSV(strings.NewReader("name\nt1\n")); err == nil {
		t.Fatal("expected header error")
	}
}
