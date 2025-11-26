package modules

//
// exit_demo.go
//
// This file demonstrates:
//
//   - How os.Exit works
//   - Exit codes
//   - os.Exit vs return vs panic
//   - The fact that os.Exit DOES NOT run defer
//   - When to use os.Exit (CLI tools)
//   - When NOT to use it (servers, goroutines)
//   - Graceful vs non-graceful shutdown
//
// --------------------------------------------------------------

import (
	"fmt"
	"log"
	"os"
	"time"
)

func ExitGolang() {
	fmt.Println("=== Exit Demo Start ===")

	// ----------------------------------------------------------
	// 1) Demonstrate defer NOT running with os.Exit
	// ----------------------------------------------------------
	defer fmt.Println("[defer #1] This will NOT print if os.Exit is called")

	fmt.Println("#1 Calling function that triggers os.Exit...")
	// This will kill the entire program immediately.
	// Uncomment to see the behavior (defers won't run).
	// fatalExit()

	// ----------------------------------------------------------
	// 2) Demonstrate normal return (defer WILL run)
	// ----------------------------------------------------------
	fmt.Println("\n#2 Calling function that uses normal return...")
	normalReturn()

	// ----------------------------------------------------------
	// 3) Demonstrate panic behavior (defers DO run during panic unwind)
	// ----------------------------------------------------------
	fmt.Println("\n#3 Calling function that uses panic...")
	handlePanic()

	// ----------------------------------------------------------
	// 4) Demonstrate exit codes
	// ----------------------------------------------------------
	fmt.Println("\n#4 Exit codes example:")
	// Use this in CLI tools
	// os.Exit(2)

	// ----------------------------------------------------------
	// 5) os.Exit in goroutines (DANGEROUS!)
	// ----------------------------------------------------------
	fmt.Println("\n#5 os.Exit inside goroutine (commented out)")
	// go badGoroutine()

	// ----------------------------------------------------------
	// 6) Graceful shutdown example (server style)
	// ----------------------------------------------------------
	fmt.Println("\n#6 Graceful shutdown using return (not os.Exit)...")
	gracefulShutdown()

	fmt.Println("=== Exit Demo End ===")
}

//
// --------------------------------------------------------------
// 1) Fatal exit — immediate stop, no defer
// --------------------------------------------------------------
func fatalExit() {
	defer fmt.Println("[defer fatal] You will NOT see this")
	fmt.Println("Calling os.Exit(1) now — program will die immediately")
	os.Exit(1)
}

//
// --------------------------------------------------------------
// 2) Normal return — defer runs
// --------------------------------------------------------------
func normalReturn() {
	defer fmt.Println("[defer return] This WILL run")
	fmt.Println("Doing some work...")
	fmt.Println("Returning normally")
	return
}

//
// --------------------------------------------------------------
// 3) Panic — defers DO run when stack unwinds
// --------------------------------------------------------------
func handlePanic() {
	defer fmt.Println("[defer panic] This WILL run (panics run defers)")

	// Recover so program doesn't crash
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	fmt.Println("About to panic...")
	panic("something went wrong")
}

//
// --------------------------------------------------------------
// 4) Exit codes — common CLI practice
// --------------------------------------------------------------
func cliExitExample() {
	if true {
		fmt.Println("Fatal error, exiting with code 2")
		os.Exit(2)
	}
}

//
// --------------------------------------------------------------
// 5) os.Exit in goroutine (DANGEROUS)
// --------------------------------------------------------------
func badGoroutine() {
	fmt.Println("Inside goroutine... calling os.Exit (DO NOT DO THIS)")
	os.Exit(1) // kills entire process, not only goroutine!
}

//
// --------------------------------------------------------------
// 6) Graceful shutdown (recommended for servers)
// --------------------------------------------------------------
func gracefulShutdown() {
	defer fmt.Println("[defer graceful] Cleanup completed")

	fmt.Println("Simulating server work...")
	time.Sleep(200 * time.Millisecond)

	fmt.Println("Returning normally → defers WILL run (good for shutting down servers)")
	return
}

//
// --------------------------------------------------------------
// 7) log.Fatal demonstration (also uses os.Exit underneath)
// --------------------------------------------------------------
func logFatalExample() {
	log.Fatal("log.Fatal also calls os.Exit(1) and SKIPS all defers!")
}
