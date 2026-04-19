# Exercise Set 3: Concurrency

## Exercise 1: Simple goroutine

Launch a goroutine that prints a message after a short sleep. Make sure the program waits long enough for it to run.

## Exercise 2: Worker pool

Build a worker pool that:

- receives integer jobs
- squares each job
- sends results back on another channel

Start with two workers, then scale to four.

## Exercise 3: Cancellation

Wrap your worker pool in a `context.WithTimeout`. Stop cleanly when the timeout fires.

## Exercise 4: Select timeout

Use `select` to wait on:

- a result channel
- `time.After`

Print a timeout message if no value arrives quickly enough.

## Exercise 5: Mutex vs channel

Implement a shared counter twice:

- once with a mutex
- once by funneling updates through a channel-owning goroutine

Compare the clarity of both versions.

## Exercise 6: Leak detection thinking

Take a concurrent design you wrote and answer:

- who closes the channels
- how workers stop
- what happens if the caller gives up early

## Exercise 7: Race detector

After installing Go, intentionally write a racy program, run `go test -race`, and then fix it.
