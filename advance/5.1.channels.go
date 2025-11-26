// channels_core_concepts.go
//
// This file demonstrates the **core concepts of channels in Go**
// in one place, with detailed comments explaining WHAT happens
// and WHY it is written that way.
//
// Covered concepts:
//   1) Creating channels
//   2) Blocking behavior (send / receive)
//   3) Using channels for synchronization (done channel)
//   4) Channel direction (send-only / receive-only parameters)
//   5) Closing channels and reading from closed channels
//   6) Graceful shutdown using a stop channel + select
//   7) Deadlock example + how to avoid it
//
// NOTE: All examples use **unbuffered channels** (default).
// Buffered vs unbuffered you will study later as a separate topic.

package advance

import (
	"fmt"
	"time"
)

func GoChannelGolang() {
	fmt.Println("== 1) Basic send/receive & blocking behavior ==")
	exampleBasicSendReceive()

	fmt.Println("\n== 2) Synchronization with a 'done' channel ==")
	exampleSyncWithDone()

	fmt.Println("\n== 3) Channel direction (send-only / receive-only) ==")
	exampleDirectionalChannels()

	fmt.Println("\n== 4) Closing channels & ranging over them ==")
	exampleClosingChannel()

	fmt.Println("\n== 5) Graceful shutdown with a stop channel ==")
	exampleGracefulShutdown()

	fmt.Println("\n== 6) Deadlock example and how to avoid it ==")
	exampleDeadlockAndFix()
}

// ------------------------------------------------------------
// 1) BASIC SEND/RECEIVE & BLOCKING
// ------------------------------------------------------------

func exampleBasicSendReceive() {
	// make(chan int) creates an **unbuffered** channel that carries int values.
	// Unbuffered = send and receive operations block until the other side is ready.
	ch := make(chan int)

	// Start a goroutine that will send a value into the channel.
	go func() {
		fmt.Println("[sender] doing some work...")
		time.Sleep(500 * time.Millisecond)

		// This line blocks until **some other goroutine** receives from ch.
		fmt.Println("[sender] sending 42")
		ch <- 42

		fmt.Println("[sender] send completed, can continue...")
	}()

	// On the main goroutine, we receive from ch.
	// This receive (<-ch) blocks until the sender does "ch <- 42".
	fmt.Println("[main] waiting to receive from channel...")
	v := <-ch // blocks here until value arrives
	fmt.Println("[main] received:", v)

	// At this point, both goroutines continue.
	// The important idea: **both send and receive are synchronization points**.
}

// ------------------------------------------------------------
// 2) SYNCHRONIZATION WITH A 'DONE' CHANNEL
// ------------------------------------------------------------

func exampleSyncWithDone() {
	// Pattern: Use a channel to signal that some work is completed.
	// We don't care about *data*, only about the **signal**.
	done := make(chan struct{})

	go func() {
		fmt.Println("[worker] starting heavy work...")
		time.Sleep(800 * time.Millisecond) // simulate heavy work
		fmt.Println("[worker] finished heavy work")

		// Send an empty struct{} to indicate completion.
		// We use struct{} because it takes zero bytes.
		done <- struct{}{}
	}()

	fmt.Println("[main] waiting for worker to finish...")
	<-done // blocks until worker sends to 'done'
	fmt.Println("[main] worker signaled completion")
}

// ------------------------------------------------------------
// 3) CHANNEL DIRECTION (SEND-ONLY / RECEIVE-ONLY)
// ------------------------------------------------------------

// producer can only **send** into the channel (chan<- int).
func producer(out chan<- int) {
	for i := 0; i < 3; i++ {
		fmt.Printf("[producer] sending %d\n", i)
		out <- i // ok: we are allowed to send
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println("[producer] closing channel")
	close(out) // producer decides when to close the channel
}

// consumer can only **receive** from the channel (<-chan int).
func consumer(in <-chan int) {
	for v := range in {
		fmt.Printf("[consumer] received: %d\n", v)
	}
	fmt.Println("[consumer] channel closed, no more values")
}

func exampleDirectionalChannels() {
	// We create a bidirectional channel here.
	ch := make(chan int)

	// But we pass it to functions in restricted form:
	// - producer gets it as SEND-ONLY
	// - consumer gets it as RECEIVE-ONLY
	// This makes the intent explicit and prevents misuse.
	go producer(ch)
	consumer(ch) // runs on main goroutine for this demo
}

// ------------------------------------------------------------
// 4) CLOSING CHANNELS & RANGING OVER THEM
// ------------------------------------------------------------

func exampleClosingChannel() {
	// This example demonstrates:
	//   - sender closes the channel
	//   - receiver uses "range ch" to consume until close
	ch := make(chan string)

	go func() {
		words := []string{"alpha", "beta", "gamma"}
		for _, w := range words {
			fmt.Printf("[sender] sending: %s\n", w)
			ch <- w
			time.Sleep(150 * time.Millisecond)
		}

		// After we're done sending, we close the channel.
		// Receivers will get "end of stream".
		fmt.Println("[sender] closing channel")
		close(ch)
	}()

	// range on a channel:
	//   - receives values until the channel is closed
	//   - when ch is closed AND drained, the loop ends
	for msg := range ch {
		fmt.Printf("[receiver] got: %s\n", msg)
	}

	fmt.Println("[receiver] channel drained and closed")

	// Manual receive style shows the "ok" flag:
	closedCh := make(chan int)
	close(closedCh)

	// Reading from a closed channel gives zero value + ok=false
	v, ok := <-closedCh
	fmt.Printf("[receiver] from closed channel: v=%d, ok=%v\n", v, ok)
}

// ------------------------------------------------------------
// 5) GRACEFUL SHUTDOWN WITH A STOP CHANNEL
// ------------------------------------------------------------

// periodicWorker is a goroutine that does some repetitive work.
// It listens on a "stop" channel; when stop is closed, it exits.
func periodicWorker(id int, stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			// Receiving from a closed channel immediately succeeds,
			// so closing 'stop' is like broadcasting a "shutdown" signal.
			fmt.Printf("[worker %d] received stop signal, exiting\n", id)
			return
		default:
			// Default branch runs when there is no value on 'stop' yet.
			fmt.Printf("[worker %d] doing work...\n", id)
			time.Sleep(200 * time.Millisecond)
		}
	}
}

func exampleGracefulShutdown() {
	// "stop" channel is used to broadcast shutdown.
	// We never send values; we just close it.
	stop := make(chan struct{})

	// Start a couple of workers listening on the same stop channel.
	go periodicWorker(1, stop)
	go periodicWorker(2, stop)

	// Let them run for a short time.
	time.Sleep(700 * time.Millisecond)

	fmt.Println("[main] initiating graceful shutdown by closing 'stop'")
	close(stop) // all workers unblocked on "<-stop" and exit

	// Wait a bit so we can see workers' exit messages before moving on.
	time.Sleep(300 * time.Millisecond)
}

// ------------------------------------------------------------
// 6) DEADLOCK EXAMPLE AND HOW TO AVOID IT
// ------------------------------------------------------------

func exampleDeadlockAndFix() {
	// Example of a deadlock (COMMENTED OUT so the program can run).
	// If you uncomment this block, the program will panic with:
	// "fatal error: all goroutines are asleep - deadlock!"
	//
	// deadlockChan := make(chan int)
	// deadlockChan <- 1               // DEADLOCK: no receiver
	// fmt.Println(<-deadlockChan)     // also deadlock if no sender
	//
	// Why? Because sends and receives on an unbuffered channel
	// **must** have a matching partner goroutine.

	// Correct version: use a goroutine as the other side.
	ch := make(chan int)

	// Sender goroutine
	go func() {
		fmt.Println("[deadlock-fix] sending 99")
		ch <- 99 // will block until main receives
	}()

	// Main goroutine receives.
	// This matches the send above, so no deadlock.
	v := <-ch
	fmt.Println("[deadlock-fix] received:", v)

	// Another safe pattern: use a buffered channel (later topic),
	// or use select with a timeout (also later topic),
	// but at core: **always ensure sends and receives are paired**.
}
