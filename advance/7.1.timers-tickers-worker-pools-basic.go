// File: timers_tickers_workerpool.go
package advance

import (
	"fmt"
	"time"
)

/*
	============================================================
	      TIMERS, TICKERS & WORKER POOLS IN GO
	============================================================

	We cover:

	1) time.Timer – one-shot deadlines & reset
	2) time.Ticker – periodic events (heartbeats, schedules)
	3) Worker pool pattern using channels
	4) Rate-limited job dispatch using a Ticker

	This file is about *scheduling + concurrency*:
	- when things happen
	- how often they happen
	- how many run at once
*/

func ContextworkerPoolGolang() {
	fmt.Println("=== 1) Timer basics (one-shot deadlines) ===")
	demoTimerBasic()
	fmt.Println()

	fmt.Println("=== 2) Ticker basics (periodic events) ===")
	demoTickerBasic()
	fmt.Println()

	fmt.Println("=== 3) Fixed-size worker pool ===")
	demoWorkerPool()
	fmt.Println()

	fmt.Println("=== 4) Rate-limited job dispatch with Ticker ===")
	demoRateLimitedDispatch()
	fmt.Println()
}

/*
------------------------------------------------------------
1) TIMER BASICS
------------------------------------------------------------

Timer is a one-shot event in the future.

- time.After(d)         → convenience, creates & waits on a timer
- time.NewTimer(d)      → explicit timer, can Stop() or Reset()

Use case:
- "If X doesn't happen in 500ms, do fallback".
*/

func demoTimerBasic() {
	fmt.Println("[timer] waiting up to 500ms for some event...")

	timer := time.NewTimer(500 * time.Millisecond)
	defer timer.Stop() // good practice: avoid leaks if you reset/stop timers

	event := make(chan struct{})

	// Simulate event happening at 300ms
	go func() {
		time.Sleep(300 * time.Millisecond)
		event <- struct{}{}
	}()

	select {
	case <-event:
		fmt.Println("[timer] event arrived before deadline")
	case <-timer.C:
		fmt.Println("[timer] deadline reached, doing fallback")
	}
}

/*
------------------------------------------------------------
2) TICKER BASICS
------------------------------------------------------------

Ticker generates events at a fixed interval.

Use cases:
- heartbeats
- periodic metrics
- scheduled checks (cleanup, refresh, etc.)

ALWAYS call ticker.Stop() when done to avoid leaks.
*/

func demoTickerBasic() {
	fmt.Println("[ticker] emitting ticks every 200ms, 5 times")

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for i := 1; i <= 5; i++ {
		<-ticker.C
		fmt.Printf("[ticker] tick %d at %v\n", i, time.Now().Format("15:04:05.000"))
	}

	fmt.Println("[ticker] done")
}

/*
------------------------------------------------------------
3) FIXED-SIZE WORKER POOL
------------------------------------------------------------

Pattern:

- `jobs` channel carries work (e.g. IDs, payloads).
- `results` channel collects outputs.
- N workers:
    for job := range jobs { process(job) }

- Producer sends M jobs then closes `jobs`.
- Consumer reads all results.

Use case:
- Limit concurrency while processing a large list: DB, HTTP calls, etc.
*/

func worker1(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Printf("[worker %d] processing job %d\n", id, j)
		// Simulate work
		time.Sleep(250 * time.Millisecond)
		results <- j * j // return j^2 as result
	}
	fmt.Printf("[worker %d] no more jobs, exiting\n", id)
}

func demoWorkerPool() {
	const (
		numWorkers = 3
		numJobs    = 7
	)

	jobs := make(chan int)
	results := make(chan int)

	// Start workers
	for i := 1; i <= numWorkers; i++ {
		go worker1(i, jobs, results)
	}

	// Producer: send jobs
	go func() {
		for j := 1; j <= numJobs; j++ {
			fmt.Println("[producer] sending job", j)
			jobs <- j
		}
		close(jobs)
	}()

	// Collect results
	for i := 0; i < numJobs; i++ {
		res := <-results
		fmt.Println("[main] got result:", res)
	}
	fmt.Println("[main] worker pool completed")
}

/*
------------------------------------------------------------
4) RATE-LIMITED JOB DISPATCH USING TICKER
------------------------------------------------------------

Use case:

- You have many jobs, but you must not exceed some rate:
  e.g. 5 HTTP requests per second to an API.

Pattern:

- Ticker defines the max rate (e.g. one tick every 200ms).
- Before sending each job to workers, wait for <-ticker.C.
- This effectively enforces "no more than N jobs per second".

We reuse workers from a simple pattern: workers will process jobs
as they receive them; dispatch is throttled.
*/

func rateLimitedWorker(id int, jobs <-chan int) {
	for j := range jobs {
		fmt.Printf("[RL-worker %d] processing job %d at %s\n",
			id, j, time.Now().Format("15:04:05.000"))
		time.Sleep(300 * time.Millisecond) // simulate work
	}
	fmt.Printf("[RL-worker %d] exiting\n", id)
}

func demoRateLimitedDispatch() {
	const (
		numWorkers   = 2
		numJobs      = 10
		interval     = 200 * time.Millisecond // 5 jobs/sec max
		description  = "max ~5 jobs/sec"
	)

	fmt.Println("[rate-limit] starting, ", description)

	jobs := make(chan int)

	// Start workers
	for i := 1; i <= numWorkers; i++ {
		go rateLimitedWorker(i, jobs)
	}

	// Ticker defines our rate
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Dispatch jobs at rate defined by ticker
	go func() {
		for j := 1; j <= numJobs; j++ {
			<-ticker.C // wait for next "slot"
			fmt.Printf("[dispatcher] sending job %d at %s\n",
				j, time.Now().Format("15:04:05.000"))
			jobs <- j
		}
		close(jobs)
	}()

	// Wait long enough for all jobs to finish (demo style)
	time.Sleep(4 * time.Second)
	fmt.Println("[rate-limit] finished")
}
