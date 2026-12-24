package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type failingStore struct{}

func (failingStore) Create(string) (Task, error) { return Task{}, ErrCreateFailed }
func (failingStore) Get(string) (Task, bool)     { return Task{}, false }

func TestRoutesAndStatusCodes(t *testing.T) {
	handler := newHandler(NewMemoryTasks())
	tests := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodGet, "/healthz", "", http.StatusOK},
		{http.MethodPost, "/tasks", `{"title":"learn Go"}`, http.StatusCreated},
		{http.MethodGet, "/tasks/1", "", http.StatusOK},
		{http.MethodGet, "/tasks/999", "", http.StatusNotFound},
		{http.MethodPost, "/tasks", `{}`, http.StatusBadRequest},
		{http.MethodDelete, "/tasks/1", "", http.StatusMethodNotAllowed},
	}
	for _, test := range tests {
		req := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		if recorder.Code != test.want {
			t.Fatalf("%s %s: status=%d want=%d body=%s", test.method, test.path, recorder.Code, test.want, recorder.Body.String())
		}
	}

	recorder := httptest.NewRecorder()
	newHandler(failingStore{}).ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"x"}`)))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("internal error status = %d", recorder.Code)
	}
}
