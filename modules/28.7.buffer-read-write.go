package modules

// import (
// 	"bufio"
// 	"fmt"
// 	"net"
// 	"os"
// )

// // ✔ 1. TCP Servers / Clients
// // Every custom network protocol uses this pattern:
// // ✔ 2. Request/Response Text Protocols
// // ✔ 3. Chat Servers
// // Chat servers read messages and write responses over the same connection
// // ✔ 4. Custom Pipelines
// // Where data flows both in and out.
// // ✔ 5. When implementing a Redis-like server
// // Redis protocol RESP uses line-based commands → perfect for ReadWriter.


// // ❌ When You Should NOT Use ReadWriter
// // ❌ 1. Simple file operations
// // Use bufio.Reader or bufio.Writer individually.
// // ❌ 2. HTTP servers
// // net/http already adds buffering.
// // ❌ 3. Pure binary protocols
// // Use bufio.Reader.Read() + Write().
// // ❌ 4. When you only read OR only write
// // No need to combine them.


// // Topic 3: bufio.ReadWriter
// //
// // A ReadWriter combines:
// //   - bufio.Reader (for fast reading)
// //   - bufio.Writer (for fast writing)
// //
// // Use cases:
// //   ✔ TCP protocols (SMTP, POP3, Redis, IRC)
// //   ✔ Chat servers & messaging servers
// //   ✔ Request/Response systems
// //   ✔ Custom microservices protocols
// //   ✔ Full-duplex connections where you must read & write
// //
// // WARNING:
// //   ✘ Not needed for simple file reading/writing
// //   ✘ Not useful when you only read or only write
// //   ✘ Not needed in HTTP handlers (net/http already buffers)


// func BuffreReadWrite() {

// 	// ------------------------------------------------------------
// 	// 1) READWRITER WITH A FILE (simple example)
// 	// ------------------------------------------------------------
// 	fmt.Println("=== 1) ReadWriter with file ===")

// 	file, err := os.Create("rw_output.txt")
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer file.Close()

// 	rw := bufio.NewReadWriter(
// 		bufio.NewReader(file), // reader
// 		bufio.NewWriter(file), // writer
// 	)

// 	// Write using writer part
// 	rw.WriteString("Hello from ReadWriter!\n")

// 	// Must flush or data stays in memory
// 	rw.Flush()

// 	// ------------------------------------------------------------
// 	// 2) SIMPLE IN-MEMORY READ/WRITE USING PIPE
// 	// ------------------------------------------------------------
// 	// Useful for testing or processing pipelines
// 	fmt.Println("\n=== 2) ReadWriter with in-memory buffer ===")

// 	buffer := []byte{}
// 	memReader := bufio.NewReader(bytes.NewBuffer(buffer))
// 	memWriter := bufio.NewWriter(bytes.NewBuffer(buffer))

// 	rw2 := bufio.NewReadWriter(memReader, memWriter)

// 	rw2.WriteString("Message A\n")
// 	rw2.WriteString("Message B\n")
// 	rw2.Flush()

// 	// NOTE: memWriter wrote into its own buffer, not memReader,
// 	// so this example is illustrative but uses two separate buffers.

// 	fmt.Println("In-memory writing completed.")


// 	// ------------------------------------------------------------
// 	// 3) USING READWRITER IN A TCP CONNECTION
// 	// ------------------------------------------------------------
// 	// This is its MAIN real-world use-case.
// 	//
// 	// Every network protocol basically does:
// 	//   - read a command
// 	//   - write a response
// 	//
// 	// bufio.ReadWriter is PERFECT for this.
// 	// ------------------------------------------------------------
// 	fmt.Println("\n=== 3) Simulated TCP example ===")

// 	// Create an in-memory full duplex connection
// 	// (just for demo; in real world you'd use net.Listen)
// 	client, server := net.Pipe()

// 	// SERVER SIDE
// 	go func() {
// 		rw := bufio.NewReadWriter(
// 			bufio.NewReader(server),
// 			bufio.NewWriter(server),
// 		)

// 		// Read client command
// 		cmd, _ := rw.ReadString('\n')
// 		fmt.Println("[Server] Received:", cmd)

// 		// Write response
// 		rw.WriteString("OK: " + cmd)
// 		rw.Flush()
// 		server.Close()
// 	}()

// 	// CLIENT SIDE
// 	clientRW := bufio.NewReadWriter(
// 		bufio.NewReader(client),
// 		bufio.NewWriter(client),
// 	)

// 	// Send command
// 	clientRW.WriteString("PING\n")
// 	clientRW.Flush()

// 	// Read response
// 	resp, _ := clientRW.ReadString('\n')
// 	fmt.Println("[Client] Server replied:", resp)

// 	client.Close()


// 	// ------------------------------------------------------------
// 	// 4) ADVANCED: Resetting ReadWriter
// 	// ------------------------------------------------------------
// 	fmt.Println("\n=== 4) Resetting Reader/Writer ===")

// 	// You can replace both sides, same as bufio.Writer.Reset
// 	newReader := bufio.NewReader(bytes.NewBufferString("NEW INPUT"))
// 	newWriter := bufio.NewWriter(os.Stdout)

// 	rw.Reset(newReader, newWriter)

// 	// Reading from new reader
// 	txt, _ := rw.ReadString('\n')
// 	fmt.Println("Reset RW Reader gives:", txt)

// 	// Writing to new writer (stdout)
// 	rw.WriteString("This prints to stdout via Reset()\n")
// 	rw.Flush()


// 	// ------------------------------------------------------------
// 	// END
// 	// ------------------------------------------------------------
// 	fmt.Println("\nReadWriter example completed.")
// }


func Gogog()  {
	
}