package main

import (
	"fmt"
	"math"
	"sync"
)

type Shape interface {
	Area() float64
}

type Circle struct{ Radius float64 }
type Square struct{ Side float64 }

func (c Circle) Area() float64 { return math.Pi * c.Radius * c.Radius }
func (s Square) Area() float64 { return s.Side * s.Side }

func totalArea(shapes []Shape) float64 {
	total := 0.0
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}

func shapeName(shape Shape) string {
	switch value := shape.(type) {
	case Circle:
		return fmt.Sprintf("circle radius=%.1f", value.Radius)
	case Square:
		return fmt.Sprintf("square side=%.1f", value.Side)
	default:
		return "unknown shape"
	}
}

type Storage interface {
	Put(key, value string) error
	Get(key string) (string, bool)
}

type MemoryStorage struct {
	mu     sync.RWMutex
	values map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{values: make(map[string]string)}
}

func (s *MemoryStorage) Put(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = value
	return nil
}

func (s *MemoryStorage) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.values[key]
	return value, ok
}

type SliceStorage struct {
	entries []string
}

func (s *SliceStorage) Put(key, value string) error {
	s.entries = append(s.entries, key+"="+value)
	return nil
}

func (s *SliceStorage) Get(key string) (string, bool) {
	prefix := key + "="
	for _, entry := range s.entries {
		if len(entry) >= len(prefix) && entry[:len(prefix)] == prefix {
			return entry[len(prefix):], true
		}
	}
	return "", false
}

type nilExample struct{ value string }

func (n *nilExample) String() string { return n.value }

func nilInterfaceBehavior() (interfaceNonNil bool, panicked bool) {
	var pointer *nilExample
	var value any = pointer
	interfaceNonNil = value != nil
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	_ = value.(fmt.Stringer).String()
	return interfaceNonNil, panicked
}

func main() {
	shapes := []Shape{Circle{Radius: 2}, Square{Side: 3}}
	for _, shape := range shapes {
		fmt.Println(shapeName(shape))
	}
	fmt.Printf("total area: %.2f\n", totalArea(shapes))
	storages := []Storage{NewMemoryStorage(), &SliceStorage{}}
	for i, storage := range storages {
		_ = storage.Put("language", "Go")
		value, _ := storage.Get("language")
		fmt.Printf("storage %d: %s\n", i+1, value)
	}
	nonNil, panicked := nilInterfaceBehavior()
	fmt.Printf("typed nil pointer in interface: nonNil=%v, callPanicked=%v\n", nonNil, panicked)
}
