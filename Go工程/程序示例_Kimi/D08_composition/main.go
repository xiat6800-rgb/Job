package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
)

type Storage interface {
	Get(key string) (string, error)
	Put(key, value string) error
}

type MemoryStorage struct {
	values map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{values: make(map[string]string)}
}

func (s *MemoryStorage) Get(key string) (string, error) {
	value, ok := s.values[key]
	if !ok {
		return "", errors.New("key not found")
	}
	return value, nil
}

func (s *MemoryStorage) Put(key, value string) error {
	s.values[key] = value
	return nil
}

type LoggedStorage struct {
	next   Storage
	logger *slog.Logger
}

func (s LoggedStorage) Get(key string) (result string, err error) {
	start := time.Now()
	defer func() { s.logger.Info("storage.get", "key", key, "elapsed", time.Since(start), "error", err) }()
	return s.next.Get(key)
}

func (s LoggedStorage) Put(key, value string) error {
	start := time.Now()
	err := s.next.Put(key, value)
	s.logger.Info("storage.put", "key", key, "elapsed", time.Since(start), "error", err)
	return err
}

type UserID string

func (u UserID) String() string { return "user:" + string(u) }

type ValidationError struct{ Field string }

func (e ValidationError) Error() string { return "invalid field: " + e.Field }

func main() {
	var storage Storage = NewMemoryStorage()
	storage = LoggedStorage{next: storage, logger: slog.New(slog.NewTextHandler(os.Stdout, nil))}
	_ = storage.Put("name", "Ana")
	value, _ := storage.Get("name")

	id := UserID("42")
	err := ValidationError{Field: "age"}
	fmt.Printf("value=%s, id=%v, formatted=%s, quoted=%q\n", value, id, id, id)
	fmt.Printf("Error(): %v, %s, %q\n", err, err, err)
}
