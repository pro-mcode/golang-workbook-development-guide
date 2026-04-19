# Chapter 13: Advanced Topics and Appendix

## Goals

This appendix introduces the parts of Go that are useful to know about even if you do not use them every day:

- reflection
- `unsafe`
- cgo
- build tags
- embedding files
- cross-compilation
- WASM and platform targets
- graceful shutdown and signals

These topics matter, but they should come after the core workbook, not before it.

## Reflection

The `reflect` package lets programs inspect and manipulate values dynamically.

It is useful for:

- serialization frameworks
- generic-ish utilities before generics
- ORMs and binding layers
- testing helpers

Tradeoffs:

- more complexity
- weaker readability
- runtime overhead
- more fragile code

Use reflection carefully. Prefer normal types and interfaces when possible.

## `unsafe`

The `unsafe` package lets you bypass some of Go's type and memory safety rules.

Reasons it exists:

- low-level performance work
- interoperability
- runtime and systems internals

Reasons to avoid it unless necessary:

- portability risk
- maintenance cost
- harder reasoning about correctness

If you are not writing low-level infrastructure, you often do not need it.

## cgo

cgo allows Go code to call C libraries and vice versa.

Use cases:

- existing native libraries
- platform bindings
- specialized performance integrations

Costs:

- more complex builds
- cross-compilation complications
- memory ownership pitfalls

Prefer pure Go when reasonable.

## Build tags

Build tags let you include files only for certain targets or modes.

They are useful for:

- OS-specific code
- architecture-specific code
- optional integrations

Keep build-tagged files well documented so future maintainers know why they exist.

## `embed`

The `embed` package lets you compile static files into a Go binary.

Common use cases:

- templates
- SQL migrations
- static assets
- fixtures or defaults

This is often cleaner than shipping extra runtime files for small assets.

## Cross-compilation

Go makes cross-compilation relatively approachable:

```bash
GOOS=linux GOARCH=amd64 go build ./cmd/app
GOOS=darwin GOARCH=arm64 go build ./cmd/app
```

Be careful when cgo is involved, because that can complicate target portability.

## WebAssembly and alternate targets

Go can target:

- browsers through WASM
- several operating systems and architectures

This is not the most common path for every Go project, but it is worth knowing the toolchain supports it.

## Signals and graceful shutdown

Production services should shut down cleanly:

- stop accepting new work
- cancel in-flight work when appropriate
- close resources
- finish within a bounded timeout

This usually means combining:

- `context`
- `os/signal`
- `http.Server.Shutdown`

## Reading the standard library source

One of the best advanced learning moves is reading small pieces of the standard library:

- `net/http`
- `context`
- `sort` and `slices`
- `bufio`
- `io`

You do not need to understand every detail. Focus on naming, API shape, and how behavior is documented.

## Topics to explore after this workbook

- advanced testing with integration environments
- profiling real services under load
- database migrations and transactions in production
- distributed tracing and metrics
- message queues and event-driven design
- high-traffic API performance tuning

## Final study advice

Do not mistake rare topics for foundational topics. Learn the simple 90 percent deeply, and the advanced 10 percent becomes much easier to approach responsibly.
