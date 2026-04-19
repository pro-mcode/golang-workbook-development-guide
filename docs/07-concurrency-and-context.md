# Chapter 7: Concurrency and Context

## Goals

This chapter covers:

- Goroutines
- Channels
- `select`
- `sync.WaitGroup`
- `context.Context`
- Common race and leak patterns

## Concurrency vs parallelism

- Concurrency is about structuring work that can make progress independently.
- Parallelism is about work happening at the same time on different CPU cores.

Go gives you tools for concurrency. Whether execution is actually parallel depends on the runtime and available cores.

## Goroutines

A goroutine is a lightweight concurrent function execution:

```go
go doWork()
```

They are cheaper than OS threads, but they are not free. You still need to manage:

- lifetime
- cancellation
- backpressure
- shared state

## Channels

Channels let goroutines communicate:

```go
jobs := make(chan int)
results := make(chan int)
```

Kinds of channels:

- unbuffered channels synchronize sender and receiver immediately
- buffered channels allow a limited queue

Directional channels improve API clarity:

```go
func worker(in <-chan Job, out chan<- Result)
```

## Closing channels

Rules:

- Only the sending side should close a channel.
- Receivers should treat close as a completion signal.
- Never close a channel from multiple goroutines without coordination.

## `select`

`select` lets you wait on multiple channel operations:

```go
select {
case msg := <-messages:
	fmt.Println(msg)
case <-ctx.Done():
	return ctx.Err()
}
```

This is the foundation of cancellation and timeout handling in concurrent Go.

## Wait groups

`sync.WaitGroup` helps you wait for a set of goroutines to finish:

```go
var wg sync.WaitGroup
wg.Add(1)
go func() {
	defer wg.Done()
}()
wg.Wait()
```

It is good for lifecycle coordination, but it does not replace cancellation or error propagation.

## Context

`context.Context` carries:

- cancellation signals
- deadlines
- request-scoped values

Common rules:

- accept `ctx` as the first parameter when operations may block or span request lifetimes
- pass it downward, not upward
- do not store contexts in structs unless there is a very strong reason
- cancel derived contexts when finished

## Worker pools

Worker pools are a common Go pattern:

- a producer sends jobs
- several workers process them
- a collector reads results

Worker pools are useful when:

- work units are similar
- parallelism should be bounded
- throughput matters

## Concurrency safety tools

Use:

- `sync.Mutex` for protecting shared state
- channels for coordination and handoff
- `go test -race` to catch data races

Do not turn every shared state problem into a channel problem. A mutex is often the simpler tool.

## Common pitfalls

- Goroutine leaks because nothing stops blocked workers
- Sending on a closed channel
- Closing a channel from the wrong side
- Capturing loop variables incorrectly in goroutines
- Ignoring `ctx.Done()`
- Creating unbounded goroutines under load

## Practice

- Run `examples/concurrency`
- Identify the producer, workers, and collector
- Add a timeout and observe the behavior
- Write a fan-out or fan-in variation
- Run race detection after you install Go

## Reflection questions

- When is a mutex better than a channel?
- Why should cancellation be planned before starting goroutines?
- Who should own channel closure in a design?
