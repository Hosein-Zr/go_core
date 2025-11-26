package modules

import (
	"bufio"
	"bytes"
	"fmt"
	"unicode"
)




// ✅ When Should You Use Custom SplitFunc?
// Use when you need custom tokenization such as:
// ✔ Parsing logs
// Kubernetes logs
// Nginx/Apache logs
// Application logs with custom separators
// ✔ CSV-like custom formats
// field1|field2|field3
// name=abc;age=19;city=tehran;
// ✔ Tokenizing text input
// words
// identifiers
// symbols
// ✔ Building simple interpreters
// extracting identifiers & values
// reading DSLs
// ✔ Parsing network protocols
// Redis RESP
// SMTP / POP3
// IRC chat protocols
// custom binary chunks
// ✔ Streaming JSON
// {"a":1, "b":2}{"x":9}{"msg":"hi"}

// Very common in logging systems (Elasticsearch, Datadog, FluentBit)
// ❌ When You Should NOT Use SplitFunc
// ❌ Parsing huge JSON or XML
// Use a proper streaming parser (json.Decoder).
// ❌ Binary protocols
// Use bufio.Reader instead.
// ❌ When tokens can be hundreds of KB
// Scanner is slow compared to Reader.
// ❌ When you need peeking or unread
// Scanner cannot peek or return data back.




// Topic 2: Full Deep-Dive Into Split Functions
//
// SplitFunc allows you to build *custom tokenizers*.
// This is used in:
//   - log parsers
//   - interpreters / DSLs
//   - database log analyzers
//   - CSV-like formats
//   - network protocol tokenizing
//   - streaming text processors
//
// The file includes:
//   1) Split by comma
//   2) Split by semicolon
//   3) Fixed-size splitting
//   4) Integer-only tokenizing
//   5) JSON-like object tokenizer
//   6) Large buffer support
//   7) When to use & NOT to use


func SplitScannerFunction() {

	// ------------------------------------------------------------
	// 1) SPLIT BY COMMA
	// ------------------------------------------------------------
	fmt.Println("=== 1) Split by comma ===")

	data := []byte("apple,banana,cherry")
	sc1 := bufio.NewScanner(bytes.NewReader(data))
	sc1.Split(SplitByComma)

	for sc1.Scan() {
		fmt.Println("Token:", sc1.Text())
	}


	// ------------------------------------------------------------
	// 2) SPLIT BY SEMICOLON
	// ------------------------------------------------------------
	fmt.Println("\n=== 2) Split by semicolon ===")

	data2 := []byte("name=habib;age=26;city=tehran;")
	sc2 := bufio.NewScanner(bytes.NewReader(data2))
	sc2.Split(SplitBySemicolon)

	for sc2.Scan() {
		fmt.Println("Field:", sc2.Text())
	}


	// ------------------------------------------------------------
	// 3) FIXED-SIZE TOKEN SPLITTING (e.g., network packets)
	// ------------------------------------------------------------
	fmt.Println("\n=== 3) Fixed 4-byte chunks ===")

	data3 := []byte("ABCDEFGHIJKLMNOP")
	sc3 := bufio.NewScanner(bytes.NewReader(data3))
	sc3.Split(FixedSizeSplit(4)) // 4-byte chunks

	for sc3.Scan() {
		fmt.Println("Chunk:", sc3.Text())
	}


	// ------------------------------------------------------------
	// 4) INTEGER-ONLY TOKENIZER
	// ------------------------------------------------------------
	fmt.Println("\n=== 4) Integer-only tokenizer ===")

	data4 := []byte("abc123xyz456qwe789")
	sc4 := bufio.NewScanner(bytes.NewReader(data4))
	sc4.Split(SplitIntegersOnly)

	for sc4.Scan() {
		fmt.Println("Int:", sc4.Text())
	}


	// ------------------------------------------------------------
	// 5) JSON-LIKE TOKENIZER (VERY ADVANCED)
	// ------------------------------------------------------------
	// Extracts {...} blocks as tokens (like streaming JSON logs)
	fmt.Println("\n=== 5) JSON object tokenizer ===")

	jsonLike := []byte(`{a:1,b:2}{x:9,y:10}{hello:999}`)
	sc5 := bufio.NewScanner(bytes.NewReader(jsonLike))
	sc5.Split(JSONObjectSplit)

	for sc5.Scan() {
		fmt.Println("JSON:", sc5.Text())
	}

	// ------------------------------------------------------------
	// 6) LARGE BUFFER SUPPORT
	// ------------------------------------------------------------
	fmt.Println("\n=== 6) Large buffer (Scanner default 64KB limit) ===")

	longData := bytes.Repeat([]byte("A"), 200*1024) // 200 KB token
	sc6 := bufio.NewScanner(bytes.NewReader(longData))
	buf := make([]byte, 0, 256*1024)
	sc6.Buffer(buf, 256*1024) // 256 KB max token

	if sc6.Scan() {
		fmt.Println("Large token scanned OK: size =", len(sc6.Bytes()))
	} else {
		fmt.Println("Scanner error:", sc6.Err())
	}
}


// ============================================================================
//                          SPLIT FUNC IMPLEMENTATIONS
// ============================================================================


// 1) Split by comma
func SplitByComma(data []byte, atEOF bool) (advance int, token []byte, err error) {
	for i, b := range data {
		if b == ',' {
			return i + 1, data[:i], nil
		}
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}


// 2) Split by semicolon
func SplitBySemicolon(data []byte, atEOF bool) (advance int, token []byte, err error) {
	for i, b := range data {
		if b == ';' {
			return i + 1, data[:i], nil
		}
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}


// 3) Fixed-size chunks (e.g., TCP packets, binary data)
func FixedSizeSplit(size int) bufio.SplitFunc {
	return func(data []byte, atEOF bool) (int, []byte, error) {
		if len(data) < size {
			if atEOF {
				return len(data), data, nil
			}
			return 0, nil, nil
		}
		return size, data[:size], nil
	}
}


// 4) Extract digits only (123, 456, 789...)
func SplitIntegersOnly(data []byte, atEOF bool) (advance int, token []byte, err error) {
	start := -1
	for i, b := range data {
		if unicode.IsDigit(rune(b)) {
			if start == -1 {
				start = i
			}
		} else if start != -1 {
			return i, data[start:i], nil
		}
	}
	if atEOF && start != -1 {
		return len(data), data[start:], nil
	}
	return 0, nil, nil
}


// 5) JSON object tokenizer { ... }
// Tracks braces to find complete objects.
func JSONObjectSplit(data []byte, atEOF bool) (int, []byte, error) {
	if len(data) == 0 {
		return 0, nil, nil
	}

	if data[0] != '{' {
		// skip until next '{'
		for i, b := range data {
			if b == '{' {
				return i, nil, nil
			}
		}
		// no '{' found
		if atEOF {
			return len(data), nil, nil
		}
		return 0, nil, nil
	}

	level := 0
	for i, b := range data {
		if b == '{' {
			level++
		}
		if b == '}' {
			level--
			if level == 0 {
				// full object found
				return i + 1, data[:i+1], nil
			}
		}
	}

	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}
