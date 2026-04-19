package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type job struct {
	ID    int
	Value int
}

type result struct {
	WorkerID int
	JobID    int
	Doubled  int
}

func worker(ctx context.Context, workerID int, jobs <-chan job, results chan<- result, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case j, ok := <-jobs:
			if !ok {
				return
			}

			time.Sleep(75 * time.Millisecond)
			out := result{
				WorkerID: workerID,
				JobID:    j.ID,
				Doubled:  j.Value * 2,
			}

			select {
			case results <- out:
			case <-ctx.Done():
				return
			}
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	jobs := make(chan job)
	results := make(chan result)

	var wg sync.WaitGroup
	for workerID := 1; workerID <= 3; workerID++ {
		wg.Add(1)
		go worker(ctx, workerID, jobs, results, &wg)
	}

	go func() {
		defer close(jobs)
		for i := 1; i <= 6; i++ {
			jobs <- job{ID: i, Value: i * 10}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		fmt.Printf("worker %d processed job %d => %d\n", res.WorkerID, res.JobID, res.Doubled)
	}

	if err := ctx.Err(); err != nil && err != context.Canceled {
		fmt.Println("context ended:", err)
	}
}
