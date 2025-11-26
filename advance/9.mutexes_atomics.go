// File: mutexes_atomics_demo.go
package advance

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

/*
	============================================================
	           MUTEXES & ATOMIC COUNTERS IN GO
	============================================================

	We cover:

	1) What a data race is (conceptually)
	2) Fixing shared-state race with sync.Mutex
	3) Using sync.RWMutex for read-heavy shared maps
	4) Atomic counters: fast, lock-free increment patterns
	5) When to use: mutex vs atomic vs channels (in comments)

	IMPORTANT IDEAS:

	- Goroutines share memory → you MUST protect shared variables.
	- Tools:
	    * sync.Mutex     : mutual exclusion (one goroutine at a time)
	    * sync.RWMutex   : many readers OR one writer
	    * sync/atomic    : lock-free operations on simple numeric/boolean values
	- For structured concurrency / ownership, channels are often cleaner.
	  But in some cases, shared state with Mutex/atomic is the right tool.
*/

func MutexAtomicGolang() {
	fmt.Println("=== 1) Shared counter with race (conceptual) ===")
	demoNaiveCounterRace()
	fmt.Println()

	// fmt.Println("=== 2) Fixing the race with sync.Mutex ===")
	// demoMutexCounter()
	// fmt.Println()

	// fmt.Println("=== 3) Read-heavy map with sync.RWMutex ===")
	// demoRWMutexMap()
	// fmt.Println()

	// fmt.Println("=== 4) Atomic counter (lock-free increment) ===")
	// demoAtomicCounter()
	// fmt.Println()
}

//////////////////////////////////////////////////////////////
// 1) Shared counter with race (conceptual)
//////////////////////////////////////////////////////////////

/*
demoNaiveCounterRace:

We increment a shared variable from many goroutines WITHOUT
any synchronization.

This is *conceptually* racy.

We won’t rely on the race actually showing up here (depends on scheduler),
but with `go run -race` in a real setup you would see a data race.

What happens:

- counter++
  is NOT atomic. It's:
     1) load counter
     2) add 1
     3) store
- If two goroutines interleave those steps, increments are LOST.
*/

func demoNaiveCounterRace() {
	var counter int

	const goroutines = 5
	const increments = 1000

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				// RACE: multiple goroutines reading & writing counter
				counter++
			}
		}(i)
	}

	wg.Wait()
	fmt.Printf("[demoNaiveCounterRace] expected %d, got %d (race possible)\n",
		goroutines*increments, counter)
}

//////////////////////////////////////////////////////////////
// 2) Fixing the race with sync.Mutex
//////////////////////////////////////////////////////////////

/*
demoMutexCounter:

We fix the previous example by guarding all accesses to the shared
variable with a mutex.

PATTERN:

	var mu sync.Mutex
	var counter int

	mu.Lock()
	counter++
	mu.Unlock()

Best practice in functions:

	mu.Lock()
	defer mu.Unlock()
	// safely read/write shared state

Mutex concept:

- Only ONE goroutine may hold the lock at a time.
- Others calling Lock() will block until it’s free.
- Unlock() must be called EXACTLY once for every Lock().
*/

func demoMutexCounter() {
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
				// critical section: only one goroutine here at a time
				counter++
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()
	fmt.Printf("[demoMutexCounter] expected %d, got %d (no race)\n",
		goroutines*increments, counter)
}

//////////////////////////////////////////////////////////////
// 3) Read-heavy map with sync.RWMutex
//////////////////////////////////////////////////////////////

/*
demoRWMutexMap:

We maintain a shared cache:

	map[string]int

Multiple goroutines:

- Many READERS (lookups)
- Occasional WRITERS (updates)

Using a normal Mutex:

- Every read and write would serialize (one at a time).

Using RWMutex:

1) Read Lock (RLock / RUnlock)
- Readers use RLock/RUnlock → many readers can access concurrently.
Declares: “I am doing a read-only operation.”
Multiple goroutines can hold RLock at the same time.
Readers do NOT block other readers.
This gives maximum concurrency for read-heavy data structures.
What readers block:
While one or more readers are holding RLock(),
no writer can acquire Lock().
What readers allow:
Other readers → ✔ allowed
Writers → ❌ blocked until all readers release RUnlock()


2) Write Lock (Lock / Unlock)
- Writers use Lock/Unlock → exclusive access.
Declares: “I will modify the shared data; I require exclusive access.”
Only ONE goroutine can hold a write lock.
When a writer wants the lock:
It must wait until there are zero readers.
Once it acquires the lock, no readers OR writers may proceed.
What writers block:
All readers → ❌ blocked
All writers → ❌ blocked (only one writer at a time)
What writers allow:
Nothing — a writer is exclusive.


RULES:

- For ANY access to the shared structure:
    * read:
          mu.RLock()
          v := m[key]
          mu.RUnlock()
    * write:
          mu.Lock()
          m[key] = value
          mu.Unlock()
*/

type SafeCache struct {
	mu    sync.RWMutex
	store map[string]int
}

func NewSafeCache() *SafeCache {
	return &SafeCache{
		store: make(map[string]int),
	}
}

func (c *SafeCache) Get(key string) (int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.store[key]
	return v, ok
}

func (c *SafeCache) Set(key string, value int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = value
}

func demoRWMutexMap() {
	cache := NewSafeCache()

	// Preload some data
	cache.Set("a", 1)
	cache.Set("b", 2)

	var wg sync.WaitGroup

	// Writer goroutine: occasionally updates values
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 3; i <= 5; i++ {
			time.Sleep(150 * time.Millisecond)
			key := fmt.Sprintf("k%d", i)
			fmt.Println("[writer] updating", key, "=", i)
			cache.Set(key, i)
		}
	}()

	// Multiple readers: hammer the cache
	reader := func(id int) {
		defer wg.Done()
		for k := 0; k < 5; k++ {
			time.Sleep(80 * time.Millisecond)
			for _, key := range []string{"a", "b", "k3", "k4", "k5"} {
				if v, ok := cache.Get(key); ok {
					fmt.Printf("[reader %d] %s = %d\n", id, key, v)
				} else {
					fmt.Printf("[reader %d] %s not set yet\n", id, key)
				}
			}
		}
	}

	// Start several readers
	readerCount := 3
	wg.Add(readerCount)
	for i := 1; i <= readerCount; i++ {
		go reader(i)
	}

	wg.Wait()
	fmt.Println("[demoRWMutexMap] cache demo finished")
}

//////////////////////////////////////////////////////////////
// 4) Atomic counter (lock-free increment)
//////////////////////////////////////////////////////////////

/*
demoAtomicCounter:

For simple numeric counters, `sync/atomic` can be faster than mutexes,
because it uses CPU atomic instructions instead of locking.

Classic older style:

	var c int64
	atomic.AddInt64(&c, 1)
	v := atomic.LoadInt64(&c)

Since Go 1.19+ there are types like atomic.Int64,
but here we show the pointer-based style which is widely seen.

Things atomics are good for:

- request counters
- metrics
- simple flags (e.g., "closed" bool)

Things atomics are NOT good for:

- complex data structures (maps, slices, structs with invariants)
- multi-field updates that must be consistent

For those, use Mutex/RWMutex instead.
*/

func demoAtomicCounter() {
	var counter int64 // must be 64-bit aligned (on 64-bit arch it is)

	const goroutines = 5
	const increments = 1000

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				atomic.AddInt64(&counter, 1)
			}
		}(i)
	}

	wg.Wait()

	// Load atomic value
	final := atomic.LoadInt64(&counter)
	fmt.Printf("[demoAtomicCounter] expected %d, got %d (atomic, lock-free)\n",
		goroutines*increments, final)
}

/*
============================================================
WHEN TO USE WHAT (summary)
============================================================

1) Channels
   - Best when you can model your problem as *message passing*.
   - Ownership: data flows from one goroutine to another.
   - Often reduces the need for shared state + locks.
   - Great for pipelines, worker pools, coordination, backpressure.

2) Mutex / RWMutex
   - When you MUST share in-memory state (map, struct, cache) between
     goroutines and you want clear critical sections.
   - Use Mutex:
       * when reads/writes are balanced
       * or simplicity is more important than micro-optimization.
   - Use RWMutex:
       * when there are MANY reads and FEW writes to the same data.

3) Atomics
   - For very small/simple pieces of shared state like:
       * counters (int64)
       * flags (int32 / uint32 toggles)
   - Avoid complex logic using many atomic operations; it's easy to
     introduce subtle memory ordering bugs.
   - Usually wrapped in small helper types.

4) Context
   - Not a replacement for Mutex/atomic.
   - Used together with these when you need cancellation/timeouts
     for goroutines that also share state.

5) Golden rule:
   - If you find yourself doing complex atomic sequences,
     it's often better to step back and:
        * introduce a Mutex, OR
        * redesign with channels so that only one goroutine owns the state.
*/
