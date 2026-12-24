package report

import (
	"reflect"
	"testing"

	"example/goprograms/D12_packages/internal/store"
)

func TestTopDoesNotMutateInput(t *testing.T) {
	input := []store.Task{{ID: "a", Priority: 1}, {ID: "b", Priority: 5}}
	got := Top(input, 1)
	if got[0].ID != "b" || input[0].ID != "a" {
		t.Fatalf("got=%v input=%v", got, input)
	}
	if !reflect.DeepEqual(Top(got, 10), got) {
		t.Fatal("unexpected second sort")
	}
}
