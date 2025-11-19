package modules 

import (
    "fmt"
    "log"
    "net/http"
    "time"
)

// ===============================================================
// 1. SAFE GOROUTINE WRAPPER
//    • prevents goroutine panic from crashing the program
//    • logs the panic
//    • continues execution
// ===============================================================
func SafeGo(fn func()) {
    go func() {
        defer func() {
            if r := recover(); r != nil {
                log.Println("[SafeGo] Recovered from goroutine panic:", r)
            }
        }()
        fn()
    }()
}

// ===============================================================
// 2. CONVERT PANIC → ERROR (server-side logic)
//    • useful when calling risky code but want an error instead
// ===============================================================
func Try(fn func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic caught: %v", r)
        }
    }()
    fn()
    return nil
}

// Some risky function that panics
func riskyBusiness() {
    panic("database corrupted!")
}

// ===============================================================
// 3. BACKGROUND WORKER PROTECTION
//    • for scheduled tasks, queue workers, cron jobs
//    • prevents one crash from killing the entire worker system
// ===============================================================
func startWorker() {
    go func() {
        defer func() {
            if r := recover(); r != nil {
                log.Println("[Worker] Panic recovered:", r)
            }
        }()
        runWorkerTask()
    }()
}

// Simulated background worker logic
func runWorkerTask() {
    for {
        fmt.Println("[Worker] running...")
        panic("worker failed!") // simulate failure
    }
}

// ===============================================================
// 4. HTTP RECOVERY MIDDLEWARE
//    • stops panic from crashing the entire HTTP server
//    • logs detailed error
//    • sends 500 status to user
// ===============================================================
func RecoverMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        defer func() {
            if rcv := recover(); rcv != nil {
                log.Println("[HTTP Recover] Panic:", rcv)

                w.WriteHeader(500)
                w.Write([]byte("Internal Server Error"))
            }
        }()

        next.ServeHTTP(w, r)
    })
}

// Example handler that panics
func badHandler(w http.ResponseWriter, r *http.Request) {
    panic("boom!")
}

// ===============================================================
// 5. ENSURING CLEANUP ON FAILURE
//    • even if panic happens, files/sockets/connections cleaned
//    • perfect for resource-sensitive systems
// ===============================================================
func CleanupOnFailure() {
    fmt.Println("[Cleanup] starting dangerous section")

    defer func() {
        fmt.Println("[Cleanup] running cleanup regardless of panic")
        if r := recover(); r != nil {
            fmt.Println("[Cleanup] Recovered panic:", r)
        }
    }()

    // any resource
    fmt.Println("[Cleanup] allocating resource...")
    // simulate panic
    panic("something exploded!")
}

// ===============================================================
// MAIN – RUN EVERYTHING
// ===============================================================
func main() {

    // -----------------------------------------------------------
    // Example 1: Controlled panic inside goroutine
    // -----------------------------------------------------------
    SafeGo(func() {
        panic("goroutine crashed!")
    })

    // -----------------------------------------------------------
    // Example 2: Transform panic → error
    // -----------------------------------------------------------
    if err := Try(riskyBusiness); err != nil {
        fmt.Println("[Try] Error returned instead of crash:", err)
    }

    // -----------------------------------------------------------
    // Example 3: Start protected background worker
    // -----------------------------------------------------------
    startWorker()

    // -----------------------------------------------------------
    // Example 4: HTTP server with safe recover middleware
    // -----------------------------------------------------------
    mux := http.NewServeMux()
    mux.HandleFunc("/crash", badHandler)

    server := &http.Server{
        Addr:    ":8080",
        Handler: RecoverMiddleware(mux),
    }

    go func() {
        fmt.Println("[HTTP] Server running on http://localhost:8080")
        server.ListenAndServe()
    }()

    // -----------------------------------------------------------
    // Example 5: Cleanup with recover pattern
    // -----------------------------------------------------------
    CleanupOnFailure()

    // Keep main alive to see goroutines + HTTP
    time.Sleep(3 * time.Second)
}
