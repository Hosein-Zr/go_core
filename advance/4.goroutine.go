// File: goroutine_core_concepts.go
//
// This file is a mini “course” on goroutines ONLY.
// ❗ Intentionally NO channels, mutexes, WaitGroups, etc. — only goroutines.
//
// You can run it with:
//   go run goroutine_core_concepts.go
//
// Read the comments carefully; they explain the key concepts.

package advance

import (
	"fmt"
	"runtime"
	"time"
)

func GorutineGolang() {
	fmt.Println("=== 1. What is a goroutine? Basic creation ===")
	basicGoroutine()
	time.Sleep(500 * time.Millisecond) // give goroutine time to run

	fmt.Println("\n=== 2. Main goroutine vs other goroutines (lifetime) ===")
	mainDoesNotWaitAutomatically()

	fmt.Println("\n=== 3. Goroutines are concurrent, not ordered ===")
	nonDeterministicOrder()
	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n=== 4. Concurrency vs parallelism (GOMAXPROCS) ===")
	concurrencyVsParallelism()

	fmt.Println("\n=== 5. Goroutines are lightweight (many goroutines) ===")
	manyGoroutines()
	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n=== 6. Capturing loop variables in goroutines (COMMON BUG) ===")
	captureLoopVariableBug()
	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n=== 7. Data races with shared state (why sync is needed) ===")
	dataRaceExample()
	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n=== 8. Yielding the scheduler: runtime.Gosched ===")
	yieldingScheduler()
	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n=== 9. Ending a goroutine early with runtime.Goexit ===")
	goexitExample()
	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n=== 10. Panic behavior in goroutines (read comments) ===")
	// NOTE: running panicInGoroutine() will CRASH the whole program.
	// Uncomment the next line to experiment, but expect a panic.
	// panicInGoroutine()

	fmt.Println("\nDone (without triggering panic example).")
}

/*
1. What is a goroutine?

- A goroutine is a lightweight concurrent function managed by the Go runtime,
  not by the OS directly.
- You start a goroutine with the `go` keyword in front of a function call.
- It runs CONCURRENTLY with the code that started it.

Key points:
- `go f()` does NOT block; it schedules `f` to run “soon”.
- You do NOT know *when* exactly it will run relative to the caller.
*/
func basicGoroutine() {
	fmt.Println("main: starting a goroutine...")

	// This function will run in a separate goroutine.
	go func() {
		fmt.Println("goroutine: hello from a separate goroutine!")
	}()

	// main keeps running immediately:
	fmt.Println("main: I keep running without waiting.")
}

/*
2. Main goroutine vs other goroutines (lifetime)

- The `main` function runs in the “main goroutine”.
- When `main` returns, the entire program ends.
- It does NOT wait for other goroutines to finish automatically.

This function shows what happens if we start a goroutine and exit too quickly.
*/
func mainDoesNotWaitAutomatically() {
	fmt.Println("mainDoesNotWaitAutomatically: starting a short-lived goroutine")

	// This goroutine may or may not get a chance to print
	// if the program exits immediately after this function.
	go func() {
		// Simulate some work:
		time.Sleep(100 * time.Millisecond)
		fmt.Println("goroutine: I might not run if main exits too soon!")
	}()

	fmt.Println("mainDoesNotWaitAutomatically: returning (program may exit soon)")
	// In this file, main() continues to run more examples,
	// but if THIS were the whole program and main() returned here,
	// the goroutine above could be killed before it runs.
}

/*
3. Goroutines are concurrent, not ordered

- If you start several goroutines that print numbers, the order of prints
  is NOT guaranteed.
- Scheduling is handled by the runtime and OS; you must assume non-determinism.
*/
func nonDeterministicOrder() {
	for i := 0; i < 5; i++ {
		// Start multiple goroutines that print "i"
		go func(n int) {
			fmt.Printf("nonDeterministicOrder goroutine: %d\n", n)
		}(i) // pass i as an argument (correct way; see later for the bug)
	}
	// We sleep a bit so we can actually see the output in this demo.
}

/*
4. Concurrency vs parallelism (GOMAXPROCS)

- Concurrency: ability to manage many tasks at once (interleaving).
- Parallelism: actually running on multiple CPU cores at the same time.

- `runtime.GOMAXPROCS(n)` controls how many OS threads can run Go code
  simultaneously (max parallelism for goroutines).
- If n = 1: many goroutines, but only 1 OS thread executes them (no parallelism).
- If n >= number of cores: more parallelism is possible.

This function doesn't *prove* parallelism but shows how to configure it.
*/
func concurrencyVsParallelism() {
	fmt.Printf("Default GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))

	// Example: Force 1 OS thread (single-core style).
	prev := runtime.GOMAXPROCS(1)
	fmt.Printf("Temporarily set GOMAXPROCS to 1 (previous: %d)\n", prev)

	// Run some busy goroutines – they will *time-share* a single OS thread.
	for i := 0; i < 3; i++ {
		go func(id int) {
			start := time.Now()
			for time.Since(start) < 50*time.Millisecond {
				// simulate CPU work
			}
			fmt.Printf("goroutine %d finished CPU work (GOMAXPROCS = 1)\n", id)
		}(i)
	}

	time.Sleep(100 * time.Millisecond)

	// Restore to default (0 means "use number of cores").
	runtime.GOMAXPROCS(0)
	fmt.Printf("Restored GOMAXPROCS to default (%d)\n", runtime.GOMAXPROCS(0))
}

/*
5. Goroutines are lightweight (many goroutines)

- Each goroutine starts with a small stack (a few KB) which grows/shrinks as needed.
- This makes it feasible to have thousands or even millions of goroutines,
  unlike OS threads which are heavier.

This function starts many goroutines doing tiny work.
*/
func manyGoroutines() {
	const n = 1000 // Small number for demo; real programs can use much more.
	done := 0

	for i := 0; i < n; i++ {
		go func() {
			// fake work
			time.Sleep(1 * time.Millisecond)
			// increment done (this is a data race; see next section)
			done++
		}()
	}

	// Wait a bit so most of them can run.
	time.Sleep(20 * time.Millisecond)
	fmt.Printf("manyGoroutines: started %d goroutines (done ~ %d, data race!)\n", n, done)
	// ⚠ This also shows why you need synchronization to safely modify shared variables.
}

/*
6. Capturing loop variables in goroutines (COMMON BUG)

- When you write a loop and start goroutines inside it, you must be careful how
  you capture variables.

BUGGY pattern:
	for i := 0; i < 5; i++ {
		go func() {
			fmt.Println(i)
		}()
	}

- All goroutines share the SAME `i` variable, and by the time they run,
  `i` is usually 5, so you often see repeated 4/5 etc.

CORRECT pattern:
- Capture the value of `i` as a parameter to the goroutine’s function.
*/
func captureLoopVariableBug() {
	fmt.Println("captureLoopVariableBug: demonstrating incorrect and correct patterns")

	// BUGGY:
	fmt.Println("BUGGY version (all usually print the same number):")
	for i := 0; i < 5; i++ {
		go func() {
			// i here refers to the loop variable, which changes over time.
			fmt.Printf("BUGGY goroutine sees i = %d\n", i)
		}()
	}

	// CORRECT:
	fmt.Println("CORRECT version (each goroutine gets its own copy):")
	for i := 0; i < 5; i++ {
		go func(n int) {
			fmt.Printf("CORRECT goroutine sees n = %d\n", n)
		}(i) // pass i as argument
	}
}

/*
7. Data races with shared state (why sync is needed)

- Goroutines share memory; they are *not* isolated by default.
- If multiple goroutines read and write the same variable without synchronization,
  you get a DATA RACE (undefined behavior in Go memory model).

- This example intentionally has a race to show the concept.
  In real code you must use synchronization (mutexes, channels, atomics, etc.).
*/
func dataRaceExample() {
	counter := 0

	for i := 0; i < 1000; i++ {
		go func() {
			// This increment is NOT atomic; multiple goroutines will collide.
			counter++
		}()
	}

	time.Sleep(20 * time.Millisecond)
	fmt.Printf("dataRaceExample: counter = %d (should be 1000, but it won't be!)\n", counter)

	// If you run with:
	//   go run -race goroutine_core_concepts.go
	// the race detector will warn about this data race.
}

/*
8. Yielding the scheduler: runtime.Gosched

- Go’s scheduler decides when to pause one goroutine and run another.
- `runtime.Gosched()` voluntarily yields the processor, allowing other goroutines to run.
- Usually you don’t need this (scheduler is preemptive), but it's useful to know.

This example shows goroutines interleaving with explicit yields.
*/
func yieldingScheduler() {
	fmt.Println("yieldingScheduler: starting two goroutines that yield repeatedly")

	go func() {
		for i := 0; i < 3; i++ {
			fmt.Printf("A %d\n", i)
			runtime.Gosched() // yield to other goroutines
		}
	}()

	go func() {
		for i := 0; i < 3; i++ {
			fmt.Printf("B %d\n", i)
			runtime.Gosched()
		}
	}()
}

/*
9. Ending a goroutine early with runtime.Goexit

- `runtime.Goexit()` stops the current goroutine immediately.
- It runs all deferred functions in that goroutine, then exits it.
- It does NOT affect other goroutines.

This example shows a goroutine exiting early.
*/
func goexitExample() {
	go func() {
		defer fmt.Println("goexitExample: deferred message in goroutine (runs before exit)")

		fmt.Println("goexitExample: goroutine about to call runtime.Goexit()")
		runtime.Goexit()

		// This line is NEVER reached.
		fmt.Println("goexitExample: you will NEVER see this line")
	}()

	// Give the goroutine time to run.
	time.Sleep(20 * time.Millisecond)
}

/*
10. Panic behavior in goroutines

- A panic in ANY goroutine that is NOT recovered (via `recover()`) will crash
  the entire program with a stack trace.
- It’s not limited to main goroutine.

This example is NOT called by default to avoid crashing every run.
Uncomment its call in main() to experiment.
*/
func panicInGoroutine() {
	go func() {
		fmt.Println("panicInGoroutine: about to panic in goroutine")
		panic("boom from goroutine")
	}()

	// Sleep a bit to let panic happen:
	time.Sleep(50 * time.Millisecond)
	fmt.Println("If you see this, panic did not happen yet (unlikely).")
}

/*
Summary of core goroutine concepts covered in this file:

- What a goroutine is and how to start one (`go f()`).
- Goroutines run concurrently with the caller; no guaranteed order.
- `main` goroutine: when main() returns, program ends (kills other goroutines).
- Concurrency vs parallelism and GOMAXPROCS.
- Goroutines are lightweight; you can start many of them (dynamic stacks).
- Common bug with capturing loop variables.
- Shared state ⇒ possible data races (need sync primitives; not shown here).
- Scheduler behavior and runtime.Gosched (yielding).
- Ending a goroutine early with runtime.Goexit.
- Panic in a goroutine crashes the whole program if not recovered.

To really internalize these, try:
- Commenting/uncommenting different calls in main().
- Running with `go run -race` to see data race warnings.
- Changing sleep durations and seeing how behavior changes.
*/
