package modules

// Line Filtering in Go — Complete Guide
// -------------------------------------
// This file explains:
//   ✔ What line filtering means
//   ✔ Why and where we use it
//   ✔ How to filter lines from text files
//   ✔ How to filter lines from streams (stdin, network)
//   ✔ Multiple filtering methods (Scanner, Buffered, Regex, Custom)
//   ✔ Full examples with explanations

import (
    "bufio"
    "fmt"
    "os"
    "regexp"
    "strings"
)

func LineFiltering() {
    fmt.Println("Line Filtering in Go — Examples Below")

    basicFilterExample()
    keywordFilterExample()
    regexFilterExample()
    invertFilterExample()
    streamFilterExample()
}

// ------------------------------------------------------------
// WHAT IS LINE FILTERING?
// ------------------------------------------------------------
// Line filtering means reading text line-by-line and
// selecting only the lines you need.
// Similar to Linux tools:
//   - grep
//   - cat | grep 'keyword'
//   - awk '{print $1}'
//
// Common use cases:
//   ✔ log processing
//   ✔ scanning CSV or JSON lines
//   ✔ reading config files
//   ✔ cleaning user-generated text
//   ✔ filtering large text streams

// ------------------------------------------------------------
// 1) BASIC LINE FILTER — SIMPLE CONDITION
// ------------------------------------------------------------

func basicFilterExample() {
    fmt.Println("--- BASIC FILTER: Only lines containing 'Go' ---")

    lines := []string{
        "Hello World",
        "Go is fast",
        "Python is dynamic",
        "Golang concurrency",
    }

    for _, line := range lines {
        if strings.Contains(line, "Go") {
            fmt.Println(line)
        }
    }
}

// ------------------------------------------------------------
// 2) FILTER BY KEYWORD (reading from file)
// ------------------------------------------------------------

func keywordFilterExample() {
    file, err := os.Open("buffered.txt")
    if err != nil {
        fmt.Println("buffered.txt not found, skipping keyword filter")
        return
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)

    fmt.Println("--- Filter lines containing the word 'Buffered' ---")

    for scanner.Scan() {
        line := scanner.Text()
        if strings.Contains(line, "Buffered") {
            fmt.Println(line)
        }
    }
}

// ------------------------------------------------------------
// 3) FILTER USING REGEX
// ------------------------------------------------------------
// Useful when matching:
//   ✔ patterns
//   ✔ numbers
//   ✔ emails, IPs, timestamps
//   ✔ complex conditions

func regexFilterExample() {
    fmt.Println("--- REGEX FILTER: Lines containing a number ---")

    lines := []string{
        "Hello world",
        "Value = 42",
        "Test123",
        "No number here",
    }

    re := regexp.MustCompile(`[0-9]+`)

    for _, line := range lines {
        if re.MatchString(line) {
            fmt.Println(line)
        }
    }
}

// ------------------------------------------------------------
// 4) INVERTED FILTER — REMOVE lines matching a condition
// ------------------------------------------------------------
// Equivalent to Linux: grep -v "error"

func invertFilterExample() {
    fmt.Println("--- INVERT FILTER: Skip empty lines ---")

    lines := []string{
        "Hello",
        "",
        "Go",
        "",
        "World",
    }

    for _, line := range lines {
        if strings.TrimSpace(line) == "" {
            continue // skip empty line
        }
        fmt.Println(line)
    }
}

// ------------------------------------------------------------
// 5) STREAM FILTER — line filtering from STDIN (real-time)
// ------------------------------------------------------------
// Useful for:
//   ✔ log pipelines
//   ✔ microservices processing text streams
//   ✔ reading user input line-by-line

func streamFilterExample() {
    fmt.Println("--- STREAM FILTER (simulate input) ---")

    input := "Go is cool\nPython is ok\nGolang rocks\n"
    reader := strings.NewReader(input)
    scanner := bufio.NewScanner(reader)

    for scanner.Scan() {
        line := scanner.Text()
        if strings.Contains(line, "Go") {
            fmt.Println("MATCH:", line)
        }
    }
}

// ------------------------------------------------------------
// WHERE DO WE USE LINE FILTERING
// ------------------------------------------------------------
// ✔ parsing nginx logs
// ✔ filtering large CSV/JSON files
// ✔ reading configs and keeping only useful lines
// ✔ scanning source code for patterns
// ✔ building CLI tools (like grep)
// ✔ filtering output from other programs

// ------------------------------------------------------------
// WHEN NOT TO USE LINE FILTERING
// ------------------------------------------------------------
// ✘ avoid loading the whole file into RAM → always scan line-by-line
// ✘ don't filter on disk-stored secrets
// ✘ avoid regex if performance is critical → use substring match
// ✘ don't use Scanner for extremely long lines (limit = 64KB)
//    → use bufio.Reader.ReadString instead
