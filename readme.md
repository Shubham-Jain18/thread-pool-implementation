# Go Thread Pool Implementation

A lightweight thread pool (worker pool) implementation in Go using goroutines, channels, and wait groups.

## Description

This application demonstrates concurrency management in Go. It limits the number of actively running goroutines to a predefined worker count, managing tasks via a buffered channel queue.

## Components

* `job`: A custom type representing a function with no arguments and no return values.
* `pool`: A structure containing a worker queue (channel) and a `sync.WaitGroup` to track execution state.
* `newPool(workerCount)`: Initializes the buffered channel and spawns the specified number of worker goroutines.
* `addJob(job)`: Pushes a new function into the execution queue.
* `wait()`: Closes the worker queue channel and blocks the main thread until all workers finish processing.

## Execution

1. Save the code snippet to a file named `main.go`.
2. Execute the code using the Go compiler:

```bash
go run main.go
```

## Expected Output

The `main` function initiates 30 individual jobs processed by a pool of 5 workers. Each job simulates a workload using a 3-second sleep timer. The console prints job completion timestamps in concurrent batches of 5 every 3 seconds until all 30 tasks are exhausted.