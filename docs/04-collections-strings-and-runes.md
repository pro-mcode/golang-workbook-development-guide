# Chapter 4: Collections, Strings, and Runes

## Goals

This chapter covers:

- Arrays
- Slices
- Maps
- Strings, bytes, and runes
- Common collection pitfalls

## Arrays

Arrays have fixed size and are part of the type:

```go
var a [3]int
```

They are less common in application code than slices, but useful when fixed length matters.

## Slices

Slices are lightweight views over arrays and are one of the most important types in Go.

```go
nums := []int{1, 2, 3}
nums = append(nums, 4)
```

Slices have:

- length: `len(nums)`
- capacity: `cap(nums)`

Important behaviors:

- `append` may allocate a new backing array
- subslices share underlying storage
- `nil` slices and empty slices are different values but often interchangeable in APIs

## Useful slice operations

```go
clone := slices.Clone(nums)
nums = append(nums, 10)
copy(dst, src)
```

Know when you want to share data and when you want a copy.

## Maps

Maps store key/value pairs:

```go
counts := map[string]int{
	"go": 1,
}
counts["go"]++
```

Reading a missing key returns the zero value.

Use the comma-ok form when presence matters:

```go
v, ok := counts["rust"]
```

Map rules:

- Writing to a `nil` map panics
- Iteration order is not guaranteed
- Maps are reference-like values

## Strings

Strings are immutable byte sequences, usually UTF-8 encoded text.

Important consequence:

- `len(s)` counts bytes, not human-visible characters

For Unicode-aware operations, think in `rune` values.

## Bytes vs runes

- `byte` is good for raw data, protocols, and ASCII-like text
- `rune` is good for Unicode code points

Example:

```go
s := "Go世界"
fmt.Println(len(s))                // bytes
fmt.Println(utf8.RuneCountInString(s)) // runes
```

## Iterating strings

Use `range` when you want runes:

```go
for i, r := range s {
	fmt.Println(i, r)
}
```

The index is the byte offset of each rune.

## Building strings efficiently

For repeated concatenation, prefer:

- `strings.Builder`
- `bytes.Buffer`

This avoids excessive allocation from repeated `+` in loops.

## Common pitfalls

- Assuming slice append always updates all aliases
- Mutating a subslice and surprising another caller
- Forgetting map iteration order is random-like
- Treating bytes as characters
- Taking the address of a range loop variable unintentionally

## Practice

- Run `examples/collections`
- Sort a slice using `slices.Sort`
- Build a word-frequency map
- Count bytes and runes in a multilingual string
- Rewrite string concatenation with `strings.Builder`

## Reflection questions

- Why are slices more common than arrays?
- When should you copy a slice instead of sharing it?
- Why is `len(string)` different from character count?
