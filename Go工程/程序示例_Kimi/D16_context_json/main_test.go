package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestJSONContextAndBodyLimits(t *testing.T) {
	fast := func(ctx context.Context, title string) (string, error) { return "1", nil }
	timeoutHandler := newHandler(fast, 20*time.Millisecond)

	tests := []struct {
		name string
		body string
		want int
	}{
		{"valid", `{"title":"write tests"}`, http.StatusCreated},
		{"unknown field", `{"title":"x","admin":true}`, http.StatusBadRequest},
		{"oversized body", `{"title":"` + strings.Repeat("x", 100) + `"}`, http.StatusRequestEntityTooLarge},
		{"trailing JSON", `{"title":"x"} {"title":"y"}`, http.StatusBadRequest},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			timeoutHandler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(test.body)))
			if recorder.Code != test.want {
				t.Fatalf("status = %d, want %d, body = %s", recorder.Code, test.want, recorder.Body.String())
			}
		})
	}
}

func TestSlowRequestTimesOut(t *testing.T) {
	slow := func(ctx context.Context, title string) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	}
	recorder := httptest.NewRecorder()
	newHandler(slow, 20*time.Millisecond).ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"slow"}`)))
	if recorder.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusGatewayTimeout)
	}
}
