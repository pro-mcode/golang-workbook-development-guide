# Chapter 2: Core Syntax and Types

## Goals

This chapter covers:

- Variables and constants
- Basic types and zero values
- Type conversions
- Scope and shadowing
- Pointers at an introductory level

## Variables

Go gives you two main ways to declare variables:

```go
var age int = 30
name := "Ada"
```

Rules:

- Use `var` when you need the explicit type, zero value, or package-level declaration.
- Use `:=` inside functions for concise local variables.
- Every declared variable must be used.

## Zero values

Each type has a default zero value:

- `0` for numeric types
- `false` for `bool`
- `""` for `string`
- `nil` for slices, maps, pointers, interfaces, functions, and channels

Zero values are designed to be useful. This is one of the reasons Go code can stay simple.

## Basic types

Common built-in types:

- `bool`
- `string`
- `int`, `int8`, `int16`, `int32`, `int64`
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`, `uintptr`
- `byte` which is an alias for `uint8`
- `rune` which is an alias for `int32`
- `float32`, `float64`
- `complex64`, `complex128`

Prefer:

- `int` for ordinary counters and sizes
- `float64` for most floating-point work
- `rune` when you mean a Unicode code point
- `byte` when you mean raw binary or ASCII-like data

## Constants and `iota`

Constants are compile-time values:

```go
const appName = "workbook"
const secondsPerMinute = 60
```

`iota` is useful for enum-like sequences:

```go
const (
	Low = iota
	Medium
	High
)
```

Use it when a small numeric sequence is meaningful. Do not force it where strings or custom types are clearer.

## Type conversions

Go does not do many implicit conversions:

```go
var n int = 10
var f float64 = float64(n)
```

This is a feature. It prevents accidental mixing of types and makes intent clear.

## Scope

Scope in Go is lexical. Variables live inside the block where they are declared.

```go
if x := 10; x > 5 {
	fmt.Println(x)
}
```

The `x` above exists only inside the `if`.

## Shadowing

One of the easiest mistakes in Go is accidental shadowing:

```go
result := 10
if true {
	result := 20
	fmt.Println(result)
}
fmt.Println(result)
```

This prints different values because the inner `result` is a different variable.

Be especially careful with:

- `err := ...` inside nested blocks
- short declarations in `if` and `for`
- variable reuse during refactors

## Pointers

A pointer stores the address of a value:

```go
value := 10
ptr := &value
fmt.Println(*ptr)
```

Use pointers when:

- A method needs to mutate a receiver
- Copying the value would be expensive
- You need to represent optional presence distinctly

Do not use pointers automatically. In Go, many values are cheap and clear to pass by value.

## Comparison rules

Comparable types can be used with `==` and `!=`.

Examples:

- Numbers, strings, booleans, pointers
- Arrays when their elements are comparable
- Structs when all fields are comparable

Slices, maps, and functions are not directly comparable except against `nil`.

## Pitfalls

- Comparing floating-point values for exact equality
- Forgetting that `nil` map writes panic
- Assuming `string` length equals character count
- Overusing explicit types when inference is clearer

## Practice

- Open `examples/basics/main.go`
- Identify each variable declaration style
- Change a constant to a new value and rerun the example
- Create an example of accidental shadowing and fix it

## Reflection questions

- Why does Go avoid implicit numeric conversions?
- When is a pointer a better choice than a value?
- Why are zero values important to the style of Go?
