// io_course.go
//
// A self-contained "mini-course" on Go's io package.
//
// This file is NOT meant to be a small example.
// It is intentionally long, heavily commented, and structured as
// a teaching document you can scroll through, read, and run.
//
// WHAT YOU'LL SEE:
//
//   1. Why the io package exists and why it's important.
//   2. Core interfaces: io.Reader, io.Writer, io.Closer, combinations.
//   3. Concrete helpers: io.Copy, io.CopyN, io.CopyBuffer, io.ReadFull, etc.
//   4. Advanced helpers: io.MultiReader, io.MultiWriter, io.TeeReader, io.Pipe.
//   5. Working with buffers: bytes.Buffer, strings.Reader, bufio.
//   6. Implementing your own Reader/Writer types and composing them.
//   7. When to use io.*, and when NOT to (common pitfalls).
//
// The main() function calls a few demo functions; each demo is
// isolated, so you can comment/uncomment calls and play with them.

package advance

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func IOGolang() {
	fmt.Println("=== Go io package mini-course ===")

	// You can comment these out and run them one by one.
	if err := demoBasicReaderWriter(); err != nil {
		fmt.Println("demoBasicReaderWriter error:", err)
	}

	if err := demoCopyAndFriends(); err != nil {
		fmt.Println("demoCopyAndFriends error:", err)
	}

	if err := demoMultiReaderMultiWriter(); err != nil {
		fmt.Println("demoMultiReaderMultiWriter error:", err)
	}

	if err := demoTeeReader(); err != nil {
		fmt.Println("demoTeeReader error:", err)
	}

	if err := demoPipe(); err != nil {
		fmt.Println("demoPipe error:", err)
	}

	if err := demoLimitedAndSectionReader(); err != nil {
		fmt.Println("demoLimitedAndSectionReader error:", err)
	}

	if err := demoBytesBufferAndBufio(); err != nil {
		fmt.Println("demoBytesBufferAndBufio error:", err)
	}

	if err := demoCustomReaderWriterTypes(); err != nil {
		fmt.Println("demoCustomReaderWriterTypes error:", err)
	}

	if err := demoEOFAndShortReads(); err != nil {
		fmt.Println("demoEOFAndShortReads error:", err)
	}

	fmt.Println("=== End of demos ===")
}

// -----------------------------------------------------------------------------
// 1. WHY DOES THE io PACKAGE EXIST?
// -----------------------------------------------------------------------------

// High-level summary:
//
//   - io defines small, composable interfaces for input and output.
//   - The most important ones are:
//
//       type Reader interface { Read(p []byte) (n int, err error) }
//       type Writer interface { Write(p []byte) (n int, err error) }
//
//   - The idea: ANYTHING that can "produce bytes" implements Reader
//     (file, network connection, in-memory buffer, compressed stream, etc.).
//   - ANYTHING that can "consume bytes" implements Writer
//     (file, network connection, in-memory buffer, hash function, encoder, etc.).
//
//   - Because they are interfaces, you can connect components like LEGO:
//     Read from file -> gzip decoder -> JSON decoder -> your struct.
//     Or: generate data -> gzip encoder -> file, etc.
//
// The following demos show how to use these interfaces in practice.

// -----------------------------------------------------------------------------
// 2. BASIC READER/WRITER USAGE
// -----------------------------------------------------------------------------

// demoBasicReaderWriter demonstrates:
//   - io.Reader and io.Writer in action.
//   - Reading from a string, writing to a file.
//   - The general "loop" pattern of Read().
func demoBasicReaderWriter() error {
	fmt.Println("\n--- demoBasicReaderWriter ---")

	// strings.NewReader returns a value that implements io.Reader.
	// It "reads" from a string as if the string were an input stream.
	src := strings.NewReader("Hello from io.Reader!\nThis is a second line.\n")

	// Create a file to write into.
	// In a real program you would probably put this path in a variable.
	dstFile, err := os.Create("io_basic_demo.txt")
	if err != nil {
		return err
	}
	defer dstFile.Close() // Always close files to flush buffers and release OS resources.

	// The file implements io.Writer, so we can write to it directly.
	// Here we show the *manual* Read loop for educational purposes.
	buf := make([]byte, 8) // small buffer on purpose to see multiple reads.

	for {
		// Read up to len(buf) bytes into buf.
		n, readErr := src.Read(buf)

		// If n > 0, we have some bytes to write.
		if n > 0 {
			if _, writeErr := dstFile.Write(buf[:n]); writeErr != nil {
				return writeErr
			}
		}

		// When Read returns an error, we must check:
		//   - io.EOF: normal end of stream.
		//   - any other error: actual problem.
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				// Finished reading normally.
				break
			}
			return readErr // real problem
		}
	}

	fmt.Println("Wrote io_basic_demo.txt using manual Reader/Writer loop.")
	fmt.Println("   (Open the file to see the content.)")
	return nil
}

// -----------------------------------------------------------------------------
// 3. io.Copy, io.CopyN, io.CopyBuffer, io.ReadFull, io.ReadAtLeast, io.WriteString
// -----------------------------------------------------------------------------

// In practice, you rarely write the manual Read loop.
// You usually use io.Copy* helpers, which encapsulate that pattern.

// demoCopyAndFriends shows the most important helper functions.
func demoCopyAndFriends() error {
	fmt.Println("\n--- demoCopyAndFriends ---")

	// Input: a Reader from a string and another Reader from bytes.Buffer.
	r1 := strings.NewReader("First line from r1.\n")
	r2 := bytes.NewBufferString("Second line from r2.\n")

	// Destination: a bytes.Buffer (in-memory, but implements io.Writer).
	var dst bytes.Buffer

	// io.Copy(dst, src) copies until EOF, using an internal buffer.
	// It returns the number of bytes copied and the first error encountered.
	n1, err := io.Copy(&dst, r1)
	if err != nil {
		return err
	}
	fmt.Printf("io.Copy from r1 -> dst: %d bytes\n", n1)

	// Now copy only N bytes from r2.
	n2, err := io.CopyN(&dst, r2, 10) // copy exactly 10 bytes
	if err != nil && !errors.Is(err, io.EOF) {
		// CopyN returns EOF if src ends early; sometimes that's expected.
		return err
	}
	fmt.Printf("io.CopyN from r2 -> dst (10 bytes or until EOF): %d bytes\n", n2)

	// Write a string directly to Writer using io.WriteString.
	// It's a small helper, but slightly more efficient than []byte conversions.
	n3, err := io.WriteString(&dst, "\n[added with io.WriteString]\n")
	if err != nil {
		return err
	}
	fmt.Printf("io.WriteString -> dst: %d bytes\n", n3)

	fmt.Println("Final content of dst buffer:")
	fmt.Println(dst.String())

	// -----------------------------------------------------------------
	// io.CopyBuffer allows you to reuse a buffer you control.
	// Useful if you want to:
	//   - reuse the same []byte to reduce allocations, or
	//   - control the buffer size.
	// -----------------------------------------------------------------

	srcFile, err := os.Open("io_basic_demo.txt")
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create("io_copybuffer_demo.txt")
	if err != nil {
		return err
	}
	defer dstFile.Close()

	customBuf := make([]byte, 32) // choose your own buffer size
	n4, err := io.CopyBuffer(dstFile, srcFile, customBuf)
	if err != nil {
		return err
	}
	fmt.Printf("io.CopyBuffer from file -> file using 32-byte buffer: %d bytes\n", n4)

	// -----------------------------------------------------------------
	// io.ReadFull and io.ReadAtLeast:
	//   - They are for fixed-size protocols where you need *exactly*
	//     a certain number of bytes.
	// -----------------------------------------------------------------

	// Example: imagine a binary format with a 16-byte header.
	headerSrc := bytes.NewReader([]byte("0123456789ABCDEFREST..."))
	header := make([]byte, 16)

	// ReadFull reads len(buf) bytes or returns an error (often io.ErrUnexpectedEOF).
	if _, err := io.ReadFull(headerSrc, header); err != nil {
		return err
	}
	fmt.Printf("io.ReadFull header: %q\n", string(header))

	// ReadAtLeast ensures at least 'min' bytes, but can read up to len(buf).
	bodyBuf := make([]byte, 10)
	// Here we ask for at least 5 bytes, up to 10.
	if _, err := io.ReadAtLeast(headerSrc, bodyBuf, 5); err != nil {
		return err
	}
	fmt.Printf("io.ReadAtLeast body: %q\n", string(bodyBuf))

	return nil
}

// -----------------------------------------------------------------------------
// 4. io.MultiReader, io.MultiWriter
// -----------------------------------------------------------------------------

// io.MultiReader allows you to concatenate multiple Readers into one.
// io.MultiWriter duplicates writes to multiple Writers (similar to Unix "tee").
//
// These are extremely useful for building pipelines: logging, fan-out, etc.

func demoMultiReaderMultiWriter() error {
	fmt.Println("\n--- demoMultiReaderMultiWriter ---")

	// MULTIREADER ------------------------------------------------------
	r1 := strings.NewReader("Part 1\n")
	r2 := strings.NewReader("Part 2\n")
	r3 := strings.NewReader("Part 3\n")

	// multiR will read from r1 until EOF, then from r2, then r3.
	multiR := io.MultiReader(r1, r2, r3)

	all, err := io.ReadAll(multiR) // ReadAll: convenience to read everything into memory.
	if err != nil {
		return err
	}
	fmt.Printf("io.MultiReader result:\n%s", all)

	// MULTIWRITER ------------------------------------------------------
	var buf1, buf2 bytes.Buffer

	// multiW writes the same bytes into both buf1 and buf2.
	multiW := io.MultiWriter(&buf1, &buf2)

	fmt.Fprintln(multiW, "This line goes to two buffers.")

	fmt.Println("buf1:", strings.TrimSpace(buf1.String()))
	fmt.Println("buf2:", strings.TrimSpace(buf2.String()))

	// Use case example:
	//   - multiW could write to a log file + stdout at the same time.
	//   - Or, write to a network connection and a hash function simultaneously.

	return nil
}

// -----------------------------------------------------------------------------
// 5. io.TeeReader
// -----------------------------------------------------------------------------

// io.TeeReader duplicates *reads* instead of writes:
// it reads from src and writes anything read into "tee" Writer.
//
// Typical uses:
//   - Debugging: inspect what passes through a stream without changing it.
//   - Logging raw HTTP requests or responses.
//   - Computing a hash while simultaneously decoding data.
//
// NOTE: TeeReader does NOT buffer; it just passes bytes through on each Read.

func demoTeeReader() error {
	fmt.Println("\n--- demoTeeReader ---")

	src := strings.NewReader("secret stream\n")
	var mirror bytes.Buffer

	// tee reads from src, but everything it reads is also written into &mirror.
	tee := io.TeeReader(src, &mirror)

	// Consume tee as a normal Reader.
	content, err := io.ReadAll(tee)
	if err != nil {
		return err
	}

	fmt.Printf("TeeReader content: %q\n", string(content))
	fmt.Printf("Mirror (what was logged): %q\n", mirror.String())

	return nil
}

// -----------------------------------------------------------------------------
// 6. io.Pipe
// -----------------------------------------------------------------------------

// io.Pipe connects a Reader and a Writer in memory. It is like a
// synchronous channel specialized for byte streams.
//
// You typically use Pipe when:
//   - One goroutine is producing a stream (Writer side).
//   - Another goroutine is consuming that stream (Reader side).
//   - You don't want to buffer the whole thing in memory at once.
//
// VERY IMPORTANT:
//   - Close the Writer side when you're done, otherwise the Reader
//     will block forever waiting for more data.
//   - Handle errors from both sides.

func demoPipe() error {
	fmt.Println("\n--- demoPipe ---")

	// Create connected Reader and Writer.
	pr, pw := io.Pipe()

	// Producer goroutine: writes data into pw.
	go func() {
		defer pw.Close() // signal EOF to the reader

		for i := 0; i < 3; i++ {
			msg := fmt.Sprintf("message %d at %v\n", i, time.Now())
			if _, err := pw.Write([]byte(msg)); err != nil {
				// We cannot return error from goroutine easily, so we just log.
				fmt.Println("pipe writer error:", err)
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}()

	// Consumer in current goroutine: reads from pr.
	// We can use io.Copy to stream from PipeReader to stdout.
	n, err := io.Copy(os.Stdout, pr)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	fmt.Printf("io.Pipe: copied %d bytes\n", n)

	return nil
}

// -----------------------------------------------------------------------------
// 7. io.LimitedReader, io.SectionReader, and related helpers
// -----------------------------------------------------------------------------

// LimitedReader: wrap a Reader but stop after N bytes.
// SectionReader: read from a specific byte range of a ReaderAt (e.g., a file).
//
// These are useful for:
//   - Safety: never allow reading more than X bytes (e.g., untrusted input).
//   - Binary formats: jump to a particular offset in a file and read a chunk.

func demoLimitedAndSectionReader() error {
	fmt.Println("\n--- demoLimitedAndSectionReader ---")

	// LIMITEDREADER ----------------------------------------------------
	src := strings.NewReader("1234567890ABCDEFG")

	// Limit to first 10 bytes.
	limited := &io.LimitedReader{
		R: src, // underlying Reader
		N: 10,  // number of bytes remaining
	}

	limitedBytes, err := io.ReadAll(limited)
	if err != nil {
		return err
	}
	fmt.Printf("LimitedReader (10 bytes): %q\n", string(limitedBytes))

	// You can check how many bytes are left in N.
	fmt.Printf("Bytes left in LimitedReader: %d\n", limited.N)

	// SECTIONREADER ----------------------------------------------------
	// To use SectionReader we need something that implements io.ReaderAt
	// (e.g., *os.File or *bytes.Reader).
	fileData := []byte("HEADER-1234567890-FOOTER")
	readerAt := bytes.NewReader(fileData)

	// Create a SectionReader that views only "1234567890".
	// Offset 7, length 10.
	section := io.NewSectionReader(readerAt, 7, 10)

	sectionBytes, err := io.ReadAll(section)
	if err != nil {
		return err
	}
	fmt.Printf("SectionReader: %q\n", string(sectionBytes))

	return nil
}

// -----------------------------------------------------------------------------
// 8. Working with buffers: bytes.Buffer, bytes.Reader, strings.Reader, bufio
// -----------------------------------------------------------------------------

// The io package is usually combined with bytes, strings, and bufio.
//
// bytes.Buffer:
//   - A growable buffer that implements both Reader and Writer.
//   - Great when you need to build data in memory, then read from it.
//
// bufio.Reader / bufio.Writer / bufio.Scanner:
//   - Add buffering on top of any io.Reader/io.Writer.
//   - Reduce the number of system calls for files/sockets.
//   - Provide higher-level operations like ReadString('\n').

func demoBytesBufferAndBufio() error {
	fmt.Println("\n--- demoBytesBufferAndBufio ---")

	// BYTES.BUFFER AS WRITER ------------------------------------------
	var buf bytes.Buffer

	// fmt.Fprintln can write to any io.Writer, including *bytes.Buffer.
	fmt.Fprintln(&buf, "line 1 in buffer")
	fmt.Fprintln(&buf, "line 2 in buffer")

	// At this point, buf contains the text; you can:
	//   - get the string
	//   - treat it as a Reader
	fmt.Println("bytes.Buffer content:")
	fmt.Print(buf.String())

	// BYTES.BUFFER / STRINGREADER AS READER ---------------------------
	sr := strings.NewReader("foo bar baz\n")
	all, _ := io.ReadAll(sr)
	fmt.Printf("strings.NewReader read all: %q\n", string(all))

	// BUFIO.READER -----------------------------------------------------
	// Make a file with a few lines.
	if err := os.WriteFile("bufio_demo.txt", []byte("line A\nline B\nline C\n"), 0644); err != nil {
		return err
	}

	f, err := os.Open("bufio_demo.txt")
	if err != nil {
		return err
	}
	defer f.Close()

	// bufio.NewReader wraps f and buffers reads.
	br := bufio.NewReader(f)

	fmt.Println("Reading lines using bufio.Reader:")
	for {
		// ReadString reads until the delimiter (here '\n') or EOF.
		line, err := br.ReadString('\n')
		// If you want to trim newline: strings.TrimSpace(line)
		fmt.Print("  got: ", line)

		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}
	}

	// BUFIO.WRITER -----------------------------------------------------
	out, err := os.Create("bufio_writer_demo.txt")
	if err != nil {
		return err
	}
	defer out.Close()

	bw := bufio.NewWriter(out)
	// Writes go into an internal buffer, not immediately to disk.
	fmt.Fprintln(bw, "hello via bufio.Writer")
	fmt.Fprintln(bw, "another line")

	// IMPORTANT: always Flush() to ensure buffered data is written.
	if err := bw.Flush(); err != nil {
		return err
	}

	fmt.Println("bufio.Writer wrote bufio_writer_demo.txt")

	return nil
}

// -----------------------------------------------------------------------------
// 9. Implementing custom Reader / Writer types
// -----------------------------------------------------------------------------

// Implementing your own types that satisfy io.Reader / io.Writer is common.
//
// WHY?
//   - Decorators: compress, encrypt, decrypt, throttle, log, transform.
//   - Adapters: expose a foreign data source as a stream of bytes.
//   - Protocols: implement custom framing on top of a connection.
//
// Here we create:
//   1. upperReader: wraps another Reader and converts all bytes to upper-case.
//   2. prefixWriter: wraps a Writer and adds a fixed prefix to each Write.
//
// These are simplified examples; real decorators may need more logic
// (buffering, flushing, state, error handling, etc.).

// upperReader transforms all ASCII letters to upper-case as it reads.
type upperReader struct {
	underlying io.Reader
}

// Read implements io.Reader for upperReader.
func (u *upperReader) Read(p []byte) (int, error) {
	// Read from the underlying reader.
	n, err := u.underlying.Read(p)
	// Transform the data in place (only the bytes we actually read).
	for i := 0; i < n; i++ {
		b := p[i]
		if 'a' <= b && b <= 'z' {
			p[i] = b - 'a' + 'A'
		}
	}
	return n, err
}

// prefixWriter writes a fixed prefix before every Write call.
type prefixWriter struct {
	underlying io.Writer
	prefix     []byte
}

// Write implements io.Writer for prefixWriter.
func (w *prefixWriter) Write(p []byte) (int, error) {
	// Write the prefix.
	if _, err := w.underlying.Write(w.prefix); err != nil {
		return 0, err
	}
	// Then write the original data.
	return w.underlying.Write(p)
}

func demoCustomReaderWriterTypes() error {
	fmt.Println("\n--- demoCustomReaderWriterTypes ---")

	src := strings.NewReader("hello custom reader/writer\n")

	// Wrap src with upperReader to transform output.
	ur := &upperReader{underlying: src}

	// Wrap stdout with prefixWriter to add prefix.
	pw := &prefixWriter{
		underlying: os.Stdout,
		prefix:     []byte("[PREFIX] "),
	}

	// Now copy from ur to pw; the data will:
	//   - be upper-cased by upperReader
	//   - be prefixed by prefixWriter for each Write call from io.Copy.
	if _, err := io.Copy(pw, ur); err != nil {
		return err
	}

	return nil
}

// -----------------------------------------------------------------------------
// 10. EOF, short reads, and correct error handling
// -----------------------------------------------------------------------------

// One of the most confusing things for newcomers is how EOF works.
//
// KEY RULES:
//
//   - Read returns (n, err).
//   - n may be > 0 even if err != nil.
//   - io.EOF is a *signal* that the stream has ended.
//   - You must ALWAYS process the bytes you got (n > 0) before looking at err.
//   - A "short read" (n < len(p)) is not an error by itself.
//
// In other words, this is wrong:
//
//   n, err := r.Read(buf)
//   if err != nil { return err }        // BAD: you might discard valid bytes
//   use(buf[:n])
//
// The correct pattern:
//
//   for {
//       n, err := r.Read(buf)
//       if n > 0 { use(buf[:n]) }
//       if err != nil {
//           if err == io.EOF { break }
//           return err
//       }
//   }

func demoEOFAndShortReads() error {
	fmt.Println("\n--- demoEOFAndShortReads ---")

	src := strings.NewReader("1234567890")

	buf := make([]byte, 4)
	for {
		n, err := src.Read(buf)

		if n > 0 {
			fmt.Printf("Read %d bytes: %q\n", n, string(buf[:n]))
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("Reached EOF (normal end of stream).")
				break
			}
			return err
		}
	}

	return nil
}

// -----------------------------------------------------------------------------
// 11. When (and when NOT) to use io.*
// -----------------------------------------------------------------------------

// The code above already demonstrates usage. Here are some concrete guidelines.
// These are comments only; no executable code in this section.
//
// USE io.Reader / io.Writer WHEN:
//
//   - You are dealing with any I/O: files, network, compression, encoding, etc.
//   - You want to design APIs that are flexible and composable:
//
//         func Decode(r io.Reader) error
//         func Encode(w io.Writer) error
//
//     This allows callers to pass *os.File, *bytes.Buffer, net.Conn,
//     or any other compatible type.
//
//   - You are building data processing pipelines; for example:
//
//         // gzip -> json decoder -> your struct
//         gz, _ := gzip.NewReader(conn)     // gz: io.Reader
//         dec := json.NewDecoder(gz)        // consumes io.Reader
//         var msg MyStruct
//         dec.Decode(&msg)
//
//   - You want to test code easily: you can pass in a *bytes.Buffer or
//     strings.NewReader in unit tests, instead of a real file/socket.
//
// AVOID or BE CAREFUL WHEN:
//
//   - You need random access (seeking) instead of streaming.
//       * For random access, use io.Seeker / io.ReaderAt / io.WriterAt
//         (files implement these).
//       * Example: database files, large binary formats with index tables.
//
//   - You need in-memory access to ALL the data at once and it is small.
//       * In that case, sometimes it's simpler to just use []byte directly.
//       * Example: subtle algorithms on whole byte slice.
//
//   - You must not block the caller.
//       * Readers/Writers are synchronous by design. If you need async,
//         design with goroutines and channels around them.
//
//   - You are dealing with very large data and you accidentally use
//     io.ReadAll() or ioutil.ReadAll() (deprecated) without thinking.
//       * That will read the entire stream into memory and can cause OOM.
//       * Prefer streaming with io.Copy / manual loop.
//
//   - You mix up io.EOF and "unexpected EOF".
//       * io.EOF: normal end of stream.
//       * io.ErrUnexpectedEOF: usually indicates truncated data in functions
//         like io.ReadFull or package-level decoders.
//
// ADDITIONAL IMPORTANT TYPES/FUNCTIONS TO KNOW:
//
//   - io.Discard
//       * A Writer that simply discards everything written to it.
//       * Useful for benchmarking, or when you deliberately want to
//         ignore output without nil checks.
//
//         io.Copy(io.Discard, r)
//
//   - io.NopCloser
//       * Wraps a Reader with a no-op Close method to satisfy io.ReadCloser.
//       * Useful when an API requires io.ReadCloser but you only have a Reader.
//
//         rc := io.NopCloser(strings.NewReader("data"))
//
//   - Combined interfaces:
//       * io.ReadWriter     (Reader + Writer)
//       * io.ReadCloser     (Reader + Clos	er)
//       * io.WriteCloser    (Writer + Closer)
//       * io.ReadWriteCloser(Reader + Writer + Closer)
//       * io.ReadSeeker, io.WriteSeeker, etc.
//
//     net.Conn, *os.File, and many other types implement some of these.
//
// SUMMARY:
//
//   - Think of io as the "language" of byte streams in Go.
//   - Learn to recognize patterns: Reader -> transformer -> Writer.
//   - Favor interfaces in your own APIs so your code becomes easy
//     to test, reuse, and extend.

