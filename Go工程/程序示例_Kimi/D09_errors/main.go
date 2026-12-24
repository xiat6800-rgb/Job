package main

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("record not found")
	ErrInvalidInput = errors.New("invalid input")
)

type FieldError struct {
	Field  string
	Reason string
}

func (e FieldError) Error() string { return e.Field + ": " + e.Reason }
func (e FieldError) Unwrap() error { return ErrInvalidInput }

func LookupUser(users map[string]string, id string) (string, error) {
	name, ok := users[id]
	if !ok {
		return "", fmt.Errorf("lookup user %q: %w", id, ErrNotFound)
	}
	return name, nil
}

func ValidateAge(age int) error {
	if age < 0 || age > 130 {
		return fmt.Errorf("validate profile: %w", FieldError{Field: "age", Reason: "must be between 0 and 130"})
	}
	return nil
}

func classify(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, ErrNotFound):
		return "not found"
	case errors.Is(err, ErrInvalidInput):
		var fieldErr FieldError
		if errors.As(err, &fieldErr) {
			return "invalid field " + fieldErr.Field
		}
		return "invalid input"
	default:
		return "unexpected error"
	}
}

func main() {
	users := map[string]string{"1": "Ana"}
	_, lookupErr := LookupUser(users, "missing")
	validationErr := ValidateAge(200)
	fmt.Println(classify(lookupErr))
	fmt.Println(classify(validationErr))
	fmt.Println(classify(nil))
}
