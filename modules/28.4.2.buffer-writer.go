package modules

import (
	"bufio"
	"fmt"
	"os"
)

func BufferWriter() {

	// ------------------------------------------------------------
	// CREATE FILE FOR WRITING
	// ------------------------------------------------------------
	// Use case:
	// - Generating reports
	// - Writing logs
	// - Saving output (CSV, JSON, text)
	// - Screenshot of any “write-to-file” feature of an application
	f, err := os.Create("out.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close() // Always close the underlying resource (file descriptor)

	// Create a buffered writer
	// Use case:
	// - Provides a RAM buffer to reduce system calls
	// - Writing many small chunks becomes extremely fast
	// - Best practice for high-performance file writing
	writer := bufio.NewWriter(f)

	// ------------------------------------------------------------
	// 1) WRITE STRING
	// ------------------------------------------------------------
	// Use case:
	// - Writing logs
	// - JSON/CSV/text serialization
	// - Generating template-based files (HTML, Markdown, etc.)
	writer.WriteString("Hello from bufio.Writer!\n")

	// ------------------------------------------------------------
	// 2) WRITE BYTE
	// ------------------------------------------------------------
	// Use case:
	// - Writing single characters
	// - Building text character-by-character (e.g., custom formatters)
	// - Fastest way to write individual bytes
	writer.WriteByte('G')
	writer.WriteByte('o')
	writer.WriteByte('\n')

	// ------------------------------------------------------------
	// 3) WRITE BYTE SLICE
	// ------------------------------------------------------------
	// Use case:
	// - Writing binary data (images, PDFs, audio chunks)
	// - Efficient block writing
	// - When you already have []byte from another process
	data := []byte("This is written using Write()\n")
	writer.Write(data)

	// ------------------------------------------------------------
	// 4) BUFFER INFORMATION
	// ------------------------------------------------------------
	// Use case:
	// - Monitoring performance
	// - Debugging how much data is waiting in buffer
	// - Understanding how much space remains before Go auto-flushes
	fmt.Println("Buffered():", writer.Buffered())   // bytes currently sitting in memory buffer
	fmt.Println("Available():", writer.Available()) // how much space left in buffer

	// ------------------------------------------------------------
	// 5) MANUAL FLUSH (required!)
	// ------------------------------------------------------------
	// Use case:
	// - Ensuring all buffered data is actually written to disk
	// - MUST be done before closing file
	// - Critical for log writers, server responses, and streaming systems
	//
	// Without Flush:
	// - Data might remain only in RAM and NOT reach the file
	err = writer.Flush()
	if err != nil {
		panic(err)
	}

	// ------------------------------------------------------------
	// 6) Reset the writer to a new output (advanced usage)
	// ------------------------------------------------------------
	// Use case:
	// - Reusing the same bufio.Writer for another file or network connection
	// - Implementing file rotation (new log file each day)
	// - Writing to different outputs without creating new writers each time
	newFile, _ := os.Create("out2.txt")
	writer.Reset(newFile)

	writer.WriteString("This goes to out2.txt\n")
	writer.Flush()
	newFile.Close()

	fmt.Println("Writing completed!")
}
