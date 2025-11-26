// File: context_http_demo.go
package advance

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

/*
	============================================================
	       CONTEXT + HTTP SERVER / CLIENT PATTERNS
	============================================================

	This file shows three very common, practical patterns:

	1) HTTP handler that respects client cancellation
	   - Uses r.Context() and select { case <-ctx.Done(): ... }

	2) HTTP handler that calls a downstream HTTP service
	   - Uses http.NewRequestWithContext to propagate the same ctx

	3) Graceful HTTP server shutdown with context
	   - Listens for OS signals (Ctrl+C, SIGTERM)
	   - Uses server.Shutdown(ctx) with timeout

	NOTE:
	- Run this file, then in another terminal:
	    curl localhost:8080/work
	    curl localhost:8080/work?slow=1
	    curl localhost:8080/proxy
*/

func ContextHttpGolang() {
	if err := runServerWithGracefulShutdown(); err != nil {
		log.Fatal(err)
	}
}

// runServerWithGracefulShutdown starts an HTTP server and shuts it down
// gracefully when you press Ctrl+C.
func runServerWithGracefulShutdown() error {
	mux := http.NewServeMux()

	// Handler that simulates long work but cancels if client disconnects
	mux.HandleFunc("/work", slowWorkHandler)

	// Handler that calls another HTTP service using the same context
	mux.HandleFunc("/proxy", proxyHandler)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("HTTP server starting on :8080")

	// Start server in a separate goroutine.
	go func() {
		// ListenAndServe blocks until the server is shut down or errors.
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe error: %v", err)
		}
	}()

	// Channel to receive OS signals (Ctrl+C, SIGTERM)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Block here until we receive a signal
	<-stop
	log.Println("Signal received, shutting down server...")

	// Create a context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Shutdown stops accepting new connections and waits for in-flight
	// requests to finish or timeout.
	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	log.Println("Server shut down gracefully")
	return nil
}

/*
------------------------------------------------------------
1) Handler that respects client cancellation
------------------------------------------------------------

/work?slow=1   => simulates a slower operation
/work          => slightly faster one

If the client aborts (cancels curl, browser closes tab, load balancer cuts),
ctx.Done() will be closed and ctx.Err() will be non-nil.
*/
func slowWorkHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log.Println("[/work] handler started")
	defer log.Println("[/work] handler finished")

	// Simulated work duration based on query param
	workDuration := 3 * time.Second
	if r.URL.Query().Get("slow") == "1" {
		workDuration = 6 * time.Second
	}

	select {
	case <-time.After(workDuration):
		// Work completed before cancellation
		fmt.Fprintf(w, "work finished in %v\n", workDuration)
	case <-ctx.Done():
		// The client canceled or the server is shutting down
		log.Println("[/work] context canceled:", ctx.Err())
		// We can return a 499/408/504-style error; 499 is Nginx-specific
		http.Error(w, "request canceled by client or server", http.StatusRequestTimeout)
	}
}

/*
------------------------------------------------------------
2) Handler that calls a downstream HTTP service with context
------------------------------------------------------------

Realistic pattern:

- A request comes in with ctx = r.Context()
- We call another service (microservice, external API) with the same ctx
- If the client cancels, both our handler and the downstream call are canceled

Here we use httpbin.org as a simple example.
Change the URL to your own upstream service when using in real code.
*/
func proxyHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log.Println("[/proxy] handler started")
	defer log.Println("[/proxy] handler finished")

	// We'll call httpbin.org/delay/3 which sleeps for 3 seconds
	// before sending a response.
	upstreamURL := "https://httpbin.org/delay/3"

	// Always create the request with the same context
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, upstreamURL, nil)
	if err != nil {
		http.Error(w, "failed to construct upstream request", http.StatusInternalServerError)
		return
	}

	client := &http.Client{
		// Optional: client-level timeout (safety net)
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		// This error could be due to context cancellation
		log.Println("[/proxy] upstream request error:", err)
		http.Error(w, "upstream error: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// For demo, just forward status code and a simple message.
	// In real code you might copy headers/body.
	w.WriteHeader(resp.StatusCode)
	fmt.Fprintf(w, "upstream status: %s\n", resp.Status)
}

/*
------------------------------------------------------------
3) Example of HTTP client with context (as a library function)
------------------------------------------------------------

This function shows how you would use context on the CLIENT side.

You can call it from another main() or test program:
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    if err := doGetWithContext(ctx, "https://httpbin.org/delay/3"); err != nil {
        log.Println("request failed:", err)
    }
*/
func doGetWithContext(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		// If ctx deadline exceeded or canceled, you'll get a wrapped error
		// and ctx.Err() will tell you why.
		return fmt.Errorf("do request: %w (ctxErr=%v)", err, ctx.Err())
	}
	defer resp.Body.Close()

	log.Println("client got response with status:", resp.Status)
	return nil
}
