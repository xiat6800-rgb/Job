package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestGracefulShutdownDrainsRequest(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		timer := time.NewTimer(150 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-timer.C:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("completed"))
		case <-r.Context().Done():
		}
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: mux, ReadHeaderTimeout: time.Second}
	ctx, cancel := context.WithCancel(context.Background())
	serveErr := make(chan error, 1)
	go func() { serveErr <- serve(ctx, server, listener, 2*time.Second) }()

	responseCh := make(chan string, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String() + "/slow")
		if err != nil {
			responseCh <- err.Error()
			return
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		responseCh <- string(body)
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case got := <-responseCh:
		if got != "completed" {
			t.Fatalf("in-flight response = %q, want completed", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("in-flight request was not drained")
	}
	if err := <-serveErr; err != nil {
		t.Fatalf("serve returned %v", err)
	}
}

func TestTaskStore(t *testing.T) {
	store := NewTaskStore()
	created := store.Add("learn")
	if got, ok := store.Get(created.ID); !ok || got.Title != "learn" {
		t.Fatalf("Get = %+v, %v", got, ok)
	}
}
