// File: timers_tickers_worker_pools.go
package advance

import (
	"fmt"
	"time"
)

/*
	============================================================
	       TIMERS, TICKERS, AND WORKER POOLS IN GO
	============================================================

	Concept overview:

	1) Timers (time.Timer)
	   - Fire ONCE after a specific duration.
	   - Used for one-shot scheduling, delayed actions, timeouts.
	   - Key funcs:
	       time.After(d)          → receive-only channel, fire once
	       time.NewTimer(d)       → *Timer, can Stop/Reset

	2) Tickers (time.Ticker)
	   - Fire REPEATEDLY at fixed intervals.
	   - Used for periodic tasks, heartbeats, simple rate limiting.
	   - Key funcs:
	       time.NewTicker(d)      → *Ticker, must Stop()

	3) Worker pools
	   - A fixed number of goroutines (workers) process jobs from a channel.
	   - Benefits: control concurrency, reuse workers, backpressure.
	   - Can be combined with Tickers for rate limiting or scheduling.

	This file has 4 demos:

	  1) demoTimerBasic          - simple one-shot timer with time.After
	  2) demoTimerStopAndReset   - proper use of NewTimer, Stop(), Reset()
	  3) demoTickerBasic         - periodic ticks + stopping a ticker
	  4) demoWorkerPoolBasic     - core worker pool with jobs/results
	  5) demoWorkerPoolRateLimit - worker pool + ticker as simple rate limiter
*/

func TimerWorkPoolGolnag() {
	fmt.Println("=== 1) Timer basic (one-shot scheduling) ===")
	demoTimerBasic()
	fmt.Println()

	fmt.Println("=== 2) Timer Stop and Reset (manual control) ===")
	demoTimerStopAndReset()
	fmt.Println()

	fmt.Println("=== 3) Ticker basic (periodic scheduling) ===")
	demoTickerBasic()
	fmt.Println()

	fmt.Println("=== 4) Worker pool: jobs + results ===")
	demoWorkerPoolBasic()
	fmt.Println()

	fmt.Println("=== 5) Worker pool + Ticker as rate limiter ===")
	demoWorkerPoolRateLimit()
	fmt.Println()
}

//////////////////////////////////////////////////////////////
// 1) Timer basic: time.After (one-shot delay)
//////////////////////////////////////////////////////////////

/*
demoTimerBasic:

- Use time.After(d) to schedule a one-shot action.
- After d, the channel from time.After sends the current time.
- This is the simplest timer pattern (no manual stop/reset).
*/
func demoTimerBasic1() {
	fmt.Println("[demoTimerBasic] scheduling event in 500ms...")

	// time.After returns a channel that will receive a time.Time once.
	// This receive blocks until 500ms have elapsed.
	<-time.After(500 * time.Millisecond)

	fmt.Println("[demoTimerBasic] timer fired after ~500ms")
}

//////////////////////////////////////////////////////////////
// 2) Timer Stop and Reset: time.NewTimer
//////////////////////////////////////////////////////////////

/*
demoTimerStopAndReset:

- Use time.NewTimer when you want to:
    * cancel a timer before it fires (Stop)
    * reuse the same timer with a new duration (Reset)

Important notes (real-world stuff):

- If Stop() returns false, the timer has already fired or been stopped.
- When reusing a timer, ensure its channel is drained before Reset()
  if it could have fired, otherwise you can get unexpected extra events.
*/
func demoTimerStopAndReset() {
	fmt.Println("[demoTimerStopAndReset] create a 1s timer")

	// Create a new timer that will fire after 1 second.
	timer := time.NewTimer(1 * time.Second)

	// We will cancel it earlier, after 300ms.
	time.Sleep(300 * time.Millisecond)

	// Stop returns true if the timer was active (hasn't fired yet).
	if timer.Stop() {
		fmt.Println("[demoTimerStopAndReset] timer stopped before firing")
	} else {
		fmt.Println("[demoTimerStopAndReset] timer already fired (would need to drain channel)")
	}

	// Now we can safely reuse the timer with Reset.
	fmt.Println("[demoTimerStopAndReset] resetting timer to 400ms")
	timer.Reset(400 * time.Millisecond)

	// Wait for the new firing event.
	t := <-timer.C
	fmt.Println("[demoTimerStopAndReset] timer fired at:", t.Format("15:04:05.000"))
}

//////////////////////////////////////////////////////////////
// 3) Ticker basic: periodic scheduling
//////////////////////////////////////////////////////////////

/*
demoTickerBasic:

- time.NewTicker(d) sends the current time on ticker.C every d.
- You MUST call ticker.Stop() when done, otherwise:
    - the internal goroutine leaks
    - you accumulate unnecessary timers

Pattern:

    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    done := time.After(totalDuration)

    for {
        select {
        case t := <-ticker.C:
            // periodic work
        case <-done:
            // exit loop
            return
        }
    }
*/
func demoTickerBasic1() {
	fmt.Println("[demoTickerBasic] start ticker: 200ms interval, run ~1s")

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop() // always Stop when finished

	// We'll exit after ~1 second using time.After
	timeout := time.After(1 * time.Second)

	for {
		select {
		case t := <-ticker.C:
			fmt.Println("[demoTickerBasic] tick at", t.Format("15:04:05.000"))
		case <-timeout:
			fmt.Println("[demoTickerBasic] timeout reached, stopping ticker loop")
			return
		}
	}
}

//////////////////////////////////////////////////////////////
// 4) Worker pool: jobs + results
//////////////////////////////////////////////////////////////

/*
worker:

- Reads jobs from `jobs` channel until it is closed.
- Simulates processing (Sleep).
- Sends result to `results`.

We DON'T use sync.WaitGroup here on purpose,
because your concurrency roadmap introduces WaitGroups later.
We show a pure channel-based pattern.

Key points:

- Closing `jobs` means: "no more incoming work".
- Each worker's `for job := range jobs` exits when `jobs` is closed.
- We know how many jobs exist, so main can read that many results.
*/
func worker2(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs { // loop ends when jobs is closed
		fmt.Printf("[worker %d] processing job %d\n", id, j)
		// Simulate work:
		time.Sleep(250 * time.Millisecond)
		// Write result:
		results <- j * 2
	}
	fmt.Printf("[worker %d] no more jobs, exiting\n", id)
}

func demoWorkerPoolBasic() {
	const (
		numWorkers = 3
		numJobs    = 5
	)

	jobs := make(chan int)
	results := make(chan int)

	// Start a fixed number of workers.
	for w := 1; w <= numWorkers; w++ {
		go worker2(w, jobs, results)
	}

	// Producer: send jobs then close the channel.
	go func() {
		for j := 1; j <= numJobs; j++ {
			fmt.Println("[producer] sending job", j)
			jobs <- j
		}
		close(jobs) // signal no more jobs
	}()

	// Collect exactly numJobs results.
	for i := 0; i < numJobs; i++ {
		res := <-results
		fmt.Println("[main] got result:", res)
	}

	// We don't strictly wait for workers to print their "exiting" log here,
	// but in a real app you can sync them with WaitGroup or a done channel.
	time.Sleep(200 * time.Millisecond)
	fmt.Println("[demoWorkerPoolBasic] all results received")
}

//////////////////////////////////////////////////////////////
// 5) Worker pool + Ticker as simple rate limiter
//////////////////////////////////////////////////////////////

/*
demoWorkerPoolRateLimit:

Goal:
- We have a worker pool, but we want to ensure jobs are processed
  at a max rate (e.g. "at most 1 job every 200ms").

Idea:
- Use a Ticker as a "token generator".
- Each tick allows one job to be taken from the jobs channel.

Pattern:
- jobs channel holds pending work.
- ticker.C controls when a job is *allowed* to start.
- Workers still process concurrently, but job *start* rate is bounded.

This is a simple local rate limiter (not distributed).
*/
func rateLimitedWorker1(id int, startTokens <-chan time.Time, jobs <-chan int, results chan<- int) {
	for {
		select {
		case <-startTokens:
			// We got a "permission tick", now try to get a job.
			job, ok := <-jobs
			if !ok {
				fmt.Printf("[rateWorker %d] jobs closed, exiting\n", id)
				return
			}
			fmt.Printf("[rateWorker %d] starting job %d (tick-based)\n", id, job)
			// Simulate some processing work:
			time.Sleep(150 * time.Millisecond)
			results <- job * 10 // arbitrary "heavier" transform
		}
	}
}

func demoWorkerPoolRateLimit() {
	const (
		numWorkers = 2
		numJobs    = 6
		interval   = 200 * time.Millisecond // rate: 1 job per 200ms
	)

	jobs := make(chan int, numJobs) // buffered to simulate a queue
	results := make(chan int)

	// Fill the queue quickly (producer much faster than processing).
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs) // no more new jobs arriving
	fmt.Println("[demoWorkerPoolRateLimit] queued all jobs instantly")

	// Ticker acts as the rate limiter: each tick gives "permission"
	// for ONE job start somewhere in the system.
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Start workers that consume jobs only when ticker ticks.
	for w := 1; w <= numWorkers; w++ {
		go rateLimitedWorker1(w, ticker.C, jobs, results)
	}

	// Collect results for all jobs.
	for i := 0; i < numJobs; i++ {
		r := <-results
		fmt.Println("[main] got rate-limited result:", r)
	}

	// Give workers a moment to print their exit logs.
	time.Sleep(200 * time.Millisecond)
	fmt.Println("[demoWorkerPoolRateLimit] all jobs processed under rate limit")
}
