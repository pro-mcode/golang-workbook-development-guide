# Chapter 11: Performance and Internals

## Goals

This chapter covers:

- allocations and escape analysis
- stack vs heap intuition
- profiling
- benchmarking
- practical performance habits

## Measure first

Never optimize because code "looks slow." Use:

- benchmarks
- CPU profiles
- memory profiles
- traces

The right question is not "Can this be faster?" but "Is this path important enough to optimize?"

## Allocation awareness

Go is garbage collected, so unnecessary allocations can affect throughput and latency.

Common ways to reduce allocations:

- reuse buffers when appropriate
- preallocate slices and maps
- avoid needless conversions between `string` and `[]byte`
- use `strings.Builder` for repeated string construction

## Escape analysis

The compiler decides whether values live on the stack or heap. This is influenced by how values are used and whether they escape the current function.

You do not need to obsess over every escape, but you should understand that:

- returning pointers can cause heap allocation
- captured variables in closures may escape
- interface conversions can sometimes affect allocation behavior

## Benchmarking

Benchmarks let you compare changes under controlled conditions:

```bash
go test -bench=. -benchmem ./...
```

Rules:

- benchmark representative work
- avoid benchmark code that includes too much setup noise
- compare before and after, not just absolute values

## Profiling

Useful commands:

```bash
go test -cpuprofile cpu.out ./...
go tool pprof cpu.out
go test -memprofile mem.out ./...
go tool pprof mem.out
go test -trace trace.out ./...
go tool trace trace.out
```

Profiles tell you where time and memory actually go.

## Concurrency performance

Concurrency can improve throughput, but it can also:

- add synchronization overhead
- increase contention
- create scheduler pressure
- amplify allocation churn

Do not assume more goroutines always means better performance.

## Practical performance wins

- keep data structures simple
- reduce needless interface layers in hot paths
- avoid reflection in critical loops
- cache expensive computations only when data supports it
- prefer clarity until a profiler proves the hotspot matters

## Practice

- Benchmark one function in `examples/testing/pkg/mathx`
- Add preallocation to a slice-building function
- Compare string concatenation with `strings.Builder`

## Reflection questions

- Why is allocation awareness often more useful than clever syntax tricks?
- What kinds of evidence justify optimization work?
- How can concurrency hurt performance instead of helping it?
