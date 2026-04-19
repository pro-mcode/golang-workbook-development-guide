# Chapter 8: Standard Library, I/O, and CLI Design

## Goals

This chapter covers:

- The role of the standard library
- Files and directories
- `io.Reader` and `io.Writer`
- Buffers and streams
- Command-line programs and flags

## The standard library is a superpower

Many Go projects stay productive with very few external dependencies because the standard library already provides strong support for:

- HTTP servers and clients
- JSON
- file I/O
- logging
- templates
- command-line flags
- testing
- synchronization

Learn the standard library deeply before reaching for frameworks.

## Readers and writers

The `io.Reader` and `io.Writer` interfaces are central:

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}
```

Many Go APIs compose around these interfaces, which makes streaming and testing easier.

## File I/O

Common packages:

- `os`
- `io`
- `bufio`
- `path/filepath`

Typical flow:

1. Open or create a file
2. Defer close
3. Read or write
4. Check errors

For small files, helpers like `os.ReadFile` are convenient. For large or streaming data, prefer buffered readers and writers.

## JSON

`encoding/json` is enough for many services and CLIs:

```go
json.NewDecoder(r).Decode(&dst)
json.NewEncoder(w).Encode(src)
```

Rules:

- export fields that must be serialized
- use struct tags for stable field names
- validate decoded input after parsing

## Time handling

Time bugs are common in every language. In Go:

- use `time.Time` for timestamps
- use `time.Duration` for intervals
- prefer UTC for storage
- be careful with time zones at boundaries

## Logging

Keep logging structured and intentional. The standard library supports this well with `log` and modern Go versions also include `log/slog`.

Log enough to diagnose failures, but avoid:

- duplicate logs at every layer
- secrets
- huge payload dumps in normal paths

## CLI programs

Small CLIs are a great way to learn Go. Useful building blocks:

- `flag` for argument parsing
- `os.Getenv` for environment variables
- `os.Stdin`, `os.Stdout`, `os.Stderr`
- `context` for timeouts and cancellation

CLI design tips:

- return errors from real logic and print them in `main`
- keep usage messages clear
- support environment variables for deploy-time config
- avoid mixing parsing and business logic

## Practice

- Run `examples/cli`
- Change the default name and rerun it
- Add a new flag
- Write a small program that reads a file and counts lines

## Reflection questions

- Why are `io.Reader` and `io.Writer` so widely used?
- When should you stream instead of reading the full file into memory?
- What makes a CLI pleasant to use?
