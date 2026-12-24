package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestLoggedStorageComposition(t *testing.T) {
	var logs bytes.Buffer
	storage := LoggedStorage{
		next:   NewMemoryStorage(),
		logger: slog.New(slog.NewJSONHandler(&logs, nil)),
	}
	if err := storage.Put("language", "Go"); err != nil {
		t.Fatal(err)
	}
	value, err := storage.Get("language")
	if err != nil || value != "Go" {
		t.Fatalf("Get = %q, %v", value, err)
	}
	if !strings.Contains(logs.String(), "storage.put") || !strings.Contains(logs.String(), "storage.get") {
		t.Fatalf("missing method logs: %s", logs.String())
	}
}

func TestFormattingInterfaces(t *testing.T) {
	id := UserID("7")
	err := ValidationError{Field: "name"}
	if id.String() != "user:7" || err.Error() != "invalid field: name" {
		t.Fatal("String or Error method mismatch")
	}
}
