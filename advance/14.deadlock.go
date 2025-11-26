// File: deadlocks_demo.go
package advance

import (
	"fmt"
	"sync"
	"time"
)

/*
	============================================================
	                         DEADLOCKS
	============================================================

	What is a deadlock?

	  A situation where goroutines are blocked forever waiting on
	  each other (locks, channels, etc.), and no further progress
	  is possible.

	Typical symptoms in Go:

	  fatal error: all goroutines are asleep - deadlock!

	Main causes (we'll cover all):

	  1) Channel deadlocks
	     - receive with no sender
	     - send with no receiver
	     - cyclic waits

	  2) Mutex deadlocks
	     - goroutine tries to re-lock the same non-recursive mutex
	     - goroutines acquire locks in different orders (lock ordering cycle)

	We will show:

	  - "bad" code that would deadlock (as comments / not executed)
	  - safe *nearby* patterns that avoid deadlock
	  - practical avoidance strategies

	The demos:

	  1) Channel deadlock – receive without sender (and fix)
	  2) Channel deadlock – send without receiver (and fix)
	  3) Mutex deadlock – lock ordering problem (and fix)
	  4) Self-deadlock – re-locking same mutex (explained)
*/

func DeadLockGolang() {
	fmt.Println("=== 1) Channel receive with no sender (and fix) ===")
	demoChannelReceiveNoSender()
	fmt.Println()

	fmt.Println("=== 2) Channel send with no receiver (and fix) ===")
	demoChannelSendNoReceiver()
	fmt.Println()

	fmt.Println("=== 3) Mutex lock-order deadlock (and fix) ===")
	demoMutexLockOrdering()
	fmt.Println()

	fmt.Println("=== 4) Self-deadlock with mutex (explained example) ===")
	demoSelfDeadlockExplanation()
	fmt.Println()
}

//////////////////////////////////////////////////////////////
// 1) Channel deadlock: receive with no sender
//////////////////////////////////////////////////////////////

/*
BAD version (DO NOT RUN):

    func badReceiveNoSender() {
        ch := make(chan int)
        v := <-ch   // blocks forever, no sender
        fmt.Println(v)
    }

Because:

- main goroutine blocks on receive
- no other goroutine sends
- runtime detects that all goroutines are blocked → deadlock

We show a FIXED version: we add a sender goroutine.
*/

func demoChannelReceiveNoSender() {
	ch := make(chan int)

	// Fix: start a sender goroutine.
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch <- 42
	}()

	fmt.Println("[demoChannelReceiveNoSender] waiting for value...")
	v := <-ch
	fmt.Println("[demoChannelReceiveNoSender] got:", v)

	fmt.Println("NOTE: if we removed the sender goroutine above, this would deadlock.")
}

//////////////////////////////////////////////////////////////
// 2) Channel deadlock: send with no receiver
//////////////////////////////////////////////////////////////

/*
BAD version (DO NOT RUN):

    func badSendNoReceiver() {
        ch := make(chan int)
        ch <- 10    // blocks forever, no receiver
        fmt.Println("unreachable")
    }

Again:

- Send on unbuffered channel waits for a receiver.
- If no goroutine is trying to receive, it never unblocks.

We show two fixes:

  A) Add a receiver goroutine.
  B) Use a buffered channel (capacity > 0) if you can tolerate
     a bounded queue and don't *need* receiver to be active yet.
*/

func demoChannelSendNoReceiver() {
	// --- Fix A: add receiver goroutine ---
	ch := make(chan int)

	go func() {
		v := <-ch
		fmt.Println("[fix A receiver] got:", v)
	}()

	fmt.Println("[demoChannelSendNoReceiver] sending 10 (unbuffered)...")
	ch <- 10
	fmt.Println("[demoChannelSendNoReceiver] send completed")

	// --- Fix B: buffered channel ---
	bufCh := make(chan string, 2)

	// We can send even before starting a receiver, up to capacity.
	bufCh <- "hello"
	bufCh <- "world"
	fmt.Println("[demoChannelSendNoReceiver] sent 2 messages to buffered channel")

	// Now receive them
	fmt.Println("[demoChannelSendNoReceiver] buffered recv 1:", <-bufCh)
	fmt.Println("[demoChannelSendNoReceiver] buffered recv 2:", <-bufCh)

	fmt.Println("NOTE: sending to a FULL buffered channel with no receiver also blocks.")
}

//////////////////////////////////////////////////////////////
// 3) Mutex deadlock: lock ordering
//////////////////////////////////////////////////////////////

/*
Classic deadlock pattern:

  - Two mutexes: muA, muB

  Goroutine 1:
      muA.Lock()
      muB.Lock()
      ...
      muB.Unlock()
      muA.Unlock()

  Goroutine 2:
      muB.Lock()
      muA.Lock()
      ...
      muA.Unlock()
      muB.Unlock()

Scenario:

- G1 locks A, G2 locks B.
- G1 waits for B, G2 waits for A.
- Neither can progress → deadlock.

BAD CODE (DO NOT CALL):

    func badLockOrdering() {
        var muA, muB sync.Mutex
        go func() {
            muA.Lock()
            defer muA.Unlock()
            time.Sleep(100 * time.Millisecond)
            muB.Lock()
            defer muB.Unlock()
        }()
        go func() {
            muB.Lock()
            defer muB.Unlock()
            time.Sleep(100 * time.Millisecond)
            muA.Lock()
            defer muA.Unlock()
        }()
        time.Sleep(1 * time.Second)
    }

FIX: impose a GLOBAL LOCK ORDER, e.g.:

    - Always lock muA before muB everywhere in the code.

We demonstrate:

- bad pattern (in comments)
- correct pattern with global order.
*/

func demoMutexLockOrdering() {
	var muA, muB sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)

	// GOOD goroutine 1: A then B
	go func() {
		defer wg.Done()
		lockAB(&muA, &muB, "G1")
	}()

	// GOOD goroutine 2: also A then B (same order)
	go func() {
		defer wg.Done()
		lockAB(&muA, &muB, "G2")
	}()

	wg.Wait()
	fmt.Println("[demoMutexLockOrdering] finished without deadlock")

	fmt.Println(`
NOTE:
- If G1 locked A->B and G2 locked B->A, they could deadlock.
- The fix is to ALWAYS acquire multiple locks in the SAME ORDER.
`)
}

// lockAB locks muA then muB, does some work, then unlocks.
func lockAB(muA, muB *sync.Mutex, name string) {
	fmt.Printf("[%s] trying to lock A\n", name)
	muA.Lock()
	fmt.Printf("[%s] locked A\n", name)
	defer muA.Unlock()

	// simulate some work
	time.Sleep(100 * time.Millisecond)

	fmt.Printf("[%s] trying to lock B\n", name)
	muB.Lock()
	fmt.Printf("[%s] locked B\n", name)
	defer muB.Unlock()

	// critical section with A and B
	fmt.Printf("[%s] in critical section with A & B\n", name)
	time.Sleep(50 * time.Millisecond)
}

//////////////////////////////////////////////////////////////
// 4) Self-deadlock with mutex (re-locking same mutex)
//////////////////////////////////////////////////////////////

/*
Go's sync.Mutex is NOT re-entrant (not recursive).

Meaning:

- If a goroutine holds a mutex and calls a function that
  tries to Lock the SAME mutex, it will block on itself → deadlock.

BAD pattern:

	func badSelfDeadlock(mu *sync.Mutex) {
	    mu.Lock()
	    defer mu.Unlock()
	    // ...
	    callSomethingThatAlsoLocks(mu)
	}

	func callSomethingThatAlsoLocks(mu *sync.Mutex) {
	    mu.Lock()   // <-- same goroutine, same mutex → deadlock
	    defer mu.Unlock()
	}

FIXES:

  A) Do not call functions that lock the same mutex from inside
     a locked region. Redesign your API.

  B) Split function into:
       - a public wrapper that handles locking
       - an internal function that assumes the lock is already held,
         and DOES NOT attempt to lock again.

We show the safe pattern here.
*/

func demoSelfDeadlockExplanation() {
	var mu sync.Mutex

	// BAD (for illustration in comments only):
	//
	// func bad() {
	//     mu.Lock()
	//     defer mu.Unlock()
	//     callAlsoLocks()
	// }
	//
	// func callAlsoLocks() {
	//     mu.Lock() // deadlock: same goroutine tries to re-lock
	//     defer mu.Unlock()
	// }

	// GOOD pattern:

	// Public function that does locking:
	publicIncrement := func(delta *int, d int) {
		mu.Lock()
		defer mu.Unlock()
		internalIncrement(delta, d) // internal version does NOT lock
	}

	value := 0
	publicIncrement(&value, 5)
	publicIncrement(&value, 3)

	fmt.Println("[demoSelfDeadlockExplanation] final value =", value)
	fmt.Println(`
NOTE:
- Put locking responsibility at one layer (public API boundary).
- Internal helpers should assume the lock is already held and
  must NEVER lock the same mutex again.
`)
}

// internalIncrement assumes the caller holds the lock; no locking here.
func internalIncrement(x *int, d int) {
	*x += d
}
