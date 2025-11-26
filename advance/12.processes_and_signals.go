// File: processes_and_signals_demo.go
package advance

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

/*
	============================================================
	    EXECUTING OS PROCESSES & HANDLING SIGNALS IN GO
	============================================================

	We cover:

	1) Running a basic command with exec.Command
	2) Capturing stdout/stderr (output as string)
	3) Streaming command output line-by-line (real-time logs)
	4) Running a command with timeout using context
	5) Handling OS signals (SIGINT/SIGTERM) for graceful shutdown

	NOTE:
	- Commands used here assume a POSIX-like shell (Linux/macOS):
	    e.g. "echo", "sleep", "sh", "-c", "..."
	  On Windows you might need to adjust commands (e.g. "cmd /C ...").
*/

func SignalPorcessesGolang() {
	fmt.Println("=== 1) Basic exec: run command and capture output ===")
	demoBasicExec()
	fmt.Println()

	fmt.Println("=== 2) Capture stdout & stderr separately ===")
	demoCaptureStdoutStderr()
	fmt.Println()

	fmt.Println("=== 3) Streaming output line-by-line ===")
	demoStreamingOutput()
	fmt.Println()

	fmt.Println("=== 4) Command with timeout via context ===")
	demoCommandWithTimeout()
	fmt.Println()

	fmt.Println("=== 5) Handling OS signals (Ctrl+C / SIGTERM) ===")
	fmt.Println("    NOTE: this demo waits ~10s. Press Ctrl+C to trigger signal handling.")
	demoSignalHandling()
}

/*
------------------------------------------------------------
1) BASIC EXEC: exec.Command + CombinedOutput
------------------------------------------------------------

We run an external command:

    echo "hello from child"

and capture its combined stdout + stderr as a single []byte.

Pattern:

    cmd := exec.Command("echo", "hello")
    out, err := cmd.CombinedOutput()

- out: what the process printed
- err: Go error (not stderr of process)
*/

func demoBasicExec() {
	// Command: echo "hello from child"
	cmd := exec.Command("echo", "hello from child process")

	// CombinedOutput runs the command and returns stdout+stderr in one slice.
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("[demoBasicExec] ERROR running command:", err)
		return
	}

	fmt.Printf("[demoBasicExec] output: %q\n", string(out))
}

/*
------------------------------------------------------------
2) CAPTURE STDOUT & STDERR SEPARATELY
------------------------------------------------------------

Sometimes we want to keep stdout and stderr separate.

Pattern:

    cmd := exec.Command(...)
    stdout, _ := cmd.StdoutPipe()
    stderr, _ := cmd.StderrPipe()
    cmd.Start()
    read from stdout, stderr...
    cmd.Wait()

Here we just read both fully into memory for demo.
*/

func demoCaptureStdoutStderr() {
	// Example: a shell command that prints to stdout and stderr
	// We use "sh -c" to get shell behavior:
	//   echo "OUT"; echo "ERR" 1>&2
	cmd := exec.Command("sh", "-c", `echo "OUT: hello"; echo "ERR: oops" 1>&2`)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Println("[demoCaptureStdoutStderr] error getting stdout pipe:", err)
		return
	}

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		fmt.Println("[demoCaptureStdoutStderr] error getting stderr pipe:", err)
		return
	}

	if err := cmd.Start(); err != nil {
		fmt.Println("[demoCaptureStdoutStderr] error starting command:", err)
		return
	}

	stdoutBytes, _ := ioReadAllSafe(stdoutPipe)
	stderrBytes, _ := ioReadAllSafe(stderrPipe)

	if err := cmd.Wait(); err != nil {
		fmt.Println("[demoCaptureStdoutStderr] command returned error:", err)
	}

	fmt.Printf("[demoCaptureStdoutStderr] STDOUT: %q\n", string(stdoutBytes))
	fmt.Printf("[demoCaptureStdoutStderr] STDERR: %q\n", string(stderrBytes))
}

// Small helper that ignores close errors for simplicity
func ioReadAllSafe(r *os.File) ([]byte, error) {
	buf := make([]byte, 0, 1024)
	tmp := make([]byte, 256)
	for {
		n, err := r.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		if err != nil {
			// include EOF or other errors; for demo this is enough
			return buf, nil
		}
	}
}

/*
------------------------------------------------------------
3) STREAMING OUTPUT LINE-BY-LINE (REAL-TIME LOGS)
------------------------------------------------------------

Instead of waiting for the command to finish, we can stream its output
incrementally — useful for long-running processes (servers, compilers).

Pattern:

    stdoutPipe, _ := cmd.StdoutPipe()
    cmd.Start()
    scanner := bufio.NewScanner(stdoutPipe)
    for scanner.Scan() {
        line := scanner.Text()
        ...
    }
    cmd.Wait()

We run a command that prints multiple lines with delays, like:

    for i in `seq 1 5`; do
        echo "line $i"
        sleep 0.3
    done
*/

func demoStreamingOutput() {
	// Shell script: print 5 lines with delay
	script := `
for i in 1 2 3 4 5; do
  echo "line $i from child"
  sleep 0.2
done
`
	cmd := exec.Command("sh", "-c", script)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Println("[demoStreamingOutput] error getting stdout pipe:", err)
		return
	}

	if err := cmd.Start(); err != nil {
		fmt.Println("[demoStreamingOutput] error starting command:", err)
		return
	}

	scanner := bufio.NewScanner(stdoutPipe)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println("[demoStreamingOutput] got line:", line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("[demoStreamingOutput] scanner error:", err)
	}

	if err := cmd.Wait(); err != nil {
		fmt.Println("[demoStreamingOutput] command error:", err)
	}
}

/*
------------------------------------------------------------
4) COMMAND WITH TIMEOUT VIA CONTEXT
------------------------------------------------------------

We can kill a child process if it runs too long using:

    ctx, cancel := context.WithTimeout(context.Background(), d)
    defer cancel()
    cmd := exec.CommandContext(ctx, "sleep", "10")

exec.CommandContext does:

- Start the process
- If ctx is canceled:
    * sends SIGKILL (on Unix) to the process

We detect timeout via ctx.Err() or cmd.Wait() error.
*/

func demoCommandWithTimeout() {
	// Command that tries to sleep 5 seconds
	cmdDuration := 5 * time.Second

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sleep", fmt.Sprintf("%d", int(cmdDuration.Seconds())))

	start := time.Now()
	fmt.Println("[demoCommandWithTimeout] starting 'sleep 5' with 1s timeout")

	err := cmd.Run()
	elapsed := time.Since(start)

	fmt.Printf("[demoCommandWithTimeout] finished in %v\n", elapsed)

	if err != nil {
		fmt.Println("[demoCommandWithTimeout] cmd.Run error:", err)
		if ctx.Err() == context.DeadlineExceeded {
			fmt.Println("[demoCommandWithTimeout] context deadline exceeded (timeout)")
		}
	} else {
		fmt.Println("[demoCommandWithTimeout] command completed without timeout")
	}
}

/*
------------------------------------------------------------
5) HANDLING OS SIGNALS (SIGINT/SIGTERM)
------------------------------------------------------------

We want to:

- Catch Ctrl+C (SIGINT) or SIGTERM.
- Perform cleanup (stop background work, close resources).
- Exit gracefully.

Pattern:

    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

    select {
    case s := <-sigCh:
        // got signal
    }

We combine this with a "background worker" that runs until canceled.
*/

func demoSignalHandling() {
	// Channel to receive OS signals
	sigCh := make(chan os.Signal, 1)

	// Notify on Interrupt (Ctrl+C) and SIGTERM
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh) // stop delivering signals when demo ends

	// A "done" channel to tell background goroutine to stop
	done := make(chan struct{})

	// Background worker simulating some long-running work
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				fmt.Println("[worker] still working...")
			case <-done:
				fmt.Println("[worker] received done, cleaning up and exiting")
				return
			}
		}
	}()

	fmt.Println("[demoSignalHandling] running. Press Ctrl+C to trigger signal.")
	fmt.Println("  (Or wait ~10 seconds and it will exit automatically.)")

	// We also add a fallback timeout so the demo exits on its own.
	timeout := time.After(10 * time.Second)

	select {
	case s := <-sigCh:
		fmt.Println("[demoSignalHandling] received signal:", s)
	case <-timeout:
		fmt.Println("[demoSignalHandling] timeout reached, no signal received")
	}

	// Tell worker to stop and wait a bit for cleanup.
	close(done)
	time.Sleep(500 * time.Millisecond)
	fmt.Println("[demoSignalHandling] demo finished")
}
