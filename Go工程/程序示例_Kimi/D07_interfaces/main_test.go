package main

import "testing"

func TestShapeArea(t *testing.T) {
	got := totalArea([]Shape{Circle{Radius: 1}, Square{Side: 2}})
	if got < 7.14 || got > 7.15 {
		t.Fatalf("totalArea = %f", got)
	}
}

func TestStoragesAndTypeSwitch(t *testing.T) {
	storages := []Storage{NewMemoryStorage(), &SliceStorage{}}
	for _, storage := range storages {
		if err := storage.Put("k", "v"); err != nil {
			t.Fatal(err)
		}
		if value, ok := storage.Get("k"); !ok || value != "v" {
			t.Fatalf("Get = %q, %v", value, ok)
		}
	}
	if shapeName(Circle{Radius: 1}) != "circle radius=1.0" {
		t.Fatal("type switch did not match Circle")
	}
}

func TestTypedNilInterface(t *testing.T) {
	nonNil, panicked := nilInterfaceBehavior()
	if !nonNil || !panicked {
		t.Fatalf("nonNil=%v panicked=%v", nonNil, panicked)
	}
}
