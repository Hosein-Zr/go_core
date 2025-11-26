// File: closing_channels_demo.go
package advance

import (
	"fmt"
	"time"
)

/*
	============================================================
	               CLOSING CHANNELS IN GO
	============================================================

	Core rules (very important):

	1) Only the *sender* should close a channel.
	   - Receivers must NEVER close a channel they did not create/own.
	2) Closing a channel tells receivers: "no more values will be sent".
	3) After a channel is closed:
	   - Receives still succeed:
	       v, ok := <-ch
	     * ok == true  -> read a value that was in the buffer
	     * ok == false -> channel is closed and drained (no more values)
	   - A `for range ch` loop ends when the channel is closed & drained.
	4) Sending on a closed channel causes a PANIC.
	5) You cannot close:
	   - a nil channel
	   - a receive-only channel   (type <-chan T)

	What we cover:

	1) Basic close + value, ok pattern
	2) Ranging over a channel until it is closed
	3) Using close to signal "no more jobs" to workers
	4) Using a closed channel as a broadcast "done" signal
	5) Correct fan-in: many senders, ONE closer
*/

func ChannelCloseingGolang() {
	fmt.Println("=== 1) Basic close + ok idiom ===")
	basicCloseOK()
	fmt.Println()

	fmt.Println("=== 2) Range over channel until closed ===")
	rangeUntilClosed()
	fmt.Println()

	fmt.Println("=== 3) Close to signal: no more jobs ===")
	closeToSignalWorkers()
	fmt.Println()

	fmt.Println("=== 4) Closed channel as broadcast done signal ===")
	broadcastDoneWithClose()
	fmt.Println()

	fmt.Println("=== 5) Fan-in with multiple senders, single closer ===")
	fanInWithCloser()
	fmt.Println()
}

/*
------------------------------------------------------------
1) BASIC CLOSE + OK IDIOM
------------------------------------------------------------

We show how:

- Sender sends some values then closes the channel.
- Receiver uses `v, ok := <-ch` to detect closure.

This is the *lowest-level* way to know a channel is closed.
*/
func basicCloseOK() {
	ch := make(chan int)

	go func() {
		// SENDER: we own the channel, so we are allowed to close it.
		for i := 1; i <= 3; i++ {
			fmt.Println("[sender] sending:", i)
			ch <- i
			time.Sleep(100 * time.Millisecond)
		}
		fmt.Println("[sender] closing channel")
		close(ch) // <-- tells receivers: no more values
	}()

	for {
		v, ok := <-ch
		if !ok {
			// Channel is closed and drained
			fmt.Println("[receiver] channel closed, exiting loop")
			break
		}
		fmt.Println("[receiver] got:", v)
	}
}

/*
------------------------------------------------------------
2) RANGE OVER CHANNEL UNTIL CLOSED
------------------------------------------------------------

`for v := range ch` is a very common pattern.

- It automatically handles:
    * reading values
    * stopping when channel is closed and empty

We often use this in pipelines:
- upstream goroutine sends values
- when done: close(channel)
- downstream uses: for v := range ch { ... }
*/
func rangeUntilClosed() {
	ch := make(chan string)

	go func() {
		words := []string{"hello", "from", "a", "channel"}
		for _, w := range words {
			fmt.Println("[sender] ->", w)
			ch <- w
			time.Sleep(80 * time.Millisecond)
		}
		close(ch) // end-of-stream
	}()

	// `range ch` reads until the channel is closed + drained
	for msg := range ch {
		fmt.Println("[receiver] got:", msg)
	}
	fmt.Println("[receiver] loop ended (channel closed)")
}

/*
------------------------------------------------------------
3) CLOSE TO SIGNAL "NO MORE JOBS" TO WORKERS
------------------------------------------------------------

Pattern:

- `jobs` channel carries work units.
- Many workers do: `for job := range jobs { ... }`
- When the producer closes `jobs`, all workers eventually exit
  their `for range` loop and return.

Key point:
- We don't send any special "stop" value.
- Closing is the signal that the stream is finished.
*/
func worker(id int, jobs <-chan int, done chan<- struct{}) {
	for j := range jobs {
		fmt.Printf("[worker %d] processing job %d\n", id, j)
		time.Sleep(120 * time.Millisecond)
	}
	fmt.Printf("[worker %d] no more jobs, exiting\n", id)
	// tell main that this worker is done
	done <- struct{}{}
}

func closeToSignalWorkers() {
	jobs := make(chan int)
	done := make(chan struct{})

	// Start 3 workers
	for i := 1; i <= 3; i++ {
		go worker(i, jobs, done)
	}

	// Producer: send 5 jobs
	for j := 1; j <= 5; j++ {
		fmt.Println("[producer] sending job", j)
		jobs <- j
	}
	fmt.Println("[producer] closing jobs channel (no more work)")
	close(jobs) // IMPORTANT: only producer closes

	// Wait for all workers to report done
	for i := 1; i <= 3; i++ {
		<-done
	}
	fmt.Println("[main] all workers finished")
}

/*
------------------------------------------------------------
4) CLOSED CHANNEL AS A BROADCAST "DONE" SIGNAL
------------------------------------------------------------

We use a `done` channel that is never sent to, only CLOSED:

- Workers do:
	  select {
	  case <-done:
	      // time to stop
	  default:
	      // continue work
	  }

- Controller calls `close(done)` once.
- All workers see that receive unblocked → they all exit.

This is more efficient than sending individual stop messages.
*/
func heartbeatWorker(id int, done <-chan struct{}) {
	for {
		select {
		case <-done:
			fmt.Printf("[worker %d] received done signal, exit\n", id)
			return
		default:
			fmt.Printf("[worker %d] working...\n", id)
			time.Sleep(150 * time.Millisecond)
		}
	}
}

func broadcastDoneWithClose() {
	done := make(chan struct{}) // will be closed to broadcast

	for i := 1; i <= 3; i++ {
		go heartbeatWorker(i, done)
	}

	time.Sleep(500 * time.Millisecond)
	fmt.Println("[main] broadcasting stop to all workers (close done)")
	close(done) // all workers wake up and exit

	time.Sleep(300 * time.Millisecond) // allow workers to print exit
}

/*
------------------------------------------------------------
5) FAN-IN WITH MULTIPLE SENDERS, SINGLE CLOSER
------------------------------------------------------------

RULE:
- When MANY goroutines send on the same channel,
  they must NOT all try to close it.
- Instead:
  - They signal their completion separately (e.g. via another channel).
  - ONE dedicated goroutine closes the output channel after all senders
    are finished.

Here we:

- Spin up several producers writing to `out`.
- Each producer sends a "finished" signal on `producerDone`.
- A closer goroutine waits for all producers, then closes `out`.
- The consumer ranges over `out` until closed.

This pattern is essential in real pipelines and worker pools.
*/
func producerFan(id int, out chan<- int, producerDone chan<- struct{}) {
	for i := 1; i <= 3; i++ {
		val := id*10 + i
		fmt.Printf("[producer %d] -> %d\n", id, val)
		out <- val
		time.Sleep(70 * time.Millisecond)
	}
	fmt.Printf("[producer %d] finished\n", id)
	producerDone <- struct{}{}
}

func fanInWithCloser() {
	out := make(chan int)
	producerDone := make(chan struct{})

	producerCount := 3

	// Start producers
	for i := 1; i <= producerCount; i++ {
		go producerFan(i, out, producerDone)
	}

	// Closer goroutine: waits for all producers, then closes `out`.
	go func() {
		for i := 0; i < producerCount; i++ {
			<-producerDone
		}
		fmt.Println("[closer] all producers done, closing out")
		close(out)
	}()

	// Consumer: reads until `out` is closed & drained
	for v := range out {
		fmt.Println("[consumer] got:", v)
	}
	fmt.Println("[consumer] channel closed, done consuming")
}

/*
------------------------------------------------------------
NOTE ABOUT PANICS (NOT RUN IN THIS FILE)
------------------------------------------------------------

The following code would panic:

	ch := make(chan int)
	close(ch)
	ch <- 1 // panic: send on closed channel

We DO NOT execute that here, but you should remember:

- Closing is a "write-only" operation.
- Sending after close is a programming bug and will crash your program.
- Use a structured ownership model of channels to avoid this.
*/
