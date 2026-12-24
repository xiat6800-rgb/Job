package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandlerContracts(t *testing.T) {
	handler := newHandler(NewTaskStore(), 30*time.Millisecond, nil)
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{"health 200", http.MethodGet, "/healthz", "", http.StatusOK},
		{"create 201", http.MethodPost, "/tasks", `{"title":"contract test"}`, http.StatusCreated},
		{"get 200", http.MethodGet, "/tasks/1", "", http.StatusOK},
		{"bad json 400", http.MethodPost, "/tasks", `{broken`, http.StatusBadRequest},
		{"unknown field 400", http.MethodPost, "/tasks", `{"title":"x","extra":1}`, http.StatusBadRequest},
		{"trailing json 400", http.MethodPost, "/tasks", `{"title":"x"} {}`, http.StatusBadRequest},
		{"not found 404", http.MethodGet, "/tasks/999", "", http.StatusNotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(test.method, test.path, strings.NewReader(test.body)))
			if recorder.Code != test.want {
				t.Fatalf("status = %d, want %d, body = %s", recorder.Code, test.want, recorder.Body.String())
			}
		})
	}
}

func TestTimeoutBranch(t *testing.T) {
	delay := func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}
	recorder := httptest.NewRecorder()
	newHandler(NewTaskStore(), 20*time.Millisecond, delay).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/tasks/1", nil))
	if recorder.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusGatewayTimeout)
	}
}
