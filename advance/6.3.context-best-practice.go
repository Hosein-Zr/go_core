// File: context_best_practices.go
package advance

import (
	"context"
	"fmt"
	"time"
)

/*
	============================================================
	       CONTEXT BEST PRACTICES & ANTI-PATTERNS
	============================================================

	This file is more "didactic": it's about *style* and *correct usage*.

	We cover:

	1) DO: function signatures and passing context down
	2) DON'T: store context in struct fields
	3) DON'T: use context.Value as a random key-value store
	4) DON'T: use context.Background() inside request handlers
	5) DO: always call cancel() (when using WithCancel/WithTimeout)
	6) DON'T: pass nil context

	Only a few functions actually run; most "bad" examples are just
	illustrations in comments so you can see the pattern.
*/

func ContextBestPracticeGolang() {
	fmt.Println("=== This file is mostly educational; see comments and small demos ===")
	demoGoodSignature()
	demoAlwaysCancel()
	demoNoNilContext()
}

/*
------------------------------------------------------------
1) DO: function signatures and passing context down
------------------------------------------------------------

GOOD STYLE:

- Context is the FIRST parameter.
- Named `ctx`.
- You pass it through call chains.
*/

func fetchUserData(ctx context.Context, userID string) (string, error) {
	// In a real implementation, you'd check ctx.Done() around blocking calls.
	select {
	case <-time.After(100 * time.Millisecond):
		// Simulate "DB query done"
		return "data-for-" + userID, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func demoGoodSignature() {
	ctx := context.Background()
	data, err := fetchUserData(ctx, "user-123")
	if err != nil {
		fmt.Println("fetchUserData error:", err)
		return
	}
	fmt.Println("fetchUserData OK:", data)
}

/*
------------------------------------------------------------
2) DON'T: store context in struct fields
------------------------------------------------------------

BAD (anti-pattern):

	type Service struct {
		ctx context.Context // ❌ don't do this
	}

Why?

- Context is about *request scope*, not application lifetime.
- It can be canceled at any time: storing it in a long-lived struct
  is confusing and unsafe.
- Different requests need different contexts.

Instead, pass ctx as an argument on every method that needs it:

	type Service struct {
		// other deps...
	}

	func (s *Service) DoThing(ctx context.Context, id string) error {
		// use ctx here
		return nil
	}

We won't compile the "bad" version to avoid confusion;
the correct style is shown above.
*/

/*
------------------------------------------------------------
3) DON'T: use context.Value as random key-value store
------------------------------------------------------------

Anti-pattern:

	ctx := context.WithValue(context.Background(), "db", dbConn)
	ctx = context.WithValue(ctx, "config", bigConfig struct)
	ctx = context.WithValue(ctx, "logger", logger)

Problems:

- Keys are strings → collision risk.
- Value data tends to grow and become "context is global map".
- Hard to track usage and type safety.

GOOD:

- Use context.Value only for small, request-scoped data like:
    - requestID
    - userID
    - traceID
- Use custom key types, not strings.
*/

type ctxKey1 string

const ctxKeyRequestID1 ctxKey1 = "requestID"

func goodUseOfValue(ctx context.Context) {
	// attach a small, immutable, request-scoped value
	ctx = context.WithValue(ctx, ctxKeyRequestID1, "req-555")
	// use ctx in logging, tracing, etc.
	if v, ok := ctx.Value(ctxKeyRequestID1).(string); ok {
		fmt.Println("requestID from ctx:", v)
	}
}

/*
------------------------------------------------------------
4) DON'T: use context.Background() inside handlers
------------------------------------------------------------

BAD:

	func handler(w http.ResponseWriter, r *http.Request) {
	    ctx := context.Background() // ❌ ignore r.Context()
	    doWork(ctx)
	}

Why bad?

- You lose client cancellation + deadlines from the incoming request.
- Your downstream calls will keep running even if the client is gone.

GOOD:

	func handler(w http.ResponseWriter, r *http.Request) {
	    ctx := r.Context()
	    doWork(ctx)
	}

We don't define a full HTTP server here because we did it in the other file,
but the pattern is important.
*/

/*
------------------------------------------------------------
5) DO: always call cancel() when using WithCancel/WithTimeout
------------------------------------------------------------

Even if you don't explicitly "cancel" by logic, you should defer cancel()
to release associated resources (timers, etc.).
*/

func demoAlwaysCancel() {
	parent := context.Background()

	// BAD:
	// ctx, cancel := context.WithTimeout(parent, time.Second)
	// use ctx...
	// (forget to call cancel) ❌

	// GOOD:
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel() // ✅ Release resources when this function returns.

	_ = ctx // use ctx in real code
}

/*
------------------------------------------------------------
6) DON'T: pass nil context
------------------------------------------------------------

Some APIs accept context.Context; never pass nil.

Instead, if you truly have "no context", use context.Background()
or context.TODO().

- Background: root for top-level (main, init, tests).
- TODO: when you know you *should* add context but haven't yet.

We show a small example for clarity.
*/

func doSomething(ctx context.Context) {
	if ctx == nil {
		panic("nil context passed!") // simulate bad situation
	}
	// Real code would check ctx.Done() etc.
}

func demoNoNilContext() {
	// BAD: doSomething(nil) ❌

	// GOOD:
	ctx := context.Background()
	doSomething(ctx)
}
