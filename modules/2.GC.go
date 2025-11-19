package modules

// File: gc_playground.go
//
// This file is a small "lab" project for experimenting with advanced
// Go memory & GC concepts:
//
//   1. Escape analysis (stack vs heap)
//   2. Reducing allocations
//   3. sync.Pool (object/buffer pooling)
//   4. Goroutine patterns that are GC-friendly
//   5. Basic GC inspection (MemStats, gctrace hint)
//
// You can run and modify this file to see GC behavior with:
//
//   GODEBUG=gctrace=1 go run gc_playground.go
//
// or to see escape analysis:
//
//   go build -gcflags="-m" gc_playground.go
//
// Every section has comments explaining what each part does and why.

import (
	"bytes"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func GC() {
	fmt.Println("=== Go GC Playground ===")

	// 1) Escape analysis: stack vs heap
	fmt.Println("\n--- 1) Escape analysis demo ---")
	escapeStackVsHeapDemo()

	// 2) Many allocations vs pooled allocations
	fmt.Println("\n--- 2) Allocations vs sync.Pool demo ---")
	allocDemoWithoutPool()
	allocDemoWithPool()

	// 3) Goroutine pattern: naive vs worker pool
	fmt.Println("\n--- 3) Goroutine patterns demo ---")
	goroutineNaive()
	goroutineWithWorkerPool()

	// 4) Check basic GC stats (how many GCs so far, heap size)
	fmt.Println("\n--- 4) GC stats ---")
	printMemStats()
}

// ============================================================================
// 1. ESCAPE ANALYSIS: STACK VS HEAP
// ============================================================================

// escapeStackVsHeapDemo shows two similar functions.
// One returns a pointer (forces heap allocation).
// The other returns a value (can usually stay on stack).
func escapeStackVsHeapDemo() {
	// This call returns *int, so the integer must live on heap.
	// The compiler sees that its address is returned and marks it as escaping.
	p := allocOnHeap()
	fmt.Printf("heap value: %d\n", *p)

	// This call returns an int by value, so no pointer is involved.
	// The value can stay on stack and be copied when returned.
	v := allocOnStack()
	fmt.Printf("stack-friendly value: %d\n", v)

	// NOTE:
	// To see this in action, run:
	//   go build -gcflags="-m" gc_playground.go
	// and look for lines mentioning "escapes to heap".
}

// allocOnHeap returns a pointer, so its local variable escapes to heap.
func allocOnHeap() *int {
	x := 42 // local variable
	// Because we return &x, x must live longer than this function's stack frame.
	// This forces x to be allocated on the heap.
	return &x
}

// allocOnStack returns value by copy; compiler can keep it on stack.
func allocOnStack() int {
	x := 42
	// Returning x by value does not require heap allocation.
	// The caller gets a copy.
	return x
}

// ============================================================================
// 2. REDUCING ALLOCATIONS WITH sync.Pool
// ============================================================================

// In real backends, creating many short-lived objects (e.g. buffers) can
// increase GC pressure. sync.Pool lets us reuse objects instead of
// constantly allocating new ones.

// bufPool is a pool of []byte buffers. It is safe for concurrent use.
var bufPool = sync.Pool{
	New: func() any {
		// New is called when Pool is empty.
		// Here we allocate a 4KB buffer.
		return make([]byte, 0, 4096)
	},
}

// allocDemoWithoutPool simulates heavy allocations without pooling.
func allocDemoWithoutPool() {
	fmt.Println("allocDemoWithoutPool: creating 50,000 buffers without pooling")

	var total int
	for i := 0; i < 50_000; i++ {
		// BAD PATTERN in hot paths:
		// This allocates a new buffer every time, increasing GC work.
		b := make([]byte, 0, 4096)
		b = append(b, "hello, world"...)
		total += len(b)
	}

	fmt.Printf("allocDemoWithoutPool: total = %d bytes\n", total)
}

// allocDemoWithPool does the same work but reuses buffers via sync.Pool.
func allocDemoWithPool() {
	fmt.Println("allocDemoWithPool: reusing 50,000 buffers with sync.Pool")

	var total int
	for i := 0; i < 50_000; i++ {
		// Get buffer from pool (either reused or freshly allocated).
		b := bufPool.Get().([]byte)

		// IMPORTANT: Always reset slice length; capacity stays the same.
		b = b[:0]

		b = append(b, "hello, world"...)
		total += len(b)

		// Put buffer back in the pool for reuse.
		bufPool.Put(b)
	}

	fmt.Printf("allocDemoWithPool: total = %d bytes\n", total)
}

// ============================================================================
// 3. GOROUTINE PATTERNS: NAIVE VS WORKER POOL
// ============================================================================

// Goroutines are cheap, but not free. Each goroutine has its own stack,
// and GC must scan these stacks. Creating too many goroutines can put
// extra pressure on GC.

// goroutineNaive spawns a goroutine per task (can be expensive at scale).
func goroutineNaive() {
	fmt.Println("goroutineNaive: starting 5,000 goroutines (naive pattern)")

	var wg sync.WaitGroup
	n := 5_000

	wg.Add(n)
	for i := 0; i < n; i++ {
		// Note: pass i as parameter to avoid capturing the loop variable.
		// If you capture it wrongly, it can cause subtle bugs and escapes.
		go func(taskID int) {
			defer wg.Done()
			// Simulate some tiny work; real code might process requests.
			_ = taskID * 2
		}(i)
	}
	wg.Wait()
	fmt.Println("goroutineNaive: all goroutines done")
}

// goroutineWithWorkerPool uses a fixed number of workers and a channel of jobs.
// This pattern keeps goroutine count small and predictable.
func goroutineWithWorkerPool() {
	fmt.Println("goroutineWithWorkerPool: worker pool with 50 workers for 5,000 jobs")

	const (
		numWorkers = 50
		numJobs    = 5_000
	)

	// jobs: channel of work items.
	jobs := make(chan int, numJobs)
	var wg sync.WaitGroup

	// Start a fixed number of worker goroutines.
	wg.Add(numWorkers)
	for w := 0; w < numWorkers; w++ {
		go func(workerID int) {
			defer wg.Done()
			for jobID := range jobs {
				// Simulated work:
				_ = workerID + jobID
			}
		}(w)
	}

	// Send jobs into the channel.
	for j := 0; j < numJobs; j++ {
		jobs <- j
	}
	// Close channel to signal no more jobs.
	close(jobs)

	// Wait for workers to finish.
	wg.Wait()
	fmt.Println("goroutineWithWorkerPool: all jobs done")
}

// ============================================================================
// 4. INSPECTING GC: MEMSTATS AND SMALL ALLOCATION DEMO
// ============================================================================

// printMemStats shows basic data from runtime.MemStats.
// This helps you see how much heap is used and how many GC cycles ran.
func printMemStats() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("HeapAlloc  = %v KB\n", m.HeapAlloc/1024)
	fmt.Printf("HeapSys    = %v KB\n", m.HeapSys/1024)
	fmt.Printf("NumGC      = %v\n", m.NumGC)
	fmt.Printf("LastGC     = %v\n", formatLastGCTime(m.LastGC))
}

// formatLastGCTime converts LastGC (nanoseconds since epoch) to a readable time.
func formatLastGCTime(lastGC uint64) string {
	if lastGC == 0 {
		return "never"
	}
	t := time.Unix(0, int64(lastGC))
	return t.Format(time.RFC3339)
}

// ============================================================================
// OPTIONAL: SMALL STRING/BUFFER ALLOCATION EXAMPLE
// ============================================================================

// This extra example shows how to avoid repeated string allocations
// using bytes.Buffer or strings.Builder. It is not directly about GC,
// but it reduces allocations, which indirectly helps GC.

func exampleStringBuilding() {
	// BAD: repeated string concatenation in loops can allocate many strings.
	s := ""
	for i := 0; i < 1000; i++ {
		s += "x" // may allocate new string each time
	}
	_ = s

	// BETTER: bytes.Buffer or strings.Builder reuses internal buffer.
	var buf bytes.Buffer
	for i := 0; i < 1000; i++ {
		buf.WriteByte('x')
	}
	_ = buf.String()
}
