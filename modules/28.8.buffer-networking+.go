package modules

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// 🧠 Why Buffering Is Extremely Important in TCP
// Using net.Conn directly is dangerous because:
// ❌ 1. conn.Write() does not guarantee the whole message is sent
// TCP sends chunks, not messages.
// ❌ 2. conn.Read() may return partial data
// You may get half a command, or a command combined with the next one.
// ❌ 3. Slow clients make writes block
// But bufio.Writer uses a RAM buffer → safe and fast.
// ✔ Buffer solves these problems:
// Reads are line-based and guaranteed to return a full token
// Writes collect data and flush once → fewer syscalls
// Less overhead for long-lived connections
// Much easier protocol handling

// ✔ When You SHOULD Use Buffering With TCP
// 1. Chat servers
// Constant read & write → buffered is perfect.
// 2. Custom protocols
// Redis RESP, SMTP, POP3, SMTP all use this style.
// 3. Microservices sending JSON/text
// Buffered writes reduce latency spikes.
// 4. Logging system over TCP
// Streaming logs over network is far smoother with bufio.
// 5. Message brokers
// Pub/sub protocols heavily rely on buffered I/O.

// ❌ When NOT to Use Buffering
// 1. Pure binary protocols (fixed packet size)
// Use io.ReadFull or manual struct decoding.
// 2. High-performance streaming of huge binary files
// io.Copy(conn, file) internally handles buffering better.
// 3. If your protocol is NOT line or delimiter based
// Scanner/Reader might not be appropriate.



// Topic 4: Network Buffering With TCP
//
// bufio.Reader + bufio.Writer is CRITICAL in backend development.
// This example shows:
//
//   ✔ How buffering makes network I/O faster and safer
//   ✔ How to read requests line-by-line
//   ✔ How to write responses efficiently
//   ✔ How to handle slow clients / slow networks
//   ✔ How to stream data
//
// Use cases:
//
//   ✔ Chat servers
//   ✔ Custom microservice protocols
//   ✔ Redis-like servers
//   ✔ Text-based TCP protocols (SMTP, POP3, IRC)
//   ✔ Buffered data streaming
//
// DO NOT use net.Conn directly for line-based protocols — always wrap with bufio.

func BufferNetworking() {

	// ------------------------------------------------------------
	// START SERVER
	// ------------------------------------------------------------
	go startServer()

	time.Sleep(time.Second) // wait for server to start

	// ------------------------------------------------------------
	// START CLIENT
	// ------------------------------------------------------------
	startClient()
}

// ============================================================================
// SERVER IMPLEMENTATION
// ============================================================================

func startServer() {
	// Listen on port 9000
	ln, err := net.Listen("tcp", ":9000")
	if err != nil {
		panic(err)
	}
	fmt.Println("[Server] Listening on :9000")

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		fmt.Println("[Server] New connection")

		// Handle client in a goroutine
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	// Wrap connection in buffered reader + writer
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		// Read client command line-by-line
		// Use case: Redis-style commands, chat messages, custom protocol
		msg, err := reader.ReadString('\n')
		if err == io.EOF {
			fmt.Println("[Server] Client disconnected")
			return
		}
		if err != nil {
			fmt.Println("[Server] Read error:", err)
			return
		}

		fmt.Println("[Server] Received:", strings.TrimSpace(msg))

		response := "OK: " + msg

		// Simulate slow network / delayed response
		time.Sleep(200 * time.Millisecond)

		// Buffered writing
		// Use case: fast & safe writes over unstable networks
		writer.WriteString(response)

		// MUST flush in network code
		writer.Flush()
	}
}

// ============================================================================
// CLIENT IMPLEMENTATION
// ============================================================================

func startClient() {
	// Connect to server
	conn, err := net.Dial("tcp", "localhost:9000")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println("[Client] Connected to server")

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	// Messages to send
	messages := []string{
		"PING\n",
		"HELLO\n",
		"TIME\n",
	}

	for _, msg := range messages {
		fmt.Println("[Client] Sending:", strings.TrimSpace(msg))

		// Write to server
		writer.WriteString(msg)
		writer.Flush() // ALWAYS flush

		// Read server response
		resp, _ := reader.ReadString('\n')
		fmt.Println("[Client] Server:", strings.TrimSpace(resp))

		time.Sleep(300 * time.Millisecond)
	}
}
