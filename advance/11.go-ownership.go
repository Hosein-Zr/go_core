// File: stateful_goroutines_demo.go
package advance

import (
	"context"
	"fmt"
	"time"
)

/*
	============================================================
	                  STATEFUL GOROUTINES IN GO
	============================================================

	CORE IDEA (VERY IMPORTANT):

	Instead of:
		- many goroutines sharing the same variable/map
		- and protecting it with mutexes,

	we can:
		- put the state inside ONE goroutine,
		- talk to it ONLY via channels.

	This goroutine "owns" the state → no data races by design.

	This is VERY Go-ish and often easier to reason about than locks.

	We’ll implement 3 patterns:

	1) Counter server
	   - All increments/reads go through one goroutine.

	2) Key–value store server (like a tiny in-memory DB)
	   - Single goroutine owns a map[string]string
	   - Clients send commands and get responses via channels.

	3) Context-aware job queue
	   - A goroutine owns a queue (slice) of jobs.
	   - Producers submit jobs; consumers ask for jobs.
	   - Cancellation via context (we stop the whole system cleanly).

	These patterns are a bridge between Go’s concurrency and
	the “actor model” (like in Erlang, Akka, etc.).
*/

func OwnerShipGolang() {
	fmt.Println("=== 1) Counter server (stateful goroutine) ===")
	demoCounterServer()
	fmt.Println()

	fmt.Println("=== 2) Key–value store server ===")
	demoKVServer()
	fmt.Println()

	fmt.Println("=== 3) Context-aware job queue server ===")
	demoJobQueueServer()
	fmt.Println()
}

//////////////////////////////////////////////////////////////
// 1) Counter server (stateful goroutine)
//////////////////////////////////////////////////////////////

/*
We build a small "counter server":

- It runs in a goroutine.
- Internal state: an integer `count`.
- Clients send requests via a single `requests` channel.

Each request includes:
	- the operation (increment / get / reset)
	- any needed value (e.g., "how much to add")
	- a response channel to send back the result.

This is a *classic* stateful goroutine pattern.
*/

type counterOpType int

const (
	opInc counterOpType = iota
	opGet
	opReset
)

type counterRequest struct {
	op      counterOpType
	delta   int          // used for increment
	replyCh chan int     // send back the current value if needed
}

func startCounterServer() chan<- counterRequest {
	// Channel via which clients talk to the counter goroutine
	reqCh := make(chan counterRequest)

	go func() {
		count := 0 // state owned ONLY by this goroutine

		for req := range reqCh {
			switch req.op {
			case opInc:
				count += req.delta
				// Optionally reply with new value
				if req.replyCh != nil {
					req.replyCh <- count
				}

			case opGet:
				req.replyCh <- count

			case opReset:
				count = 0
				if req.replyCh != nil {
					req.replyCh <- count
				}
			}
		}

		fmt.Println("[counterServer] request channel closed, exiting")
	}()

	return reqCh
}

func demoCounterServer() {
	reqCh := startCounterServer()

	// Helper to increment and print
	inc := func(delta int) {
		reply := make(chan int)
		reqCh <- counterRequest{op: opInc, delta: delta, replyCh: reply}
		val := <-reply
		fmt.Println("[client] increment by", delta, "→ count =", val)
	}

	// Helper to get current value
	get := func() int {
		reply := make(chan int)
		reqCh <- counterRequest{op: opGet, replyCh: reply}
		return <-reply
	}

	inc(5)
	inc(3)
	fmt.Println("[client] current count =", get())

	// Reset
	reply := make(chan int)
	reqCh <- counterRequest{op: opReset, replyCh: reply}
	fmt.Println("[client] after reset, count =", <-reply)

	// Close server
	close(reqCh)
	time.Sleep(100 * time.Millisecond)
}

//////////////////////////////////////////////////////////////
// 2) Key–value store server (map ownership)
//////////////////////////////////////////////////////////////

/*
We now build a tiny in-memory key–value store:

	- One goroutine owns: map[string]string
	- Requests:
		* SET key, value
		* GET key
		* DELETE key
		* LIST keys

	- Clients send `kvRequest` structs on a single channel.
	- Each request has a replyCh to get a response.

This is very similar to what you might do for:
	- in-memory cache,
	- session store,
	- simple message router.

NO mutexes needed, because only the server goroutine
ever touches the map.
*/

type kvOpType int

const (
	kvSet kvOpType = iota
	kvGet
	kvDelete
	kvListKeys
)

type kvRequest struct {
	op      kvOpType
	key     string
	value   string
	replyCh chan kvResponse
}

type kvResponse struct {
	value string
	keys  []string
	ok    bool
}

func startKVServer() chan<- kvRequest {
	reqCh := make(chan kvRequest)

	go func() {
		store := make(map[string]string)

		for req := range reqCh {
			switch req.op {
			case kvSet:
				store[req.key] = req.value
				req.replyCh <- kvResponse{ok: true}
			case kvGet:
				v, ok := store[req.key]
				req.replyCh <- kvResponse{value: v, ok: ok}
			case kvDelete:
				_, ok := store[req.key]
				delete(store, req.key)
				req.replyCh <- kvResponse{ok: ok}
			case kvListKeys:
				keys := make([]string, 0, len(store))
				for k := range store {
					keys = append(keys, k)
				}
				req.replyCh <- kvResponse{keys: keys, ok: true}
			}
		}

		fmt.Println("[kvServer] request channel closed, exiting")
	}()

	return reqCh
}

func demoKVServer() {
	reqCh := startKVServer()

	// Helper functions to interact with server

	set := func(k, v string) {
		reply := make(chan kvResponse)
		reqCh <- kvRequest{op: kvSet, key: k, value: v, replyCh: reply}
		<-reply
		fmt.Printf("[client] SET %q = %q\n", k, v)
	}

	get := func(k string) {
		reply := make(chan kvResponse)
		reqCh <- kvRequest{op: kvGet, key: k, replyCh: reply}
		res := <-reply
		if res.ok {
			fmt.Printf("[client] GET %q → %q\n", k, res.value)
		} else {
			fmt.Printf("[client] GET %q → <not found>\n", k)
		}
	}

	del := func(k string) {
		reply := make(chan kvResponse)
		reqCh <- kvRequest{op: kvDelete, key: k, replyCh: reply}
		res := <-reply
		fmt.Printf("[client] DEL %q → ok=%v\n", k, res.ok)
	}

	listKeys := func() {
		reply := make(chan kvResponse)
		reqCh <- kvRequest{op: kvListKeys, replyCh: reply}
		res := <-reply
		fmt.Printf("[client] KEYS → %v\n", res.keys)
	}

	set("user:1", "Alice")
	set("user:2", "Bob")
	get("user:1")
	get("user:3")
	listKeys()
	del("user:2")
	listKeys()

	// Shut down
	close(reqCh)
	time.Sleep(100 * time.Millisecond)
}

//////////////////////////////////////////////////////////////
// 3) Context-aware job queue server
//////////////////////////////////////////////////////////////

/*
We build a more dynamic example:

- A "job queue server" goroutine that owns a slice of jobs (int IDs).
- Producers call `submit(jobID)` which sends a command.
- Consumers call `requestJob()` to get the next job, if available.
- The server supports:
	* enqueue job
	* dequeue job
	* shutdown on context cancel

Why this is interesting:

- You get centralized control over:
	* queue size
	* policies (drop, prioritize, etc.)
	* cancellations
- You don't expose the internal slice to multiple goroutines.

We use:

	type jobCommand struct {
	    op        jobOpType
	    jobID     int
	    replyCh   chan jobResult
	}

	server goroutine:
		- keeps []int queue
		- processes commands in a select with ctx.Done()
*/

type jobOpType int

const (
	jobEnqueue jobOpType = iota
	jobDequeue
)

type jobCommand struct {
	op      jobOpType
	jobID   int
	replyCh chan jobResult
}

type jobResult struct {
	jobID int
	ok    bool
}

func startJobQueueServer(ctx context.Context) chan<- jobCommand {
	cmdCh := make(chan jobCommand)

	go func() {
		defer fmt.Println("[jobQueueServer] exiting")

		var queue []int

		for {
			select {
			case <-ctx.Done():
				fmt.Println("[jobQueueServer] context canceled:", ctx.Err())
				return

			case cmd, ok := <-cmdCh:
				if !ok {
					fmt.Println("[jobQueueServer] command channel closed")
					return
				}

				switch cmd.op {
				case jobEnqueue:
					queue = append(queue, cmd.jobID)
					fmt.Println("[jobQueueServer] enqueued job", cmd.jobID)
					if cmd.replyCh != nil {
						cmd.replyCh <- jobResult{ok: true}
					}

				case jobDequeue:
					if len(queue) == 0 {
						// no job available
						cmd.replyCh <- jobResult{ok: false}
						continue
					}
					jobID := queue[0]
					queue = queue[1:]
					fmt.Println("[jobQueueServer] dequeued job", jobID)
					cmd.replyCh <- jobResult{jobID: jobID, ok: true}
				}
			}
		}
	}()

	return cmdCh
}

func demoJobQueueServer() {
	// Context with timeout: we don't want the server to run forever
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	cmdCh := startJobQueueServer(ctx)

	// Helper functions
	submitJob := func(id int) {
		reply := make(chan jobResult)
		cmdCh <- jobCommand{op: jobEnqueue, jobID: id, replyCh: reply}
		<-reply // ignore ok
		fmt.Println("[client] submitted job", id)
	}

	requestJob := func(workerID int) {
		reply := make(chan jobResult)
		cmdCh <- jobCommand{op: jobDequeue, replyCh: reply}
		res := <-reply
		if !res.ok {
			fmt.Printf("[worker %d] no job available\n", workerID)
			return
		}
		fmt.Printf("[worker %d] got job %d\n", workerID, res.jobID)
	}

	// Simulate producer
	go func() {
		for i := 1; i <= 5; i++ {
			submitJob(i)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// Simulate 2 workers pulling jobs
	go func() {
		for {
			requestJob(1)
			time.Sleep(120 * time.Millisecond)
		}
	}()
	go func() {
		for {
			requestJob(2)
			time.Sleep(150 * time.Millisecond)
		}
	}()

	// Wait until context timeout fires
	<-ctx.Done()
	fmt.Println("[demoJobQueueServer] ctx done:", ctx.Err())

	// Close command channel (optional here since ctx already cancels)
	close(cmdCh)
	time.Sleep(100 * time.Millisecond)
}

/*
============================================================
WHY STATEFUL GOROUTINES ARE POWERFUL
============================================================

1) No shared-memory races:
   - Only ONE goroutine ever touches the state.
   - All other goroutines communicate by sending messages (structs)
     to that owner goroutine.

2) Natural isolation & encapsulation:
   - The state (counter, map, queue, etc.) is effectively "private".
   - API surface = types of messages (request structs) and reply styles.

3) Backpressure & control:
   - Since everything goes through channels, you can:
       * bound queue sizes
       * apply priorities
       * do rate limiting / dropping policies inside the owner.

4) Fits very well with context:
   - Owner goroutine listens to ctx.Done().
   - Cancelling the context cleanly shuts down the entire little subsystem.

When to use this pattern:

- When you have a “little service” inside your app:
    * a cache
    * a job router
    * a metrics aggregator
    * a connection manager
- And you want strong control + simple reasoning, without complex locks.
*/
