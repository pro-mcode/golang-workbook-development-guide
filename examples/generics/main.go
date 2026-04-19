package main

import (
	"fmt"
	"strings"
)

type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](values []T) T {
	var total T
	for _, value := range values {
		total += value
	}
	return total
}

func MapSlice[T any, U any](values []T, fn func(T) U) []U {
	out := make([]U, 0, len(values))
	for _, value := range values {
		out = append(out, fn(value))
	}
	return out
}

func Contains[T comparable](values []T, want T) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func main() {
	ints := []int{1, 2, 3, 4}
	fmt.Println("sum:", Sum(ints))

	words := []string{"go", "workbook", "rocks"}
	lengths := MapSlice(words, func(s string) int { return len(s) })
	upper := MapSlice(words, strings.ToUpper)

	fmt.Println("lengths:", lengths)
	fmt.Println("upper:", upper)
	fmt.Println("contains workbook:", Contains(words, "workbook"))
}
