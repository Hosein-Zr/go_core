// File: channel_directions_and_select_demo.go
package advance

import (
	"fmt"
	"time"
)

/*
	========================================================
	Channel Directions + Multiplexing with select
	========================================================

	We cover:

	1) Channel directions:
	   - chan<- T    : send-only channel
	   - <-chan T    : receive-only channel
	   - How they help design safer APIs and pipelines.

	2) Multiplexing with select:
	   - Reading from multiple channels at once (fan-in)
	   - Timeouts using select + time.After
	   - Heartbeat + results channels pattern

	Each demo is isolated so you can run/modify independently.
*/

func ChannelDirectionSelectGolang() {
	fmt.Println("=== 1) Basic channel directions (send-only / receive-only) ===")
	demoChannelDirectionsBasic()
	fmt.Println()

	fmt.Println("=== 2) Pipeline built with directional channels ===")
	demoPipelineWithDirectionalChannels()
	fmt.Println()

	fmt.Println("=== 3) Multiplexing multiple producers with select ===")
	demoSelectMultiplexing()
	fmt.Println()

	fmt.Println("=== 4) Using select for timeouts ===")
	demoSelectTimeout()
	fmt.Println()

	fmt.Println("=== 5) Heartbeat + results multiplexing ===")
	demoHeartbeat()
	fmt.Println()
}

/*
------------------------------------------------------------
1) BASIC CHANNEL DIRECTIONS
------------------------------------------------------------

We define:
- sendNumbers(out chan<- int)     : can ONLY send to channel
- receiveAndPrint(in <-chan int)  : can ONLY receive from channel

Why?
- At the API boundary we clearly express intent.
- The compiler prevents accidentally receiving/sending the wrong way.
*/

func sendNumbers(out chan<- int) {
	// out is send-only here: we can do `out <- x` but NOT `<-out`.
	for i := 1; i <= 5; i++ {
		fmt.Printf("[sender] sending %d\n", i)
		out <- i
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println("[sender] closing channel")
	close(out)
}

func receiveAndPrint(in <-chan int) {
	// in is receive-only: we can `<-in` but NOT `in <- x`.
	for n := range in { // range ends when channel is closed
		fmt.Printf("[receiver] got %d\n", n)
	}
	fmt.Println("[receiver] channel closed, done")
}

func demoChannelDirectionsBasic() {
	ch := make(chan int)

	// We pass the SAME underlying channel, but with different views:
	// - send-only to the sender
	// - receive-only to the receiver
	go sendNumbers(ch)
	receiveAndPrint(ch)
}

/*
------------------------------------------------------------
2) PIPELINE WITH DIRECTIONAL CHANNELS
------------------------------------------------------------

We build a small pipeline:

	generator -> square -> printer

Each stage:
- Takes a *receive-only* channel (input)
- Returns a *receive-only* channel (output)
- Internally owns a bidirectional channel, but callers only see
  the read-only side.

This prevents external code from injecting data into later stages.
*/

func generator(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			fmt.Printf("[gen] -> %d\n", n)
			out <- n
			time.Sleep(80 * time.Millisecond)
		}
	}()
	// Returned type is <-chan int (receive-only)
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			result := n * n
			fmt.Printf("[square] %d^2 = %d\n", n, result)
			out <- result
			time.Sleep(120 * time.Millisecond)
		}
	}()
	return out
}

func demoPipelineWithDirectionalChannels() {

	/*
		============================================================
		DETAILED EXPLANATION OF HOW THE PIPELINE OPERATES
		============================================================

		1) The first pipeline stage is created:
		     src := generator(1, 2, 3, 4, 5)

		   What actually happens inside generator():
		   ---------------------------------------------------------
		   - It creates an internal channel: out := make(chan int)
		   - It immediately launches a goroutine:
		         go func() {
		             out <- 1
		             out <- 2
		             ...
		             close(out)
		         }()
		   - It returns the *receive-only* view of that channel.

		   ✔ At this exact moment:
		       • A generator goroutine is already running in background
		       • It will produce values and try to send them into `src`
		       • BUT it may block unless downstream keeps reading
		         (this is "backpressure")

		2) The next pipeline stage begins:
		     squared := square(src)

		   In square():
		   ---------------------------------------------------------
		   - Another channel is created inside square()
		   - Another goroutine starts immediately:
		         go func() {
		             for n := range src {
		                 result := n * n
		                 out <- result
		             }
		             close(out)
		         }()
		   - It returns the *receive-only* side of this new channel.

		   ✔ Now we have TWO goroutines running concurrently:
		       (A) generator goroutine (produces values)
		       (B) square goroutine    (consumes + transforms values)

		   They communicate through channels:
		       generator ----> src ----> square ----> squared ----> main

		3) The consumer (main goroutine) begins pulling:
		     for v := range squared {
		         fmt.Printf("[main] pipeline output: %d\n", v)
		     }

		   ✔ THIS LOOP IS WHAT ACTUALLY DRIVES THE PIPELINE.
		     It pulls values from `squared`.

		   ✔ If main does NOT read from `squared`:
		       • square goroutine will block trying to send to squared
		       • generator goroutine will block trying to send to src
		       → The entire pipeline freezes

		   This behavior is called "backpressure":
		   downstream consumers control the speed of upstream producers.

		4) Once the square goroutine finishes consuming all inputs,
		   it closes its output channel (`squared`).
		   The `range` loop ends and the pipeline fully completes.

		   ✔ Final state:
		       • generator goroutine: finished + channel closed
		       • square goroutine:   finished + channel closed
		       • main: finished processing all data

		============================================================
		This function demonstrates:
		- Directed channels (receive-only)
		- Pipeline architecture
		- Backpressure behavior in Go
		- Goroutines running concurrently and blocking on channels
		============================================================
	*/

	// Build pipeline stages
	src := generator(1, 2, 3, 4, 5)
	squared := square(src)

	// Final consumer drives the entire pipeline
	for v := range squared {
		fmt.Printf("[main] pipeline output: %d\n", v)
	}
	fmt.Println("[main] pipeline finished")
}


/*
------------------------------------------------------------
3) MULTIPLEXING WITH SELECT (FAN-IN)
------------------------------------------------------------

We have two producers sending strings at different speeds.
We want to consume their messages in a single loop,
in the order they *arrive*, not per-channel.

	select {
	case msg := <-ch1:
		// handle from producer 1
	case msg := <-ch2:
		// handle from producer 2
	}

Practical use case:
- multiple network connections
- multiple worker goroutines
- event streams with different priorities
*/

func producer2(id string, out chan<- string, delay time.Duration, count int) {
	for i := 1; i <= count; i++ {
		time.Sleep(delay)
		out <- fmt.Sprintf("from %s: message %d", id, i)
	}
	close(out)
}

func demoSelectMultiplexing() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go producer2("fast", ch1, 150*time.Millisecond, 3)
	go producer2("slow", ch2, 300*time.Millisecond, 3)

	// We know total messages = 6 (3 from each).
	for received := 0; received < 6; {
		select {
		case msg, ok := <-ch1:
			if !ok {
				ch1 = nil // disable this case permanently
				continue
			}
			fmt.Println("[select] got:", msg)
			received++

		case msg, ok := <-ch2:
			if !ok {
				ch2 = nil // disable this case permanently
				continue
			}
			fmt.Println("[select] got:", msg)
			received++
		}
	}

	fmt.Println("[main] multiplexing done")
}

/*
------------------------------------------------------------
4) TIMEOUTS WITH SELECT
------------------------------------------------------------

Pattern:
	select {
	case v := <-ch:
		// got value
	case <-time.After(timeout):
		// timed out
	}

This is crucial for IO / RPC:
- never trust another goroutine / network to respond forever.
*/

func slowWorker(out chan<- int) {
	// Simulate very slow work that misses the timeout
	time.Sleep(800 * time.Millisecond)
	out <- 42
}

func demoSelectTimeout() {
	ch := make(chan int)

	go slowWorker(ch)

	timeout := 300 * time.Millisecond
	fmt.Printf("[main] waiting for result with timeout %v\n", timeout)

	select {
	case v := <-ch:
		fmt.Printf("[main] got result: %d\n", v)
	case <-time.After(timeout):
		fmt.Println("[main] timeout! worker too slow")
	}

	// Note: in real systems you also need cancellation (done channel /
	// context) so the worker can stop instead of running uselessly.
}

/*
------------------------------------------------------------
5) HEARTBEAT + RESULTS MULTIPLEXING
------------------------------------------------------------

Real-world pattern:

- Long-running worker sends:
    - periodic heartbeats  (to show it's alive)
    - occasional results   (actual work output)

- Supervisor uses select to listen to both channels.
  If heartbeats stop for too long, treat as a failure.

Here we keep it simple:
- worker sends a heartbeat every 200ms and a result at the same time.
- after 5 iterations it closes both channels and exits.
*/

func workerWithHeartbeat(heartbeat chan<- struct{}, results chan<- int) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	defer close(heartbeat)
	defer close(results)

	for i := 1; i <= 5; i++ {
		<-ticker.C
		// Emit heartbeat first, then result
		heartbeat <- struct{}{}
		results <- i
	}
}

func demoHeartbeat() {
	heartbeat := make(chan struct{})
	results := make(chan int)

	go workerWithHeartbeat(heartbeat, results)

	for {
		select {
		case _, ok := <-heartbeat:
			if !ok {
				// heartbeat channel closed: worker is done
				heartbeat = nil
				continue
			}
			fmt.Println("[monitor] heartbeat received")

		case r, ok := <-results:
			if !ok {
				// results channel closed: worker is done
				fmt.Println("[monitor] results channel closed, exiting monitor")
				return
			}
			fmt.Println("[monitor] got result:", r)
		case <-time.After(500 * time.Millisecond):
			// If no heartbeat or result for too long → suspect problem
			fmt.Println("[monitor] WARNING: no heartbeat/result for 500ms")
		}
	}
}
