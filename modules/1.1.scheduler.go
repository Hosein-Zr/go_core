package modules

import (
    "fmt"      // for printing output to the console
    "runtime"  // gives access to runtime info (GOMAXPROCS, NumGoroutine, etc.)
    "sync"     // WaitGroup used to wait for goroutines to finish
    "time"     // used to simulate work with Sleep
)

// SchedulerDemo is the entry point for this demo.
// Call this from main.go to see how multiple goroutines
// are scheduled on a limited number of OS threads / processors.
func SchedulerDemo() {
    fmt.Println("=== Scheduler Demo (G-M-P Model) ===")

    // GOMAXPROCS controls how many OS threads can execute Go code simultaneously.
    // It effectively sets the number of "P" (processors) in the runtime.
    // Here we force it to 2 so we can imagine we have 2 "virtual CPUs" for Go.
    runtime.GOMAXPROCS(2)

    // We will start 10 goroutines and wait for all of them to finish.
    var wg sync.WaitGroup
    wg.Add(10)

    // Start 10 goroutines. Each one will simulate a small unit of work.
    for i := 0; i < 10; i++ {
        // Capture i as 'id' to avoid the common closure gotcha.
        id := i

        // 'go' keyword creates a new goroutine (a new "G").
        go func() {
            // When this goroutine finishes, it signals the WaitGroup.
            defer wg.Done()

            // This function does some trivial work and prints info.
            doWork(id)
        }()
    }

    // Wait until all 10 goroutines have called Done().
    wg.Wait()

    fmt.Println("=== Scheduler Demo Finished ===")
}

// doWork simulates some work inside a goroutine.
// We print info about which goroutine we are in and how many goroutines exist.
func doWork(id int) {
    // NumGoroutine returns the number of goroutines that currently exist
    // (not only the running ones). This is just to show scale.
    currentG := runtime.NumGoroutine()

    fmt.Printf(
        "[goroutine %d] starting | total goroutines now: %d\n",
        id,
        currentG,
    )

    // Simulate CPU-bound work: a small loop that does something.
    // This gives the scheduler some opportunity to switch goroutines,
    // especially with preemption in newer Go versions.
    sum := 0
    for i := 0; i < 1_000_000; i++ {
        sum += i
    }

    // Use the result so the compiler doesn't optimize it away.
    if sum%2 == 0 {
        // Sleep yields the goroutine and lets the scheduler pick another G.
        // This also simulates an I/O wait or blocking operation.
        time.Sleep(10 * time.Millisecond)
    }

    // At the end of the work, we print a message.
    fmt.Printf(
        "[goroutine %d] finished work (sum=%d) | total goroutines now: %d\n",
        id,
        sum,
        runtime.NumGoroutine(),
    )
}
