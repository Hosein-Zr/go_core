// File: rate_limiting_algorithms.go
package advance

import (
	"fmt"
	"sync"
	"time"
)

/*
	============================================================
	               RATE LIMITING ALGORITHMS IN GO
	============================================================

	We’ll implement and DEMO three classic algorithms:

	1) Fixed Window Counter
	2) Token Bucket
	3) Leaky Bucket

	All examples are:
	- In-memory (single process)
	- Synchronous (Allow() bool style)
	- With enough logging so you can "see" the behavior

	These patterns are used in:
	- API gateways (per-API key, per-IP)
	- Login throttling
	- Background job scheduling
	- Outbound request throttling (microservices, 3rd-party APIs)
*/

func RLGolang() {
	fmt.Println("=== 1) Fixed Window Counter demo ===")
	demoFixedWindow()
	fmt.Println()

	fmt.Println("=== 2) Token Bucket demo ===")
	demoTokenBucket()
	fmt.Println()

	fmt.Println("=== 3) Leaky Bucket demo ===")
	demoLeakyBucket()
	fmt.Println()
}

///////////////////////////////////////////////////////////////////////////////
// 1) FIXED WINDOW COUNTER
///////////////////////////////////////////////////////////////////////////////

/*
FixedWindowLimiter:

- You define:
    * maxRequests:   max allowed requests per window
    * window:        window length (e.g. 1 second)

- For each window:
    - We count how many requests arrived.
    - If count <= maxRequests → Allow
    - If count > maxRequests  → Reject

Time is split into discrete windows, e.g.:

    [0s,1s), [1s,2s), [2s,3s), ...

Pros:
  - Very simple to implement.
Cons:
  - Burstiness at window boundaries:
      * e.g. 10 reqs at 0.99s and 10 reqs at 1.01s
        → 20 reqs in 0.02s but still allowed.
*/

type FixedWindowLimiter struct {
	mu          sync.Mutex
	maxRequests int
	window      time.Duration

	windowStart time.Time
	counter     int
}

func NewFixedWindowLimiter(maxRequests int, window time.Duration) *FixedWindowLimiter {
	return &FixedWindowLimiter{
		maxRequests: maxRequests,
		window:      window,
		windowStart: time.Now(),
	}
}

// Allow returns true if the request is allowed in the current window.
func (l *FixedWindowLimiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	// Check if the current window has expired
	if now.Sub(l.windowStart) >= l.window {
		// Move to a new window
		l.windowStart = now
		l.counter = 0
	}

	if l.counter < l.maxRequests {
		l.counter++
		return true
	}

	return false
}

func demoFixedWindow() {
	// Allow at most 5 requests per second
	lim := NewFixedWindowLimiter(5, time.Second)

	fmt.Println("[FixedWindow] 5 requests per 1s window")
	start := time.Now()

	for i := 1; i <= 10; i++ {
		allowed := lim.Allow()
		fmt.Printf("  t=%.3fs, request #%02d → allowed=%v\n",
			time.Since(start).Seconds(), i, allowed)

		// Send requests quickly (every 150ms)
		time.Sleep(150 * time.Millisecond)
	}
}

///////////////////////////////////////////////////////////////////////////////
// 2) TOKEN BUCKET
///////////////////////////////////////////////////////////////////////////////

/*
TokenBucketLimiter:

- Most common practical RL algorithm.

Concept:

- A "bucket" holds tokens up to "capacity".
- Tokens are added at a constant rate (fillRate tokens/second).
- Each request requires 1 token:
    * If bucket has ≥1 token → remove 1 token, allow.
    * If bucket has <1 token → reject (or block, depending on design).

Pros:
  - Supports bursts:
      * If no requests for a while, tokens accumulate up to capacity.
      * Then a short burst of requests is allowed immediately.
  - Smooth rate over time.

We implement a *non-blocking* Allow() bool version:
- If there’s no token → we simply return false.
*/

type TokenBucketLimiter struct {
	mu       sync.Mutex
	capacity float64       // max tokens
	tokens   float64       // current tokens
	fillRate float64       // tokens per second
	lastRef  time.Time     // last refill time
}

// NewTokenBucketLimiter:
//   capacity: max burst size
//   fillRate: tokens added per second
func NewTokenBucketLimiter(capacity, fillRate float64) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		capacity: capacity,
		tokens:   capacity, // start full to allow initial burst
		fillRate: fillRate,
		lastRef:  time.Now(),
	}
}

// refill adds tokens based on elapsed time (up to capacity).
func (l *TokenBucketLimiter) refill() {
	now := time.Now()
	elapsed := now.Sub(l.lastRef).Seconds()
	if elapsed <= 0 {
		return
	}

	// Add tokens = elapsedSeconds * fillRate
	l.tokens += elapsed * l.fillRate
	if l.tokens > l.capacity {
		l.tokens = l.capacity
	}
	l.lastRef = now
}

// Allow tries to take 1 token. Returns true if allowed.
func (l *TokenBucketLimiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.refill()

	if l.tokens >= 1.0 {
		l.tokens -= 1.0
		return true
	}
	return false
}

func demoTokenBucket() {
	// Example:
	//   capacity = 5 tokens (max burst 5)
	//   fillRate = 2 tokens/sec (avg 2 requests/sec allowed)
	lim := NewTokenBucketLimiter(5, 2)

	start := time.Now()
	fmt.Println("[TokenBucket] capacity=5, fillRate=2 tokens/sec")
	fmt.Println("  Phase 1: quick burst of 10 requests (every 100ms)")

	// Phase 1: burst
	for i := 1; i <= 10; i++ {
		allowed := lim.Allow()
		fmt.Printf("    t=%.3fs, req #%02d → allowed=%v\n",
			time.Since(start).Seconds(), i, allowed)
		time.Sleep(100 * time.Millisecond)
	}

	// Phase 2: wait some time so tokens refill
	fmt.Println("  Phase 2: sleep 2 seconds to refill tokens...")
	time.Sleep(2 * time.Second)

	fmt.Println("  Phase 3: another burst of 5 requests")
	for i := 11; i <= 15; i++ {
		allowed := lim.Allow()
		fmt.Printf("    t=%.3fs, req #%02d → allowed=%v\n",
			time.Since(start).Seconds(), i, allowed)
		time.Sleep(100 * time.Millisecond)
	}
}

///////////////////////////////////////////////////////////////////////////////
// 3) LEAKY BUCKET
///////////////////////////////////////////////////////////////////////////////

/*
LeakyBucketLimiter:

Concept:

- We have a "bucket" that leaks at a constant rate.
- Requests arrive and are queued in the bucket.
- The system processes requests at a fixed rate (the leak).
- If the bucket (queue) is full when a new request arrives:
    * either drop it
    * or block (depending on design)

Intuition:

- Think of water poured into a bucket with a hole:
    * Water leaks at a constant rate
    * If poured too fast, bucket overflows (drop).

Implementation strategy here:

- Internally:
    - a buffered channel `queue` that stores pending requests.
    - a goroutine that drains `queue` at a fixed interval leakInterval.

- Allow():
    - tries to enqueue a request:
        * if queue has space → true (will be processed later at fixed rate)
        * if queue is full → false (overflow)

This is closer to "smoothing" traffic than hard "N requests per second".
*/

type LeakyBucketLimiter struct {
	queue        chan struct{}
	leakInterval time.Duration
	stop         chan struct{}
}

// NewLeakyBucketLimiter:
//   capacity:     max queued requests (bucket size)
//   leakInterval: how often one request is processed (constant rate)
func NewLeakyBucketLimiter(capacity int, leakInterval time.Duration) *LeakyBucketLimiter {
	l := &LeakyBucketLimiter{
		queue:        make(chan struct{}, capacity),
		leakInterval: leakInterval,
		stop:         make(chan struct{}),
	}
	go l.leakLoop()
	return l
}

// leakLoop: background goroutine that "processes" requests at a fixed rate.
func (l *LeakyBucketLimiter) leakLoop() {
	ticker := time.NewTicker(l.leakInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			select {
			case <-l.queue:
				// We "processed" one request
				// (in real systems, you'd actually do some work here)
			default:
				// No queued requests at the moment
			}
		case <-l.stop:
			return
		}
	}
}

// Allow tries to enqueue a request. Returns true if queued (i.e. accepted).
func (l *LeakyBucketLimiter) Allow() bool {
	select {
	case l.queue <- struct{}{}:
		return true
	default:
		// queue full → overflow → reject
		return false
	}
}

// Stop gracefully stops the leak loop.
func (l *LeakyBucketLimiter) Stop() {
	close(l.stop)
}

func demoLeakyBucket() {
	// Example:
	//   capacity     = 3 (at most 3 pending requests queued)
	//   leakInterval = 200ms → process 5 requests per second (max)
	lim := NewLeakyBucketLimiter(3, 200*time.Millisecond)
	defer lim.Stop()

	start := time.Now()
	fmt.Println("[LeakyBucket] capacity=3, leakInterval=200ms (max ~5 req/sec)")

	// Simulate bursty traffic: 10 requests every 80ms
	for i := 1; i <= 10; i++ {
		allowed := lim.Allow()
		status := "ACCEPTED"
		if !allowed {
			status = "DROPPED (bucket overflow)"
		}

		fmt.Printf("  t=%.3fs, request #%02d → %s\n",
			time.Since(start).Seconds(), i, status)

		time.Sleep(80 * time.Millisecond)
	}

	// Wait some time so the leakLoop can drain remaining queued requests.
	time.Sleep(1 * time.Second)
	fmt.Println("[LeakyBucket] demo finished")
}

/*
============================================================
ALGORITHM COMPARISON (mental model)
============================================================

1) Fixed Window Counter
   - Easy to implement.
   - "X requests per window of length T."
   - Problem: boundary bursts (many requests at end+start of adjacent windows).

2) Token Bucket
   - Most common general-purpose rate limiter.
   - Controls *average* rate but allows bursts up to capacity.
   - Good for:
       * user APIs
       * outbound HTTP clients
       * CLI tools hitting external APIs

3) Leaky Bucket
   - Smooths traffic: processes at a constant rate.
   - Good mental model: queue drained at fixed rate.
   - Good for:
       * smoothing spikes
       * preventing downstream overload by controlling processing rate.

Implementation patterns in Go:

- For Single instance:
    * store limiters in memory, keyed by client/IP/user.
- For Distributed system:
    * you need shared storage (Redis, etc.) or algorithms that approximate
      these behaviors in a distributed way.

In this file we focused on the *core concurrency logic* and internal structure
of each algorithm, which is exactly what you want for advanced understanding.
*/
