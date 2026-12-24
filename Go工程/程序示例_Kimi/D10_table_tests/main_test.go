package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadCountsTableDriven(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    map[string]int
		wantErr bool
	}{
		{name: "valid aggregation", input: "word,count\ngo,2\ngo,3\nrust,1\n", want: map[string]int{"go": 5, "rust": 1}},
		{name: "empty file", input: "", wantErr: true},
		{name: "missing count column", input: "word\ngo\n", wantErr: true},
		{name: "numeric format error", input: "word,count\ngo,many\n", wantErr: true},
		{name: "negative count rejected", input: "word,count\ngo,-1\n", wantErr: true},
		{name: "short row rejected", input: "word,count\ngo\n", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := LoadCounts(strings.NewReader(test.input))
			if (err != nil) != test.wantErr {
				t.Fatalf("LoadCounts() error = %v, wantErr %v", err, test.wantErr)
			}
			if test.want != nil && len(got) != len(test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
			if test.want != nil {
				for key, want := range test.want {
					assertCount(t, got, key, want)
				}
			}
		})
	}
}

func assertCount(t *testing.T, counts map[string]int, key string, want int) {
	t.Helper()
	if got := counts[key]; got != want {
		t.Fatalf("counts[%q] = %d, want %d (input map: %v)", key, got, want, counts)
	}
}

func TestTopEntriesAndRun(t *testing.T) {
	top := TopEntries(map[string]int{"go": 2, "python": 5}, 1)
	if len(top) != 1 || top[0].Word != "python" {
		t.Fatalf("unexpected top: %+v", top)
	}
	if got := TopEntries(map[string]int{"go": 1}, -1); len(got) != 0 {
		t.Fatalf("negative limit should return empty slice: %v", got)
	}

	path := filepath.Join(t.TempDir(), "input.csv")
	if err := os.WriteFile(path, []byte("word,count\ngo,3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-file", path}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "go=3") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("invalid args code = %d", code)
	}
	if code := run([]string{"-file", filepath.Join(path, "missing")}, &stdout, &stderr); code != 1 {
		t.Fatalf("missing file code = %d", code)
	}
}
