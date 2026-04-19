package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("record not found")

type ValidationError struct {
	Field string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed: %s is required", e.Field)
}

func findUser(id int) (string, error) {
	switch {
	case id <= 0:
		return "", ValidationError{Field: "id"}
	case id == 1:
		return "Ada", nil
	default:
		return "", fmt.Errorf("lookup user %d: %w", id, ErrNotFound)
	}
}

func main() {
	for _, id := range []int{1, 0, 9} {
		user, err := findUser(id)
		if err != nil {
			var validationErr ValidationError
			switch {
			case errors.As(err, &validationErr):
				fmt.Printf("validation issue on field %q\n", validationErr.Field)
			case errors.Is(err, ErrNotFound):
				fmt.Printf("user %d not found\n", id)
			default:
				fmt.Println("unexpected error:", err)
			}
			continue
		}

		fmt.Println("user:", user)
	}
}
