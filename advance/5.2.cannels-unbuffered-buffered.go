// channels_unbuffered_and_buffered.go
//
// This file focuses mainly on **unbuffered channels** (advanced usage)
// and also introduces **buffered channels** where it makes sense.
//
// GOAL:
//   - Not just syntax, but *when* and *why* you use each pattern
//   - All examples are realistic for backend / concurrent systems
//
// SECTIONS:
//   1) Unbuffered rendezvous & happens-before
//   2) Unbuffered backpressure between producer and consumer
//   3) Start-up barrier (one-shot sync) with close()
//   4) Ping–pong / hand-off pattern
//   5) Fan-out worker pool with unbuffered jobs
//   6) select + context cancellation (avoid leaks)
//   7) Non-blocking send with select + default
//   8) Buffered channels (bounded queue, burst smoothing)
//   9) Buffered channels as semaphore for concurrency limiting
//
// You can run this file directly:
//   go run channels_unbuffered_and_buffered.go

package advance

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func BufferedUnbufferedChannels() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("== 1) Unbuffered rendezvous & happens-before ==")
	unbufferedRendezvous()

	fmt.Println("\n== 2) Unbuffered backpressure example ==")
	unbufferedBackpressure()

	fmt.Println("\n== 3) Start-up barrier using close(stop) ==")
	startupBarrier()

	fmt.Println("\n== 4) Ping–pong / hand-off pattern with unbuffered channels ==")
	pingPongDemo()

	fmt.Println("\n== 5) Fan-out worker pool with unbuffered jobs channel ==")
	unbufferedWorkerPool()

	fmt.Println("\n== 6) select + context cancellation with unbuffered jobs ==")
	selectWithCancellation()

	fmt.Println("\n== 7) Non-blocking send with select + default (drop-on-full style) ==")
	nonBlockingSendExample()

	fmt.Println("\n== 8) Buffered channels as bounded queue / burst smoothing ==")
	bufferedQueueExample()

	fmt.Println("\n== 9) Buffered channels as semaphore (limit concurrency) ==")
	bufferedSemaphoreExample()
}

// ------------------------------------------------------------
// 1) UNBUFFERED RENDEZVOUS & HAPPENS-BEFORE
// ------------------------------------------------------------

// unbufferedRendezvous shows how an unbuffered channel acts as a
// **rendezvous point** AND a **memory barrier** between goroutines.
//
// All writes done by the sender BEFORE `ch <- v` become visible to the
// receiver AFTER `<-ch`. This is guaranteed by the Go memory model.
func unbufferedRendezvous() {
	type State struct {
		ID      int
		Message string
	}

	ch := make(chan State) // unbuffered

	go func() {
		// Build some state step by step
		s := State{}
		s.ID = 10
		s.Message = "initialized on producer goroutine"

		// At this point, all writes to 's' are done.
		// Sending on an unbuffered channel creates a happens-before edge:
		// the receiver will see a fully initialized 's'.
		fmt.Println("[producer] sending state")
		ch <- s

		fmt.Println("[producer] state sent; continuing...")
	}()

	// Receiving from an unbuffered channel blocks until the producer sends.
	// When <-ch returns, we KNOW all writes made to 's' before 'ch <- s'
	// are visible here.
	fmt.Println("[consumer] waiting for state")
	state := <-ch
	fmt.Printf("[consumer] received: ID=%d, Message=%q\n", state.ID, state.Message)
}

// ------------------------------------------------------------
// 2) UNBUFFERED BACKPRESSURE EXAMPLE
// ------------------------------------------------------------

// unbufferedBackpressure shows how unbuffered channels naturally apply
// **backpressure**: if the consumer is slow, the producer is forced to
// slow down as well (it blocks on send).
func unbufferedBackpressure() {
	jobs := make(chan int) // unbuffered

	// Slow consumer: processes each job with some delay.
	go func() {
		for j := range jobs {
			fmt.Printf("[consumer] got job %d, processing...\n", j)
			time.Sleep(200 * time.Millisecond) // simulate slow work
			fmt.Printf("[consumer] finished job %d\n", j)
		}
	}()

	// Fast producer: tries to push jobs quickly.
	for i := 1; i <= 5; i++ {
		fmt.Printf("[producer] sending job %d\n", i)

		// This send WILL block if consumer is still busy with the previous job.
		// So the producer speed automatically adapts to consumer speed.
		jobs <- i

		fmt.Printf("[producer] job %d handed off successfully\n", i)
	}
	close(jobs)
	time.Sleep(300 * time.Millisecond)
}

// ------------------------------------------------------------
// 3) START-UP BARRIER USING close() ON UNBUFFERED CHANNEL
// ------------------------------------------------------------

// startupBarrier demonstrates a **one-shot barrier**: multiple goroutines
// can wait until some initialization finishes, and we use close(ready)
// to broadcast the "ready" event.
func startupBarrier() {
	ready := make(chan struct{}) // unbuffered

	// Two goroutines that must not start work until system is ready.
	for i := 1; i <= 2; i++ {
		go func(id int) {
			fmt.Printf("[worker %d] waiting for system to be ready...\n", id)
			<-ready // blocks until channel is closed
			fmt.Printf("[worker %d] system is ready, starting work\n", id)
		}(i)
	}

	// Simulate initialization work in another goroutine.
	go func() {
		fmt.Println("[init] performing heavy initialization...")
		time.Sleep(400 * time.Millisecond)
		fmt.Println("[init] done, broadcasting readiness via close(ready)")
		close(ready) // wakes *all* blocked receivers
	}()

	time.Sleep(700 * time.Millisecond)
}

// ------------------------------------------------------------
// 4) PING–PONG / HAND-OFF PATTERN
// ------------------------------------------------------------

// pingPongDemo shows a deterministic alternating "ping/pong"
// using two unbuffered channels as hand-off points.
func pingPongDemo() {
	ping := make(chan struct{})
	pong := make(chan struct{})

	// First player: waits for ping, prints "ping", then signals pong.
	go func() {
		for i := 0; i < 3; i++ {
			<-ping // wait for our turn
			fmt.Println("ping")
			pong <- struct{}{}
		}
	}()

	// Second player: waits for pong, prints "pong", then signals ping.
	go func() {
		for i := 0; i < 3; i++ {
			<-pong
			fmt.Println("pong")
			ping <- struct{}{}
		}
	}()

	// Kick off the game by sending the first ping.
	ping <- struct{}{}

	// Give goroutines time to finish (demo only).
	time.Sleep(500 * time.Millisecond)
}

// ------------------------------------------------------------
// 5) FAN-OUT WORKER POOL WITH UNBUFFERED JOBS CHANNEL
// ------------------------------------------------------------

// unbufferedWorkerPool demonstrates a **fan-out** pattern where multiple
// workers read from one unbuffered jobs channel. Each job is handled by
// exactly one worker.
//
// Backpressure: if all workers are busy, sending a new job blocks.
func unbufferedWorkerPool() {
	const workerCount = 3

	jobs := make(chan int) // unbuffered; workers compete on this channel
	var wg sync.WaitGroup

	// Start a few workers.
	for id := 1; id <= workerCount; id++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := range jobs {
				fmt.Printf("[worker %d] processing job %d\n", id, j)
				time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
				fmt.Printf("[worker %d] finished job %d\n", id, j)
			}
			fmt.Printf("[worker %d] jobs channel closed; exiting\n", id)
		}(id)
	}

	// Producer sends jobs. Since channel is unbuffered, each send will block
	// until some worker is ready to receive.
	for j := 1; j <= 6; j++ {
		fmt.Printf("[producer] sending job %d\n", j)
		jobs <- j
		fmt.Printf("[producer] job %d handed off\n", j)
	}
	close(jobs) // tell workers no more jobs
	wg.Wait()
}

// ------------------------------------------------------------
// 6) SELECT + CONTEXT CANCELLATION (AVOIDING GOROUTINE LEAKS)
// ------------------------------------------------------------

// selectWithCancellation shows how to combine unbuffered channels with
// context.Context to stop workers cleanly and avoid leaks.
func selectWithCancellation() {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	jobs := make(chan int) // unbuffered

	// Worker listens for both jobs and cancellation.
	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("[worker] context cancelled; exiting")
				return
			case j, ok := <-jobs:
				if !ok {
					fmt.Println("[worker] jobs channel closed; exiting")
					return
				}
				fmt.Printf("[worker] got job %d\n", j)
				time.Sleep(150 * time.Millisecond)
			}
		}
	}()

	// Producer sends a few jobs, but cancellation may stop worker mid-way.
	for j := 1; j <= 5; j++ {
		select {
		case <-ctx.Done():
			fmt.Println("[producer] context cancelled; stop producing")
			close(jobs)
			return
		case jobs <- j:
			fmt.Printf("[producer] sent job %d\n", j)
		}
	}
	close(jobs)
	time.Sleep(300 * time.Millisecond)
}

// ------------------------------------------------------------
// 7) NON-BLOCKING SEND WITH select + default
// ------------------------------------------------------------

// nonBlockingSendExample shows how to implement a **drop-on-busy** style
// channel using select and default. This is useful when you don't want
// to block critical paths just to send telemetry / logs / metrics.
//
// We use a buffered channel here, BUT the key is select+default which
// makes the operation non-blocking.
func nonBlockingSendExample() {
	logs := make(chan string, 2) // small buffer

	// Log consumer.
	go func() {
		for msg := range logs {
			fmt.Println("[logger]", msg)
			time.Sleep(120 * time.Millisecond)
		}
	}()

	// Try to send many log lines quickly.
	for i := 1; i <= 6; i++ {
		msg := fmt.Sprintf("event #%d", i)

		select {
		case logs <- msg:
			fmt.Println("[producer] logged:", msg)
		default:
			// default branch executes when send would block
			// (i.e., buffer full and no receiver ready).
			fmt.Println("[producer] log buffer full, dropping:", msg)
		}
	}

	time.Sleep(500 * time.Millisecond)
	close(logs)
}

// ------------------------------------------------------------
// 8) BUFFERED CHANNELS AS BOUNDED QUEUE / BURST SMOOTHING
// ------------------------------------------------------------

// bufferedQueueExample illustrates:
//   - a small buffer that absorbs short bursts of work
//   - still bounded, so we don't grow memory unbounded like a slice/queue.
//
// KEY IDEA:
//   - buffered channels give you **decoupling in time**: producer can be
//     a bit ahead of consumer, but only up to 'capacity'.
func bufferedQueueExample() {
	const bufSize = 3
	jobs := make(chan int, bufSize) // buffered channel

	// Single slow consumer.
	go func() {
		for j := range jobs {
			fmt.Printf("[consumer] got job %d\n", j)
			time.Sleep(200 * time.Millisecond)
		}
		fmt.Println("[consumer] jobs closed; exiting")
	}()

	// Producer sends 7 jobs.
	for j := 1; j <= 7; j++ {
		fmt.Printf("[producer] sending job %d\n", j)
		jobs <- j // will block only when buffer + consumer are full
		fmt.Printf("[producer] job %d queued\n", j)
	}
	close(jobs)
	time.Sleep(2 * time.Second)
}

// ------------------------------------------------------------
// 9) BUFFERED CHANNELS AS SEMAPHORE (LIMIT CONCURRENCY)
// ------------------------------------------------------------

// bufferedSemaphoreExample uses a buffered channel as a **semaphore** to
// limit how many goroutines can execute some expensive operation in
// parallel (e.g. DB calls, external API calls, heavy CPU tasks).
func bufferedSemaphoreExample() {
	const maxConcurrent = 3
	semaphore := make(chan struct{}, maxConcurrent)

	var wg sync.WaitGroup

	// Launch many tasks, but limit how many run at once.
	for i := 1; i <= 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// Acquire a "token" in the semaphore.
			semaphore <- struct{}{} // blocks if we already have maxConcurrent holders
			fmt.Printf("[task %d] acquired semaphore; running\n", id)

			// Simulate work.
			time.Sleep(time.Duration(200+rand.Intn(300)) * time.Millisecond)

			fmt.Printf("[task %d] releasing semaphore\n", id)
			<-semaphore // release token
		}(i)
	}

	wg.Wait()
	fmt.Println("[main] all tasks done")
}
