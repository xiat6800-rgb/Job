package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrCreateFailed = errors.New("create task failed")

type Task struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type TaskStore interface {
	Create(title string) (Task, error)
	Get(id string) (Task, bool)
}

type MemoryTasks struct {
	mu     sync.RWMutex
	tasks  map[string]Task
	nextID int
}

func NewMemoryTasks() *MemoryTasks {
	return &MemoryTasks{tasks: make(map[string]Task)}
}

func (s *MemoryTasks) Create(title string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	task := Task{ID: strconv.Itoa(s.nextID), Title: title}
	s.tasks[task.ID] = task
	return task, nil
}

func (s *MemoryTasks) Get(id string) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[id]
	return task, ok
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func newHandler(store TaskStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		task, ok := store.Get(r.PathValue("id"))
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "task not found"})
			return
		}
		writeJSON(w, http.StatusOK, task)
	})
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || strings.TrimSpace(input.Title) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
			return
		}
		task, err := store.Create(input.Title)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "create task failed"})
			return
		}
		writeJSON(w, http.StatusCreated, task)
	})
	return mux
}

func main() {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           newHandler(NewMemoryTasks()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Println("taskd listening on http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
