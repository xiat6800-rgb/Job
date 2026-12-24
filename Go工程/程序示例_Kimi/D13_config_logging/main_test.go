package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestConfigPrecedence(t *testing.T) {
	env := map[string]string{"TASKD_PORT": "9000", "TASKD_LOG_LEVEL": "WARN"}
	lookup := func(key string) (string, bool) { value, ok := env[key]; return value, ok }
	cfg, err := LoadConfig([]string{"-port", "9100"}, lookup)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9100 || cfg.LogLevel != "WARN" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	cfg, err = LoadConfig([]string{"-v"}, lookup)
	if err != nil || cfg.LogLevel != "DEBUG" {
		t.Fatalf("verbose config: %+v err=%v", cfg, err)
	}
}

func TestConfigValidation(t *testing.T) {
	_, err := LoadConfig(nil, func(key string) (string, bool) {
		if key == "TASKD_PORT" {
			return "not-a-number", true
		}
		return "", false
	})
	if err == nil || !strings.Contains(err.Error(), "TASKD_PORT") {
		t.Fatalf("expected field-specific error, got %v", err)
	}
	if _, err := LoadConfig([]string{"-port", "70000"}, func(string) (string, bool) { return "", false }); err == nil {
		t.Fatal("expected port range error")
	}
}

func TestJSONLogging(t *testing.T) {
	var output bytes.Buffer
	writeStartupLog(&output, Config{Port: 8080, LogLevel: "DEBUG"})
	lines := bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n"))
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSON lines, got %d", len(lines))
	}
	for _, line := range lines {
		var record map[string]any
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
	}
}
