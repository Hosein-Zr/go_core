// File: cond_once_pool_forselect.go
package advance

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

/*
	============================================================
	    sync.NewCond, sync.Once, sync.Pool, for-select pattern
	============================================================

	This file has four advanced topics:

	1) sync.NewCond  -> condition variables for "wait until condition"
	    demoCondBoundedQueue()

	2) sync.Once     -> run init code exactly once (thread-safe)
	    demoOnceInit()

	3) sync.Pool     -> reuse temporary objects to reduce allocations
	    demoPoolWorkers()

	4) for { select { ... } } pattern
	    -> long-lived goroutine that handles multiple events
	    demoForSelectPattern()
*/

func SyncGolang() {
	fmt.Println("=== 1) sync.NewCond: bounded queue with producers/consumers ===")
	demoCondBoundedQueue()
	fmt.Println()

	fmt.Println("=== 2) sync.Once: safe one-time initialization ===")
	demoOnceInit()
	fmt.Println()

	fmt.Println("=== 3) sync.Pool: reusing temporary buffers ===")
	demoPoolWorkers()
	fmt.Println()

	fmt.Println("=== 4) for-select pattern: long-lived worker ===")
	demoForSelectPattern()
	fmt.Println()
}

//////////////////////////////////////////////////////////////
// 1) sync.NewCond — BOUNDED QUEUE
//////////////////////////////////////////////////////////////

/*
Use-case:
- You have a queue with a fixed capacity.
- Producers must wait when the queue is full.
- Consumers must wait when the queue is empty.

We *could* busy-loop (poll), but that wastes CPU. Instead:

sync.Cond = condition variable:
- Always paired with some mutex protecting shared state.
- Wait() atomically:
    * unlocks the mutex
    * puts the goroutine to sleep
    * when signaled, re-locks the mutex and returns
- Signal() wakes ONE waiter.
- Broadcast() wakes ALL waiters.

We build:

	type BoundedQueue struct {
	    mu    sync.Mutex
	    notEmpty *sync.Cond
	    notFull  *sync.Cond
	    data []int
	    cap  int
	}

Methods:
- Enqueue(x) blocks when full, waits on notFull.
- Dequeue() blocks when empty, waits on notEmpty.
*/

type BoundedQueue struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	data     []int
	capacity int
}

func NewBoundedQueue(cap int) *BoundedQueue {
	bq := &BoundedQueue{
		capacity: cap,
	}
	bq.notEmpty = sync.NewCond(&bq.mu)
	bq.notFull = sync.NewCond(&bq.mu)
	return bq
}

func (b *BoundedQueue) Enqueue(x int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	// While full, wait for space.
	for len(b.data) == b.capacity {
		b.notFull.Wait()
	}
	b.data = append(b.data, x)
	// Queue is no longer empty → wake one waiting consumer.
	b.notEmpty.Signal()
}

func (b *BoundedQueue) Dequeue() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	// While empty, wait for item.
	for len(b.data) == 0 {
		b.notEmpty.Wait()
	}
	x := b.data[0]
	b.data = b.data[1:]
	// Queue is no longer full → wake one waiting producer.
	b.notFull.Signal()
	return x
}

func demoCondBoundedQueue() {
	queue := NewBoundedQueue(3)

	var wg sync.WaitGroup

	// Consumers
	for c := 1; c <= 2; c++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 5; i++ {
				v := queue.Dequeue()
				fmt.Printf("[consumer %d] got %d\n", id, v)
				time.Sleep(150 * time.Millisecond)
			}
		}(c)
	}

	// Producers
	for p := 1; p <= 2; p++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 5; i++ {
				v := id*100 + i
				fmt.Printf("[producer %d] enqueue %d\n", id, v)
				queue.Enqueue(v)
				time.Sleep(80 * time.Millisecond)
			}
		}(p)
	}

	wg.Wait()
	fmt.Println("[demoCondBoundedQueue] all producers/consumers done")
}

//////////////////////////////////////////////////////////////
// 2) sync.Once — ONE-TIME INIT
//////////////////////////////////////////////////////////////

/*
Use-case:
- You have some expensive / critical initialization that must run
  exactly once, even if many goroutines call it concurrently.
  Examples: config load, DB connection pool, logger, etc.

sync.Once guarantees:
- The function passed to Do(f) runs at most once (even with races).
- All other calls to Do(f) will block until the first call finishes.

Pattern:

	var once sync.Once
	var instance *Something

	func GetSomething() *Something {
	    once.Do(func() {
	        instance = &Something{...}  // real init
	    })
	    return instance
	}
*/

var (
	once           sync.Once
	globalResource *ExpensiveResource
	initCount      int32 // just for demo; atomically count how often init runs
)

type ExpensiveResource struct {
	CreatedAt time.Time
	ID        int
}

func initGlobalResource() {
	// This function SHOULD only run once.
	atomic.AddInt32(&initCount, 1)
	fmt.Println("[initGlobalResource] running heavy init...")
	time.Sleep(300 * time.Millisecond) // simulate heavy work
	globalResource = &ExpensiveResource{
		CreatedAt: time.Now(),
		ID:        42,
	}
	fmt.Println("[initGlobalResource] init done")
}

func GetGlobalResource() *ExpensiveResource {
	once.Do(initGlobalResource)
	return globalResource
}

func demoOnceInit() {
	var wg sync.WaitGroup
	const callers = 5

	wg.Add(callers)
	for i := 1; i <= callers; i++ {
		go func(id int) {
			defer wg.Done()
			fmt.Printf("[caller %d] requesting resource\n", id)
			r := GetGlobalResource()
			fmt.Printf("[caller %d] got resource ID=%d createdAt=%s\n",
				id, r.ID, r.CreatedAt.Format("15:04:05.000"))
		}(i)
	}

	wg.Wait()
	fmt.Println("[demoOnceInit] initCount should be 1, actual:", atomic.LoadInt32(&initCount))
}

//////////////////////////////////////////////////////////////
// 3) sync.Pool — OBJECT REUSE
//////////////////////////////////////////////////////////////

/*
Use-case:
- In high-throughput systems you allocate many short-lived objects
  (e.g. []byte buffers, temporary structs).
- GC overhead becomes significant.
- sync.Pool lets you reuse these objects between requests.

Properties:

- Lock-free, safe for concurrent use.
- Items may be dropped at any time (GC can clear them),
  so it's a *cache*, not a strict pool.

Pattern:

	var bufPool = sync.Pool{
	    New: func() any { return make([]byte, 0, 4096) },
	}

	get := bufPool.Get().([]byte)
	... use it ...
	bufPool.Put(get)
*/

var bufPool = sync.Pool{
	New: func() any {
		// New buffer when pool is empty.
		fmt.Println("[bufPool] allocating new buffer")
		return make([]byte, 0, 1024)
	},
}

func handleRequestWithBuffer(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	// Get buffer from pool.
	buf := bufPool.Get().([]byte)
	// Reset length but keep capacity (we reuse it).
	buf = buf[:0]

	// Simulate writing into buffer
	buf = append(buf, fmt.Sprintf("response for request %d", id)...)

	// "Send" the response (here we just print)
	fmt.Printf("[handler %d] len=%d cap=%d data=%q\n", id, len(buf), cap(buf), string(buf))

	// Put buffer back into pool for reuse.
	bufPool.Put(buf)
}

func demoPoolWorkers() {
	var wg sync.WaitGroup
	const reqs = 8

	wg.Add(reqs)
	for i := 1; i <= reqs; i++ {
		go handleRequestWithBuffer(i, &wg)
	}

	wg.Wait()
	fmt.Println("[demoPoolWorkers] all handlers done (buffers reused via pool)")
}

//////////////////////////////////////////////////////////////
// 4) for-select PATTERN — LONG-LIVED WORKER
//////////////////////////////////////////////////////////////

/*
for { select { ... } } is *the* standard pattern for
long-lived goroutines that react to multiple events.

Use-case here:

- Worker goroutine that:
    * receives jobs on jobs chan
    * sends heartbeats on a ticker
    * stops when done chan is closed

Pattern:

	for {
	    select {
	    case job := <-jobs:
	        handle(job)
	    case <-ticker.C:
	        heartbeat()
	    case <-done:
	        cleanup; return
	    }
	}
*/

type Job struct {
	ID int
}

func forSelectWorker(id int, jobs <-chan Job, done <-chan struct{}) {
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("[worker %d] jobs closed, exiting\n", id)
				return
			}
			fmt.Printf("[worker %d] processing job %d\n", id, job.ID)
			time.Sleep(150 * time.Millisecond) // simulate work

		case t := <-ticker.C:
			// Heartbeat to show worker is alive even with no jobs.
			fmt.Printf("[worker %d] heartbeat at %s\n", id, t.Format("15:04:05.000"))

		case <-done:
			fmt.Printf("[worker %d] received done signal, exiting\n", id)
			return
		}
	}
}

func demoForSelectPattern() {
	jobs := make(chan Job)
	done := make(chan struct{})

	// Start worker
	go forSelectWorker(1, jobs, done)

	// Send some jobs
	for i := 1; i <= 4; i++ {
		jobs <- Job{ID: i}
		time.Sleep(200 * time.Millisecond)
	}

	// Close jobs and wait a bit
	close(jobs)
	time.Sleep(500 * time.Millisecond)

	// Or we could signal done instead:
	// close(done)

	// Give worker time to print exit log
	time.Sleep(300 * time.Millisecond)
	fmt.Println("[demoForSelectPattern] demo finished")
}
