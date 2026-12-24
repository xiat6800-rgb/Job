package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorWrappingChain(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "not found survives two wrappers",
			err:  fmt.Errorf("service: %w", fmt.Errorf("store: %w", LookupErr())),
			want: "not found",
		},
		{
			name: "field error supports errors.As",
			err:  ValidateAge(-1),
			want: "invalid field age",
		},
		{
			name: "unknown error",
			err:  errors.New("disk failure"),
			want: "unexpected error",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := classify(test.err); got != test.want {
				t.Fatalf("classify() = %q, want %q", got, test.want)
			}
		})
	}
}

func LookupErr() error {
	_, err := LookupUser(map[string]string{}, "missing")
	return err
}
