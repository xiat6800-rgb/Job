package report

import (
	"testing"

	"example/goprograms/D14_deliverable_repo/internal/store"
)

func TestTop(t *testing.T) {
	got := Top([]store.Task{{ID: "a", Priority: 1}, {ID: "b", Priority: 3}}, 1)
	if len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("unexpected result: %+v", got)
	}
}
