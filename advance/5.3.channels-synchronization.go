// File: channel_synchronization_demo.go
package advance

import (
	"fmt"
	"time"
)

/*
	========================================================
	Channel Synchronization in Go
	========================================================

	Goal: Use channels to control *when* goroutines run and finish.

	We will cover:

	1) Basic one-way signaling with channels
	2) Waiting for multiple goroutines (fan-out / fan-in) using channels
	3) Ping–pong synchronization between goroutines
	4) Broadcast start/stop signals using a closed channel
	5) Limiting concurrency using a buffered channel (semaphore style)

	NOTE:
	- We mostly use `chan struct{}` for "pure signal" channels
	  (no data, just "something happened").
	- `struct{}` is zero-sized → no allocation, idiomatic for signals.
*/

func CahnnelSynchronizationGolang() {
	fmt.Println("=== 1) Basic one-way signaling ===")
	basicOneWaySignal()
	fmt.Println()

	fmt.Println("=== 2) Waiting for multiple workers (fan-out / fan-in) ===")
	waitForWorkersWithChannels()
	fmt.Println()

	fmt.Println("=== 3) Ping–pong synchronization ===")
	pingPong()
	fmt.Println()

	fmt.Println("=== 4) Broadcast start/stop with channel close ===")
	broadcastWithClose()
	fmt.Println()

	fmt.Println("=== 5) Limiting concurrency with a buffered channel ===")
	limitConcurrency()
	fmt.Println()
}

/*
------------------------------------------------------------
1) BASIC ONE-WAY SIGNALING
------------------------------------------------------------

We want to start a goroutine, let it do some work, and only let
`main` continue *after* it has finished.

Instead of `time.Sleep`, we synchronize explicitly using a channel.
*/
func basicOneWaySignal() {
	// `done` is an unbuffered channel used only to signal completion
	done := make(chan struct{})

	go func() {
		// Simulate some work
		fmt.Println("[worker] starting work...")
		time.Sleep(500 * time.Millisecond)
		fmt.Println("[worker] work finished")

		// Send a signal to `done`
		// Note: we send an empty struct value: struct{}{}
		done <- struct{}{}
	}()

	// This receive blocks until the goroutine sends a value.
	<-done
	fmt.Println("[main] received completion signal, continuing")
}

/*
------------------------------------------------------------
2) WAITING FOR MULTIPLE WORKERS (FAN-OUT / FAN-IN)
------------------------------------------------------------

- Fan-out: we start N workers.
- Each worker signals on `done` when finished.
- Fan-in: main collects N signals and only then continues.

This pattern replaces "wait for all goroutines" logic (like WaitGroup),
but using channels only.
*/
func waitForWorkersWithChannels() {
	const workerCount = 3

	// `done` will receive one signal per worker
	done := make(chan struct{})

	for i := 1; i <= workerCount; i++ {
		go func(id int) {
			fmt.Printf("[worker %d] starting...\n", id)
			// Simulate variable work duration
			time.Sleep(time.Duration(200*id) * time.Millisecond)
			fmt.Printf("[worker %d] done\n", id)

			// Send one "done" signal
			done <- struct{}{}
		}(i)
	}

	// Collect N signals
	for i := 0; i < workerCount; i++ {
		<-done // blocks until one worker sends
	}
	fmt.Println("[main] all workers completed (collected all signals)")
}

/*
------------------------------------------------------------
3) PING–PONG SYNCHRONIZATION
------------------------------------------------------------

Here two goroutines strictly alternate actions.

We use two channels:
- pingCh: when A sends on pingCh, B is allowed to respond on pongCh.
- pongCh: when B sends on pongCh, A is allowed to send again on pingCh.

This example prints: "ping", "pong", "ping", "pong", ...
*/
func pingPong() {
	pingCh := make(chan struct{})
	pongCh := make(chan struct{})

	// Player A
	go func() {
		for i := 0; i < 3; i++ {
			// Wait until it's our turn (receive from pongCh)
			if i > 0 { // first time we don't wait on pong
				<-pongCh
			}
			fmt.Println("A: ping")
			time.Sleep(150 * time.Millisecond) // simulate work
			// Now tell B it's their turn
			pingCh <- struct{}{}
		}
	}()

	// Player B
	go func() {
		for i := 0; i < 3; i++ {
			// Wait for A to send "ping"
			<-pingCh
			fmt.Println("B: pong")
			time.Sleep(150 * time.Millisecond)
			// Tell A it's their turn again
			pongCh <- struct{}{}
		}
	}()

	// Kickstart the sequence by giving A permission to go first
	pongCh <- struct{}{}

	// Wait long enough for the ping–pong to finish.
	// (Here it's OK to use Sleep only because this is *demo* code.)
	time.Sleep(2 * time.Second)
	fmt.Println("[main] ping–pong finished")
}

/*
------------------------------------------------------------
4) BROADCAST START/STOP USING CHANNEL CLOSE
------------------------------------------------------------

Idea:
- A *closed* channel can still be read from.
- All receivers will immediately receive the zero value,
  and future receives will *not* block.
- We can use this to broadcast a "start now" or "stop now" signal
  to many goroutines at once.

Pattern:
- Each worker runs a `select`:
	  select {
	  case <-start:
	      // start work
	  }

- The controller closes `start` to signal all workers.

We also do the same for `stop` to cancel workers.
*/
func broadcastWithClose() {
	const workerCount = 3

	start := make(chan struct{}) // closed to broadcast "start"
	stop := make(chan struct{})  // closed to broadcast "stop"

	// Launch workers that wait for `start`, then loop until `stop`.
	for i := 1; i <= workerCount; i++ {
		go func(id int) {
			fmt.Printf("[worker %d] waiting for start signal...\n", id)

			// Block until `start` is closed
			<-start

			fmt.Printf("[worker %d] started\n", id)
			for {
				// Periodically check for stop signal
				select {
				case <-stop:
					fmt.Printf("[worker %d] received stop signal, exiting\n", id)
					return
				default:
					// Do some "work"
					fmt.Printf("[worker %d] working...\n", id)
					time.Sleep(250 * time.Millisecond)
				}
			}
		}(i)
	}

	time.Sleep(500 * time.Millisecond)
	fmt.Println("[main] broadcasting START (close start channel)")
	close(start) // all workers unblocked

	time.Sleep(1 * time.Second)
	fmt.Println("[main] broadcasting STOP (close stop channel)")
	close(stop) // all workers will exit

	// Give workers time to print their exit messages
	time.Sleep(500 * time.Millisecond)
	fmt.Println("[main] broadcast demo finished")
}

/*
------------------------------------------------------------
5) LIMITING CONCURRENCY WITH A BUFFERED CHANNEL (SEMAPHORE)
------------------------------------------------------------

We often want to:
- Start many tasks (e.g. HTTP requests, DB queries)
- BUT restrict how many run at the same time (e.g. max 3 in parallel)

Pattern:
- Create a buffered channel "sem" with capacity K.
- Before starting work, send a token into `sem`.
  If there are already K tokens, the send blocks → wait.
- When work is done, receive from `sem` to free a slot.

This is basically a counting semaphore implemented with channels.
*/
func limitConcurrency() {
	const (
		taskCount       = 10
		maxConcurrency  = 3
		taskWorkMillis  = 300
	)

	// Buffered channel with capacity = max concurrent workers.
	sem := make(chan struct{}, maxConcurrency)

	// We also need to know when all tasks are done.
	done := make(chan struct{})

	for i := 1; i <= taskCount; i++ {
		go func(taskID int) {
			// Acquire a "slot".
			sem <- struct{}{} // blocks if len(sem) == cap(sem)

			fmt.Printf("[task %02d] started (current concurrent: %d)\n",
				taskID, len(sem))

			// Simulate work
			time.Sleep(taskWorkMillis * time.Millisecond)

			fmt.Printf("[task %02d] finished\n", taskID)

			// Release the slot
			<-sem

			// Signal that this task is done
			done <- struct{}{}
		}(i)
	}

	// Wait for all tasks to signal completion
	for i := 0; i < taskCount; i++ {
		<-done
	}
	fmt.Println("[main] all tasks finished with limited concurrency")
}
