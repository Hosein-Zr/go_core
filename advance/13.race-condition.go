// File: race_conditions_demo.go
package advance

import (
	"fmt"
	"sync"
	"time"
)

/*
	============================================================
	                      RACE CONDITIONS
	============================================================

	WHAT is a race condition?

	- Two or more goroutines access the same memory location,
	  at least one is a write, and there is NO proper synchronization.

	RESULT:

	- Non-deterministic behavior (different results on each run)
	- Data corruption, crashes, "concurrent map writes" panic, etc.
	- Very hard to debug if you don't design for it.

	How to *detect* in Go:

	    go run -race race_conditions_demo.go
	    go test -race ./...

	The `-race` flag uses Go's race detector, which will print warnings
	like "WARNING: DATA RACE" and stack traces.

	This file has 4 demos:

	  1) Naive shared counter (classic race)
	  2) Concurrent map access (can panic)
	  3) Fix 1: Mutex
	  4) Fix 2: Channel + stateful goroutine (ownership)

	Each demo is isolated and called from main().
*/

func RaceConditionGolang() {
	fmt.Println("=== 1) Naive shared counter (race) ===")
	demoNaiveCounterRace1()
	fmt.Println()

	fmt.Println("=== 2) Concurrent map access (race + possible panic) ===")
	demoMapRace()
	fmt.Println()

	fmt.Println("=== 3) Fix with sync.Mutex ===")
	demoMutexFix()
	fmt.Println()

	fmt.Println("=== 4) Fix with channels (state ownership) ===")
	demoChannelFix()
	fmt.Println()
}

//////////////////////////////////////////////////////////////
// 1) Naive shared counter (race)
//////////////////////////////////////////////////////////////

/*
demoNaiveCounterRace:

- Many goroutines increment the same integer without any lock.
- `counter++` is NOT atomic; it's:
      load -> add -> store
- Two goroutines can interleave these steps and "lose" increments.

If you run this with:

    go run -race race_conditions_demo.go

you will see race warnings for this function.
*/

func demoNaiveCounterRace1() {
	var counter int

	const goroutines = 5
	const increments = 1000

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				// RACE: multiple goroutines read/write 'counter' at same time
				counter++
				// Making it slower makes race more visible
				if j%200 == 0 {
					time.Sleep(1 * time.Millisecond)
				}
			}
		}(i)
	}

	wg.Wait()
	expected := goroutines * increments
	fmt.Printf("[naive] expected %d, got %d (race likely)\n", expected, counter)
	fmt.Println("  → run with `-race` to see detector warnings.")
}

//////////////////////////////////////////////////////////////
// 2) Concurrent map access (race + possible panic)
//////////////////////////////////////////////////////////////

/*
demoMapRace:

- Go's built-in map is NOT safe for concurrent write/read.
- Writing to a map from 2 goroutines without sync can cause:

    fatal error: concurrent map writes

  or silent corruption.

We deliberately keep this demo small. With `-race` you will see it.
*/

func demoMapRace() {
	m := make(map[int]int)

	var wg sync.WaitGroup
	wg.Add(2)

	// Writer 1
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			m[i] = i
		}
	}()

	// Writer 2
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = m[i]
		}
	}()

	wg.Wait()
	fmt.Println("[map race] completed (but unsafe!) — try `-race` to see warnings.")
}

//////////////////////////////////////////////////////////////
// 3) Fix with sync.Mutex
//////////////////////////////////////////////////////////////

/*
demoMutexFix:

We fix the shared counter race with a Mutex:

    var mu sync.Mutex
    mu.Lock()
    counter++
    mu.Unlock()

RULES:

- Every access (read or write) to the shared variable must be
  protected by the same mutex.
- Think "critical section": only one goroutine can be inside.
*/

func demoMutexFix() {
	var counter int
	var mu sync.Mutex

	const goroutines = 5
	const increments = 1000

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				mu.Lock()
				counter++
				mu.Unlock()
				if j%200 == 0 {
					time.Sleep(1 * time.Millisecond)
				}
			}
		}(i)
	}

	wg.Wait()
	expected := goroutines * increments
	fmt.Printf("[mutex fix] expected %d, got %d (no race)\n", expected, counter)
}

//////////////////////////////////////////////////////////////
// 4) Fix with channels (stateful goroutine)
//////////////////////////////////////////////////////////////

/*
demoChannelFix:

Another way to avoid races: don't share the variable AT ALL.

- One goroutine "owns" the counter.
- Other goroutines send it "increment" messages via a channel.
- Only the owner goroutine touches the counter, so no race.

This is "stateful goroutine / actor" style.
*/

type incReq struct {
	delta int
	resp  chan int
}

func counterServer(reqs <-chan incReq) {
	counter := 0
	for r := range reqs {
		counter += r.delta
		if r.resp != nil {
			r.resp <- counter
		}
	}
}

func demoChannelFix() {
	reqs := make(chan incReq)
	go counterServer(reqs)

	const goroutines = 5
	const increments = 1000

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				reqs <- incReq{delta: 1}
			}
		}()
	}

	wg.Wait()

	// ask server for final value
	reply := make(chan int)
	reqs <- incReq{delta: 0, resp: reply}
	final := <-reply

	expected := goroutines * increments
	fmt.Printf("[channel fix] expected %d, got %d (no shared-memory race)\n", expected, final)

	close(reqs)
}

/*
============================================================
Takeaways
============================================================

1) Race = multiple goroutines touching same variable at same time,
   with at least one write, and no proper sync.

2) Go gives you a race detector:
       go run -race file.go
       go test -race ./...

3) Ways to fix:

   - Mutex / RWMutex:
       * Guard a critical section around shared state.
       * Simple for small, localized shared data.

   - Channels + state ownership:
       * One goroutine owns the state; others send it messages.
       * Often more "Go-ish" and scales nicely for complex state.

4) NEVER ignore race detector warnings.
   Racy code might work on your machine and explode in production.
*/
