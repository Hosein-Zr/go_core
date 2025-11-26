// File: waitgroups_demo.go
package advance

import (
	"context"
	"fmt"
	"sync"
	"time"
)

/*
	============================================================
	                     sync.WaitGroup
	============================================================

	WHAT IS A WaitGroup?

	- A counter for goroutines.
	- You say how many goroutines you are waiting for (Add),
	  then each goroutine calls Done when finished.
	- Wait() blocks until the counter returns to zero.

	IMPORTANT RULES:

	1) Pattern:
	     var wg sync.WaitGroup
	     wg.Add(N)         // N goroutines to wait for
	     go func() {
	         defer wg.Done()
	         ...work...
	     }()
	     wg.Wait()         // blocks until all Done() called

	2) You must NEVER:
	   - Call Add() concurrently in an unsafe way relative to Wait()
	   - Call Done() more times than Add() (panic: negative counter)
	   - Forget Done() (Wait will block forever)

	3) WaitGroup is for WAITING, NOT for:
	   - cancellation
	   - signaling "stop"
	   - limiting concurrency
	   For those, use context, channels, semaphores, etc.

	This file has 4 demos:

	  1) Basic: Wait for multiple goroutines
	  2) Worker pool + WaitGroup (instead of channel-based “done”)
	  3) WaitGroup + context for proper shutdown
	  4) Common pitfalls (explained with comments, safe examples)
*/

func WaitGroupGolang() {
	fmt.Println("=== 1) Basic WaitGroup usage ===")
	demoBasicWaitGroup()
	fmt.Println()

	fmt.Println("=== 2) Worker pool with WaitGroup ===")
	demoWorkerPoolWithWaitGroup()
	fmt.Println()

	fmt.Println("=== 3) WaitGroup + context for graceful shutdown ===")
	demoWaitGroupWithContext()
	fmt.Println()

	fmt.Println("=== 4) Pitfalls & patterns (explained) ===")
	demoWaitGroupPitfallsExplained()
	fmt.Println()
}

//////////////////////////////////////////////////////////////
// 1) Basic WaitGroup usage
//////////////////////////////////////////////////////////////

/*
demoBasicWaitGroup:

- We start N goroutines doing some work.
- We use WaitGroup to wait for all of them.

Key ideas:

- wg.Add(N) must be done BEFORE the goroutines start (or at least
  before they could call Done / exit logic).
- Each goroutine calls defer wg.Done() at the top,
  so we don’t forget it even if we return early.
*/

func demoBasicWaitGroup() {
	var wg sync.WaitGroup
	workerCount := 3

	wg.Add(workerCount) // we will launch exactly 3 goroutines

	for i := 1; i <= workerCount; i++ {
		go func(id int) {
			defer wg.Done() // ensure counter decremented when goroutine exits

			fmt.Printf("[basic worker %d] starting work\n", id)
			time.Sleep(time.Duration(200*id) * time.Millisecond)
			fmt.Printf("[basic worker %d] finished work\n", id)
		}(i)
	}

	fmt.Println("[main] waiting for basic workers...")
	wg.Wait()
	fmt.Println("[main] all basic workers done")
}

//////////////////////////////////////////////////////////////
// 2) Worker pool + WaitGroup
//////////////////////////////////////////////////////////////

/*
demoWorkerPoolWithWaitGroup:

- Similar to our earlier channel-based worker pool,
  but now we use WaitGroup to know when ALL workers are done.

Structure:

- jobs    chan int
- results chan int
- N workers reading from jobs.
- Producer closes jobs when finished.
- Each worker:
    for j := range jobs { ... }
  and calls wg.Done() when the loop is over.
- Main:
    - starts workers
    - sends jobs + closes jobs
    - waits on wg.Wait()
    - then closes results once all workers are done
*/

func poolWorker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	// Ensure we always signal completion
	defer wg.Done()

	for j := range jobs { // loop exits when jobs is closed
		fmt.Printf("[pool worker %d] processing job %d\n", id, j)
		time.Sleep(200 * time.Millisecond)
		results <- j * 3
	}
	fmt.Printf("[pool worker %d] no more jobs, exit\n", id)
}

func demoWorkerPoolWithWaitGroup() {
	const (
		numWorkers = 3
		numJobs    = 5
	)

	jobs := make(chan int)
	results := make(chan int)

	var wg sync.WaitGroup
	wg.Add(numWorkers) // we will start 3 workers

	// Start workers
	for w := 1; w <= numWorkers; w++ {
		go poolWorker(w, jobs, results, &wg)
	}

	// Producer: send jobs then close jobs channel
	go func() {
		for j := 1; j <= numJobs; j++ {
			fmt.Println("[producer] sending job", j)
			jobs <- j
		}
		close(jobs)
	}()

	// Another goroutine waits for all workers, then closes results
	go func() {
		wg.Wait()      // blocks until all workers Done()
		close(results) // safe: no worker writes to results after wg.Wait
	}()

	// Main: range over results until closed
	for res := range results {
		fmt.Println("[main] got result:", res)
	}

	fmt.Println("[demoWorkerPoolWithWaitGroup] all results consumed")
}

//////////////////////////////////////////////////////////////
// 3) WaitGroup + context for graceful shutdown
//////////////////////////////////////////////////////////////

/*
demoWaitGroupWithContext:

- WaitGroup is about "wait until all goroutines finished".
- Context is about "tell goroutines to stop".

Typical pattern in servers / services:

- You have a context that can be canceled (OS signal / HTTP shutdown).
- You have background goroutines (workers, consumers, watchers).
- You use:
    - ctx.Done()   → to tell them to exit
    - wg.Wait()    → to wait until they have actually exited

This demo simulates background workers that can run infinitely,
but we cancel them after some time and wait for a clean shutdown.
*/

func ctxWorker(id int, ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("[ctx worker %d] received cancellation: %v, exiting\n", id, ctx.Err())
			return
		default:
			fmt.Printf("[ctx worker %d] doing periodic work...\n", id)
			time.Sleep(200 * time.Millisecond)
		}
	}
}

func demoWaitGroupWithContext() {
	root := context.Background()
	ctx, cancel := context.WithCancel(root)

	var wg sync.WaitGroup
	workerCount := 2

	wg.Add(workerCount)
	for i := 1; i <= workerCount; i++ {
		go ctxWorker(i, ctx, &wg)
	}

	// Let workers run for some time
	time.Sleep(600 * time.Millisecond)

	fmt.Println("[main] initiating graceful shutdown (cancel context)")
	cancel() // tell workers to stop

	fmt.Println("[main] waiting for workers to finish...")
	wg.Wait() // wait until all ctxWorker goroutines have returned
	fmt.Println("[main] all ctx workers stopped cleanly")
}

//////////////////////////////////////////////////////////////
// 4) Pitfalls & patterns (non-crashing illustrations)
//////////////////////////////////////////////////////////////

/*
We *explain* the classic pitfalls, but avoid panicking in this demo.

PITFALLS:

1) Calling Done more times than Add

   var wg sync.WaitGroup
   wg.Add(1)
   wg.Done()
   wg.Done() // panic: negative WaitGroup counter

2) Calling Wait while goroutines are still calling Add (racy pattern)

   - You shouldn't do:
        go func() {
            wg.Add(1) // adding after Wait started can race
            ...
            wg.Done()
        }()
        wg.Wait()

   - The recommended pattern is:
        wg.Add(N) BEFORE starting goroutines.

3) Misusing WaitGroup as cancellation signal

   - WaitGroup can only WAIT; it cannot "notify" goroutines to stop.
   - Goroutines must have some other signal (ctx, channel) to exit early.

In demoWaitGroupPitfallsExplained we show a correct "dynamic Add"
pattern and comment on the wrong ones.
*/

func demoWaitGroupPitfallsExplained() {
	fmt.Println("[demoWaitGroupPitfallsExplained] explaining patterns")

	// CORRECT: pre-calculate number of goroutines and Add once.
	{
		fmt.Println("  - pattern A: Add BEFORE starting goroutines (preferred)")
		var wg sync.WaitGroup
		workers := 2
		wg.Add(workers)

		for i := 1; i <= workers; i++ {
			go func(id int) {
				defer wg.Done()
				fmt.Printf("    [pattern A worker %d] running\n", id)
				time.Sleep(100 * time.Millisecond)
			}(i)
		}

		wg.Wait()
		fmt.Println("    [pattern A] all done")
	}

	// SOMETIMES OK: dynamic Add, but not once Wait has started and ONLY
	// if you control the synchronization very carefully.
	{
		fmt.Println("  - pattern B: dynamic Add but fully controlled (advanced)")

		var wg sync.WaitGroup

		// We ensure that all Add() calls happen before Wait is called.
		taskCount := 0
		for i := 1; i <= 3; i++ {
			wg.Add(1)
			taskCount++
			go func(id int) {
				defer wg.Done()
				fmt.Printf("    [pattern B task %d] running\n", id)
				time.Sleep(80 * time.Millisecond)
			}(i)
		}

		fmt.Printf("    [pattern B] added %d tasks, now calling Wait()\n", taskCount)
		wg.Wait()
		fmt.Println("    [pattern B] all tasks done")
	}

	// WRONG (DON’T DO THIS) – explanation only:
	/*
		// Example of a racy misuse:

		var wg sync.WaitGroup

		go func() {
			// This Add could happen *after* Wait is started, which
			// is not allowed and can cause panics / race.
			wg.Add(1)
			doStuff()
			wg.Done()
		}()

		wg.Wait() // <-- may race with Add above

		// Correct approach: do wg.Add(1) BEFORE starting the goroutine.
	*/

	fmt.Println("  - note: do NOT use WaitGroup for cancellation → use context or channels")
}
