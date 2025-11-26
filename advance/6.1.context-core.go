// File: context_basics_demo.go
package advance

import (
	"context"
	"fmt"
	"time"
)

/*
	============================================================
	               CONTEXT BASICS FOR CONCURRENCY
	============================================================

	WHAT IS context.Context FOR?

	- Cancellation: stop goroutines when they are no longer needed.
	- Deadlines/Timeouts: "this work must finish before X".
	- Values: pass request-scoped metadata (request ID, user ID, locale).
	- Propagation: a parent context controls many child goroutines.

	You typically create a root context (from incoming HTTP request,
	CLI command, etc.) and pass it down your call stack.

	CONVENTIONS:
	- The context is always the first argument: ctx context.Context
	- You never store it in a struct; you pass it down explicitly.
	- You do NOT use context for global config / huge data.

	This file has 5 demos:

	1) Basic cancellation with context.WithCancel
	2) Parent–child propagation
	3) Timeouts with context.WithTimeout
	4) Using context.WithValue (request metadata)
	5) Combining context with goroutines + channels (jobs + workers)
*/

func ContextCoreGolang() {
	// fmt.Println("=== 1) Basic cancellation (WithCancel) ===")
	// demoWithCancelBasic()
	// fmt.Println()

	// fmt.Println("=== 2) Parent–child propagation ===")
	// demoContextPropagation()
	// fmt.Println()

	// fmt.Println("=== 3) Timeout with context.WithTimeout ===")
	// demoWithTimeout()
	// fmt.Println()

	// fmt.Println("=== 4) Request metadata with context.WithValue ===")
	// demoWithValue()
	// fmt.Println()

	fmt.Println("=== 5) Context + workers + channels ===")
	demoWorkersWithContext()
	fmt.Println()
}

//////////////////////////////////////////////////////////////
// 1) Basic cancellation: context.WithCancel
//////////////////////////////////////////////////////////////

/*
demoWithCancelBasic shows the most fundamental pattern:

- main creates a context with cancel function
- passes ctx to a worker goroutine
- worker loops, checking ctx.Done() in a select
- after some time, main calls cancel()
- worker sees ctx.Done() and exits

This is the replacement for "custom done channels" in larger systems.
*/
func demoWithCancelBasic() {
	// Base context: in real apps this often comes from http.Request.Context()
	root := context.Background()

	// Create a cancellable context
	ctx, cancel := context.WithCancel(root)

	// Always ensure cancel is called eventually to release resources
	// (timers, etc.), even if no cancellation happens.
	defer cancel()

	// Start a worker that respects ctx
	go func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				// ctx.Done() is closed when cancel() is called
				fmt.Println("[worker] ctx canceled:", ctx.Err())
				return
			default:
				fmt.Println("[worker] doing some work...")
				time.Sleep(150 * time.Millisecond)
			}
		}
	}(ctx)

	// Let worker run for a bit
	time.Sleep(500 * time.Millisecond)

	fmt.Println("[main] time to cancel worker")
	cancel() // triggers ctx.Done()

	// Give worker time to print its exit
	time.Sleep(200 * time.Millisecond)
}

//////////////////////////////////////////////////////////////
// 2) Parent–child propagation
//////////////////////////////////////////////////////////////

/*
demoContextPropagation shows:

- A parent context spawns multiple child operations.
- Child contexts are derived from the parent.
- When the parent is canceled, all children are canceled automatically.

This is how cancellation flows through a tree of goroutines.
*/

func childTask(ctx context.Context, name string, d time.Duration) {
	fmt.Printf("[%s] started, will work for %v (if not canceled)\n", name, d)
	select {
	case <-time.After(d):
		fmt.Printf("[%s] finished normally\n", name)
	case <-ctx.Done():
		fmt.Printf("[%s] canceled: %v\n", name, ctx.Err())
	}
}

func demoContextPropagation() {
	root := context.Background()
	// Parent context with cancel
	parentCtx, parentCancel := context.WithCancel(root)
	defer parentCancel()

	// Two child tasks share the same parent context
	go childTask(parentCtx, "child-1", 1*time.Second)
	go childTask(parentCtx, "child-2", 2*time.Second)

	time.Sleep(500 * time.Millisecond)
	fmt.Println("[main] canceling parent context (all children stop)")
	parentCancel()

	time.Sleep(500 * time.Millisecond)
}

//////////////////////////////////////////////////////////////
// 3) Timeouts: context.WithTimeout
//////////////////////////////////////////////////////////////

/*
demoWithTimeout shows:

- You give an operation a maximum time budget.
- If the operation finishes within the timeout, you use its result.
- If not, ctx.Err() == context.DeadlineExceeded and you handle timeout.

Pattern:

	ctx, cancel := context.WithTimeout(parent, duration)
	defer cancel()

Then inside the operation you select on ctx.Done() vs your work.
*/

func slowOperation(ctx context.Context, result chan<- int, simulatedWork time.Duration) {
	select {
	case <-time.After(simulatedWork):
		// Finished "successfully" before timeout
		result <- 42
	case <-ctx.Done():
		// Timed out or canceled
		fmt.Println("[slowOperation] canceled:", ctx.Err())
		return
	}
}

func demoWithTimeout() {
	root := context.Background()

	// Give the operation a 400ms deadline
	ctx, cancel := context.WithTimeout(root, 400*time.Millisecond)
	defer cancel()

	resultCh := make(chan int, 1)

	// Simulated operation needs 700ms (longer than the timeout)
	go slowOperation(ctx, resultCh, 700*time.Millisecond)

	select {
	case v := <-resultCh:
		fmt.Println("[main] got result:", v)
	case <-ctx.Done():
		fmt.Println("[main] timeout/ctx error:", ctx.Err())
	}
}

//////////////////////////////////////////////////////////////
// 4) Values: context.WithValue
//////////////////////////////////////////////////////////////

/*
demoWithValue shows:

- You can attach request-scoped values on context.
- Used for things like: requestID, userID, traceID, locale.

RULES:
- Use small, immutable data.
- Use it for cross-cutting concerns (logging, tracing, auth metadata).
- Do NOT use context as a general key-value store or for config.

Implementation detail:
- Keys are usually unexported types to avoid collisions.
*/

type ctxKey string

const (
	ctxKeyRequestID ctxKey = "requestID"
	ctxKeyUserID    ctxKey = "userID"
)

func logWithContext(ctx context.Context, msg string) {
	reqID, _ := ctx.Value(ctxKeyRequestID).(string)
	userID, _ := ctx.Value(ctxKeyUserID).(string)

	prefix := "[log]"
	if reqID != "" {
		prefix += " reqID=" + reqID
	}
	if userID != "" {
		prefix += " userID=" + userID
	}

	fmt.Println(prefix, msg)
}

func businessFunction(ctx context.Context) {
	logWithContext(ctx, "starting businessFunction")
	time.Sleep(100 * time.Millisecond)
	logWithContext(ctx, "doing some work")
	time.Sleep(100 * time.Millisecond)
	logWithContext(ctx, "finished businessFunction")
}

func demoWithValue() {
	root := context.Background()

	// We attach metadata step by step on the context chain:
	ctx := context.WithValue(root, ctxKeyRequestID, "req-12345")
	ctx = context.WithValue(ctx, ctxKeyUserID, "user-987")

	// Pass ctx down your call stack:
	businessFunction(ctx)
}

//////////////////////////////////////////////////////////////
// 5) Context + workers + channels (realistic pattern)
//////////////////////////////////////////////////////////////

/*
demoWorkersWithContext combines:

- A jobs channel (int → some work).
- A pool of workers that:
    - read from jobs
    - respect ctx.Done() for cancellation
- A main goroutine that:
    - sends some jobs
    - cancels the context early
    - closes job channel

This models a typical service:

- You have some request-lifetime context.
- You start workers for that request.
- If the request is canceled/timeout, workers must stop.
*/

func ctxAwareWorker(ctx context.Context, id int, jobs <-chan int, results chan<- int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("[worker %d] stopping due to ctx: %v\n", id, ctx.Err())
			return

		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("[worker %d] jobs channel closed, exiting\n", id)
				return
			}

			fmt.Printf("[worker %d] processing job %d\n", id, job)
			// Simulate work; check ctx again if the work were long
			time.Sleep(200 * time.Millisecond)
			select {
			case <-ctx.Done():
				fmt.Printf("[worker %d] ctx canceled during job %d\n", id, job)
				return
			default:
				results <- job * 2 // some fake result
			}
		}
	}
}

func demoWorkersWithContext() {
	root := context.Background()

	// Give the whole worker system a deadline of 600ms
	ctx, cancel := context.WithTimeout(root, 600*time.Millisecond)
	defer cancel()

	jobs := make(chan int)
	results := make(chan int)

	// Start 3 workers
	for i := 1; i <= 3; i++ {
		go ctxAwareWorker(ctx, i, jobs, results)
	}

	// Producer: send 5 jobs, but workers might not finish all before timeout
	go func() {
		defer close(jobs)
		for j := 1; j <= 5; j++ {
			fmt.Println("[producer] sending job", j)
			jobs <- j
		}
	}()

	// Collect results until:
	// - we get all results, or
	// - context is done (timeout), or
	// - jobs channel closes and workers exit
	collected := 0
	expected := 5

loop:
	for {
		select {
		case r := <-results:
			fmt.Println("[main] got result:", r)
			collected++
			if collected == expected {
				fmt.Println("[main] got all results")
				break loop
			}
		case <-ctx.Done():
			fmt.Println("[main] ctx done in demoWorkersWithContext:", ctx.Err())
			break loop
		}
	}

	// Small sleep just to let workers print their exit logs
	time.Sleep(200 * time.Millisecond)
}
