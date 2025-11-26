// File: non_blocking_channel_operations.go
package advance

import (
	"fmt"
	"time"
)

/*
	============================================================
	          NON–BLOCKING CHANNEL OPERATIONS IN GO
	============================================================

	We use the `select { default: }` pattern to perform
	**non-blocking send** and **non-blocking receive**.

	Normal behavior:
	- send   blocks if no receiver
	- recv   blocks if no sender

	Non-blocking behavior:
	- A `select` with a `default` case *never blocks*.
	- If no channel case is ready, the default case executes immediately.

	We cover 6 advanced patterns:

	1) Non-blocking receive
	2) Non-blocking send
	3) Checking if a worker is alive
	4) Dropping values when system is overloaded (bounded queues)
	5) Non-blocking send into a buffered channel (try-send)
	6) Combining non-blocking ops with cancellation
*/

func ChannelsBlockingGolang() {
	fmt.Println("=== 1) Non-blocking receive ===")
	demoNonBlockingReceive()
	fmt.Println()

	fmt.Println("=== 2) Non-blocking send ===")
	demoNonBlockingSend()
	fmt.Println()

	fmt.Println("=== 3) Checking worker alive status ===")
	demoCheckWorkerAlive()
	fmt.Println()

	fmt.Println("=== 4) Dropping values when overloaded ===")
	demoDropWhenBusy()
	fmt.Println()

	fmt.Println("=== 5) Try-send into buffered channel ===")
	demoTrySendBuffered()
	fmt.Println()

	fmt.Println("=== 6) Non-blocking + cancellation ===")
	demoNBPlusCancel()
	fmt.Println()
}

/*
========================================
1) NON-BLOCKING RECEIVE
========================================
*/

func demoNonBlockingReceive() {
	ch := make(chan int)

	// No sender yet — receiving would block forever.
	select {
	case val := <-ch:
		fmt.Println("received:", val)
	default:
		fmt.Println("nothing available — non-blocking receive")
	}

	// Now send a value so the second receive succeeds.
	go func() {
		time.Sleep(300 * time.Millisecond)
		ch <- 42
	}()

	time.Sleep(400 * time.Millisecond)

	select {
	case val := <-ch:
		fmt.Println("now we got:", val)
	default:
		fmt.Println("still nothing (unexpected)")
	}
}

/*
========================================
2) NON-BLOCKING SEND
========================================
*/

func demoNonBlockingSend() {
	ch := make(chan int)

	// This send would block (no receiver), unless we use non-blocking select.
	select {
	case ch <- 10:
		fmt.Println("sent value!")
	default:
		fmt.Println("couldn't send — no receiver ready")
	}

	// Now start a receiver, then try again
	go func() {
		time.Sleep(200 * time.Millisecond)
		fmt.Println("[receiver] got:", <-ch)
	}()

	time.Sleep(300 * time.Millisecond)

	select {
	case ch <- 99:
		fmt.Println("sent 99 without blocking")
	default:
		fmt.Println("still couldn't send")
	}
}

/*
========================================
3) CHECKING IF A WORKER IS ALIVE
========================================

We create a worker that does long-running work.

Main loop polls the "alive" channel in a non-blocking way
to determine if the worker is still active.
*/

func workerAlive(ch chan<- struct{}) {
	time.Sleep(500 * time.Millisecond) // working...
	close(ch)                          // closing = finished
}

func demoCheckWorkerAlive() {
	alive := make(chan struct{})

	go workerAlive(alive)

	for {
		select {
		case _, ok := <-alive:
			if !ok {
				fmt.Println("[main] worker finished")
				return
			}
		default:
			fmt.Println("[main] worker still running...")
			time.Sleep(150 * time.Millisecond)
		}
	}
}

/*
========================================
4) DROPPING VALUES WHEN OVERLOADED
========================================

Real-world scenario:
- Producer sends events faster than consumer can handle.
- Instead of blocking forever, we drop events when busy.

This is common in:
- logging systems
- telemetry systems
- rate-limited pipelines
*/

func demoDropWhenBusy() {
	logs := make(chan string, 2) // small buffer to show overload

	consumerDone := make(chan struct{})

	// Slow consumer
	go func() {
		for msg := range logs {
			fmt.Println("[consumer] processing:", msg)
			time.Sleep(300 * time.Millisecond)
		}
		close(consumerDone)
	}()

	// Producer: send 6 logs quickly
	for i := 1; i <= 6; i++ {
		msg := fmt.Sprintf("event-%d", i)

		select {
		case logs <- msg:
			fmt.Println("[producer] sent:", msg)
		default: // queue full → drop
			fmt.Println("[producer] DROPPED:", msg)
		}

		time.Sleep(100 * time.Millisecond)
	}

	close(logs)
	<-consumerDone
}

/*
========================================
5) TRY-SEND INTO BUFFERED CHANNEL
========================================

Try to enqueue work:
- If queue has space → enqueue
- If full → skip / retry / drop

This prevents backpressure from stalling the entire system.
*/

func demoTrySendBuffered() {
	queue := make(chan int, 3)

	trySend := func(v int) bool {
		select {
		case queue <- v:
			return true
		default:
			return false
		}
	}

	for i := 1; i <= 5; i++ {
		if trySend(i) {
			fmt.Println("queued:", i)
		} else {
			fmt.Println("queue full, skipping:", i)
		}
	}

	// Drain queue
	for len(queue) > 0 {
		fmt.Println("processing:", <-queue)
	}
}

/*
========================================
6) NON-BLOCKING + CANCELLATION (real-world)
========================================

Pattern:
- main goroutine listens to "cancel" channel
- worker checks non-blocking for cancel
*/

func longWorker(result chan<- int, cancel <-chan struct{}) {
	total := 0

	for i := 1; i <= 10; i++ {
		time.Sleep(150 * time.Millisecond)
		total += i

		// Non-blocking cancellation check
		select {
		case <-cancel:
			fmt.Println("[worker] CANCELLED gracefully")
			return
		default:
			// Continue working
		}
	}

	result <- total
}

func demoNBPlusCancel() {
	result := make(chan int)
	cancel := make(chan struct{})

	go longWorker(result, cancel)

	// Cancel after 600ms
	time.Sleep(600 * time.Millisecond)
	close(cancel)

	select {
	case v := <-result:
		fmt.Println("[main] worker result:", v)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("[main] worker did not return result (cancelled)")
	}
}
