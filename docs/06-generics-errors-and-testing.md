# Chapter 6: Generics, Errors, and Testing

## Goals

This chapter covers:

- Type parameters and constraints
- When generics help and when they do not
- Error wrapping and inspection
- Unit tests, fuzz tests, benchmarks, and race detection

## Generics

Generics let you write algorithms and data structures that work across types while preserving compile-time type safety.

Example:

```go
func Sum[T ~int | ~int64 | ~float64](values []T) T
```

Use generics when:

- the logic is truly the same for multiple types
- type safety matters
- duplication would be noisy and mechanical

Do not use generics just because they are available. A concrete function is often clearer.

## Constraints

Constraints describe the set of allowed types:

```go
type Number interface {
	~int | ~int64 | ~float64
}
```

Key idea:

- `any` means any type
- custom constraints narrow the allowed set

## Good generics use cases

- helper algorithms like `Map`, `Filter`, `Contains`
- generic containers with real reuse
- utilities over slices or maps

Weak use cases:

- hiding simple domain logic
- generic wrappers that make the code harder to read

## Errors in Go

Errors are values. That idea shapes the whole language style.

Prefer patterns like:

```go
value, err := load()
if err != nil {
	return fmt.Errorf("load value: %w", err)
}
```

## Wrapping

Use `%w` to wrap an error with more context:

```go
return fmt.Errorf("parse config: %w", err)
```

This preserves the original error for later inspection.

## Inspecting errors

Use:

- `errors.Is` for sentinel matching
- `errors.As` for custom error types

Example:

```go
if errors.Is(err, ErrNotFound) {
	// handle missing resource
}
```

## Custom error types

Custom types are useful when structured information matters:

```go
type ValidationError struct {
	Field string
}
```

Do this when callers genuinely need the extra detail.

## Testing

Go's testing story is intentionally lightweight:

- test files end with `_test.go`
- test functions start with `Test`
- benchmarks start with `Benchmark`
- fuzz tests start with `Fuzz`

Run tests with:

```bash
go test ./...
```

## Table-driven tests

This is a standard Go testing style:

```go
cases := []struct {
	name string
	in   int
	want int
}{
	{name: "small", in: 2, want: 4},
}
```

It keeps many related scenarios readable and compact.

## Coverage, race detection, benchmarks

Important commands:

```bash
go test -cover ./...
go test -race ./...
go test -bench=. ./...
```

Use them intentionally:

- coverage shows missed paths
- race detection catches unsafe shared-memory access
- benchmarks help you compare changes

## Fuzzing

Fuzz tests are powerful for parsers, protocol code, and string processing. They help you discover surprising input combinations that example-based tests might miss.

## Practical testing advice

- Test behavior, not private implementation details
- Keep package APIs easy to exercise
- Use subtests for scenario grouping
- Benchmark only code that matters
- Avoid brittle mocks when concrete values are simpler

## Practice

- Run `examples/errors`
- Run `examples/generics`
- Read `examples/testing/pkg/mathx`
- Read `examples/testing/pkg/stringsx`
- Write one more table-driven test of your own

## Reflection questions

- When do generics make code better instead of worse?
- Why is wrapping errors more useful than replacing them?
- What is the difference between a unit test and a benchmark?
