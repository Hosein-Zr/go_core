package modules

import (
	"bufio"
	"fmt"
	"os"
)

func ReadBuffer() {

	// ------------------------------------------------------------
	// OPEN FILE FOR READING
	// ------------------------------------------------------------
	// Use case:
	// Opening files, logs, config files, parsing text, reading protocol data, etc.
	f, err := os.Open("sample.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// Create a buffered reader.
	// Use case:
	// Makes file reading MUCH faster (reads in 4KB chunks instead of byte-by-byte).
	reader := bufio.NewReader(f)

	// ------------------------------------------------------------
	// 1) READ A SINGLE BYTE
	// ------------------------------------------------------------
	// Use case:
	// - Implementing low-level parsers
	// - Reading binary protocols (Redis RESP, HTTP headers)
	// - Tokenizers where you analyze input byte-by-byte
	b, err := reader.ReadByte()
	if err == nil {
		fmt.Println("ReadByte:", string(b))
	}

	// ------------------------------------------------------------
	// 2) UNREAD THE LAST BYTE (put it back)
	// ------------------------------------------------------------
	// Use case:
	// - Lookahead in parsing (you read a byte, then decide you shouldn’t consume it)
	// - Example: JSON parser checks if next char is '{' or '['
	//
	// UnreadByte puts the byte back so the next ReadByte sees it again.
	reader.UnreadByte()

	// ------------------------------------------------------------
	// PEEK (look ahead without consuming)
	// ------------------------------------------------------------
	// Use case:
	// - Check next characters without moving the reader forward
	// - Useful in writing lexers, tokenizers, custom network protocols
	peeked, _ := reader.Peek(5)
	fmt.Println("Peek (next 5 bytes, not consumed):", string(peeked))

	// ------------------------------------------------------------
	//* 3) READ WITH A CUSTOM BUFFER (chunk reading)
	// ------------------------------------------------------------
	// Use case:
	// - Reading binary files (images, videos, PDFs)
	// - Improving performance by reading fixed-size blocks
	// - File copy tools, streaming downloads
	buf := make([]byte, 8) // read 8 bytes chunks
	n, _ := reader.Read(buf)
	fmt.Println("Read(buf):", string(buf[:n]))

	// ------------------------------------------------------------
	//* 4) READ UNTIL NEWLINE USING ReadString
	// ------------------------------------------------------------
	// Use case:
	// - Reading logs line-by-line
	// - Reading config files
	// - Simple text parsing
	// - Chat servers where messages end with newline
	line, _ := reader.ReadString('\n')
	fmt.Println("ReadString until newline:", line)

	// ------------------------------------------------------------
	//* 5) READ UNTIL NEWLINE USING ReadBytes
	// ------------------------------------------------------------
	// Use case:
	// - Same as ReadString, but when you want raw bytes instead of string
	// - Good for binary-safe operations
	by, _ := reader.ReadBytes('\n')
	fmt.Println("ReadBytes until newline:", string(by))

	// ------------------------------------------------------------
	//* 6) ReadSlice (advanced)
	// ------------------------------------------------------------
	// Use case:
	// - High-performance text parsing
	// - Parsing protocols like HTTP/SMTP where you only need slices
	// - Avoids allocations (VERY fast)
	//
	// WARNING:
	// Returned slice is tied to the internal buffer and becomes invalid
	// after the next read.
	part, _ := reader.ReadSlice(' ')
	fmt.Println("ReadSlice until space:", string(part))

	// ------------------------------------------------------------
	//* 7) Loop reading until EOF (normal pattern)
	// ------------------------------------------------------------
	// Use case:
	// - Most common pattern for reading entire files
	// - Used in log processors, data loaders, importers
	// - Works smoothly because bufio.Reader handles buffering efficiently
	fmt.Println("---- Full file read line-by-line ----")

	// Reset file pointer to beginning
	f.Seek(0, 0)
	reader = bufio.NewReader(f)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			// EOF reached → stop reading
			break
		}
		fmt.Print("Line:", line)
	}
}
