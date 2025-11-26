package modules

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
)


// ❌ Where You Should NOT Use Scanner
// Scanner has serious limitations that Go developers MUST know:
// ❌ 1. DON’T use Scanner for large lines (>64KB) unless you manually increase buffer
// logs with huge entries
// long JSON
// long base64 strings
// ❌ 2. DON’T use Scanner for binary data
// Use bufio.Reader.Read() or io.Reader.
// ❌ 3. DON’T use Scanner to read full files where you need performance
// Scanner is slower than Reader.ReadString for large operations.
// ❌ 4. DON’T use Scanner if you need partial tokens or need to peek
// Scanner is high-level — not good for low-level parsing.
// ❌ 5. DON’T use Scanner on network protocols that expect binary chunks
// Use bufio.Reader.


// | Task                             | Choose      |
// | -------------------------------- | ----------- |
// | Simple text line-by-line reading | **Scanner** |
// | Tokenizing small text            | **Scanner** |
// | Word scanning                    | **Scanner** |
// | Parsing large logs               | **Reader**  |
// | Reading large JSON/CSV           | **Reader**  |
// | Binary protocols                 | **Reader**  |
// | Need Peek() or UnreadByte()      | **Reader**  |


// This file teaches everything important about bufio.Scanner.

func BuffereScanner() {

	// ------------------------------------------------------------
	// 1) SCAN LINES (most common use-case)
	// ------------------------------------------------------------
	// Use when:
	// - reading logs
	// - reading config files
	// - reading CLI text
	// - reading simple text formats

	fmt.Println("=== 1) Scan lines ===")

	file, err := os.Open("sample.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	lineScanner := bufio.NewScanner(file)

	for lineScanner.Scan() {
		fmt.Println("Line:", lineScanner.Text())
	}

	if err := lineScanner.Err(); err != nil {
		fmt.Println("Scanner error:", err)
	}

	// ------------------------------------------------------------
	// 2) SCAN WORDS
	// ------------------------------------------------------------
	// Use when:
	// - tokenizing simple text
	// - splitting by whitespace
	// - doing basic NLP tasks
	// - counting words

	fmt.Println("\n=== 2) Scan words ===")

	wordScanner := bufio.NewScanner(bytes.NewBufferString("Go is awesome language!\nIndeed it is."))
	wordScanner.Split(bufio.ScanWords)

	for wordScanner.Scan() {
		fmt.Println("Word:", wordScanner.Text())
	}

	// ------------------------------------------------------------
	// 3) SCAN BY CUSTOM DELIMITER (SplitFunc)
	// ------------------------------------------------------------
	// Example: split by comma
	// Use when:
	// - reading CSV-like data
	// - parsing logs based on custom delimiter
	// - tokenizing input for interpreters

	fmt.Println("\n=== 3) Custom split delimiter: comma ===")

	data := []byte("apple,banana,cherry,orange")
	commaScanner := bufio.NewScanner(bytes.NewReader(data))
	commaScanner.Split(splitByComma)

	for commaScanner.Scan() {
		fmt.Println("Token:", commaScanner.Text())
	}

	// ------------------------------------------------------------
	// 4) HANDLE SCANNER 64KB LIMIT
	// ------------------------------------------------------------
	// Scanner by default FAILS if a token exceeds 64KB.
	// This is VERY IMPORTANT for real backend tasks.
	//
	// You MUST increase the buffer if you parse:
	// - large JSON lines
	// - large log entries
	// - long CSV rows
	// - huge base64 blocks

	fmt.Println("\n=== 4) Manual buffer increase (large lines) ===")

	largeBuf := make([]byte, 0, 1024*1024) // 1MB buffer
	largeScanner := bufio.NewScanner(bytes.NewBufferString("THIS_IS_A_REALLY_LONG_LINE_..."))
	largeScanner.Buffer(largeBuf, 1024*1024)         // set new max token size (1MB)
	largeScanner.Split(bufio.ScanLines)              // normal line scanning

	if largeScanner.Scan() {
		fmt.Println("Large token OK:", largeScanner.Text())
	} else if err := largeScanner.Err(); err != nil {
		fmt.Println("Large scanner failed:", err)
	}

	// ------------------------------------------------------------
	// 5) CUSTOM TOKENIZER (ADVANCED)
	// ------------------------------------------------------------
	// Use when:
	// - building compilers/interpreters
	// - parsing structured logs
	// - extracting tokens with rules
	// - reading network protocols

	fmt.Println("\n=== 5) Custom token scanner (letters only) ===")

	customScanner := bufio.NewScanner(bytes.NewBufferString("abc123xyz456qwe"))
	customScanner.Split(scanLettersOnly)

	for customScanner.Scan() {
		fmt.Println("Letters token:", customScanner.Text())
	}
}

// ------------------------------------------------------------
// Custom SplitFunc: split by comma
// ------------------------------------------------------------
func splitByComma(data []byte, atEOF bool) (advance int, token []byte, err error) {
	// Find first comma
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

// ------------------------------------------------------------
// Custom split: extract only letter sequences (A–Z, a–z)
// ------------------------------------------------------------
func scanLettersOnly(data []byte, atEOF bool) (advance int, token []byte, err error) {
	start := -1

	for i, b := range data {
		isLetter := (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')

		if start == -1 && isLetter {
			start = i
		}
		if start != -1 && !isLetter {
			return i, data[start:i], nil
		}
	}

	if atEOF && start != -1 {
		return len(data), data[start:], nil
	}

	return 0, nil, nil
}
