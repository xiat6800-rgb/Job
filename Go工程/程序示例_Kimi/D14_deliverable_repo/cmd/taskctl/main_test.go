package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-file", "../../tasks.csv", "-limit", "1"}, &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), "ship-service") {
		t.Fatalf("code=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}
