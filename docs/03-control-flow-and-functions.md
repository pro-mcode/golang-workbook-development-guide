# Chapter 3: Control Flow and Functions

## Goals

This chapter covers:

- `if`, `for`, `switch`
- Function declarations and returns
- Multiple return values
- Variadic functions
- Closures
- `defer`, `panic`, and `recover`

## `if`

Go's `if` does not require parentheses:

```go
if score >= 70 {
	fmt.Println("pass")
}
```

It can also declare a value scoped to the condition:

```go
if err := save(); err != nil {
	return err
}
```

This pattern is everywhere in idiomatic Go.

## `for`

Go has one looping keyword: `for`.

Classic loop:

```go
for i := 0; i < 3; i++ {
	fmt.Println(i)
}
```

Condition-only loop:

```go
for n < 10 {
	n++
}
```

Infinite loop:

```go
for {
	break
}
```

Range loop:

```go
for i, v := range values {
	fmt.Println(i, v)
}
```

## `switch`

Go `switch` is clean and expressive:

```go
switch day {
case "Sat", "Sun":
	fmt.Println("weekend")
default:
	fmt.Println("weekday")
}
```

You can also switch on conditions:

```go
switch {
case score >= 90:
	fmt.Println("A")
case score >= 80:
	fmt.Println("B")
default:
	fmt.Println("C or below")
}
```

## Functions

Basic form:

```go
func add(a int, b int) int {
	return a + b
}
```

Parameters with the same type can be grouped:

```go
func add(a, b int) int
```

## Multiple returns

Go functions commonly return both a value and an error:

```go
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}
```

This style replaces exception-based control flow in many cases.

## Variadic functions

Variadic functions accept zero or more values:

```go
func sum(nums ...int) int
```

This is useful for convenience APIs and aggregation helpers.

## Closures

Functions can capture variables from surrounding scope:

```go
func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}
```

Closures are powerful, but keep them small and readable.

## `defer`

`defer` schedules a call to run when the current function returns:

```go
file, err := os.Open(name)
if err != nil {
	return err
}
defer file.Close()
```

Use it for cleanup:

- closing files
- unlocking mutexes
- stopping timers
- recording metrics

## `panic` and `recover`

`panic` stops normal execution and begins unwinding the stack.

Use panic sparingly:

- impossible states
- startup failures that should halt the process
- programmer errors in internal utilities

Do not use panic for expected errors like validation or I/O failures.

`recover` can intercept a panic inside a deferred function, but it should be rare in normal application code.

## Common patterns

Idiomatic Go often looks like:

```go
v, err := loadThing()
if err != nil {
	return fmt.Errorf("load thing: %w", err)
}
```

That repetition is not a defect. It makes control flow explicit and easy to follow.

## Practice

- Run `examples/basics`
- Find the examples of `if`, `for`, `switch`, and `defer`
- Write a function that returns both quotient and remainder
- Write a variadic `max` function
- Refactor a nested `if` into early returns

## Reflection questions

- Why are multiple return values so central in Go?
- When does `defer` improve code clarity?
- Why is explicit control flow considered a strength here?
