package modules

// Reading Files in Go — Complete Guide
// ------------------------------------
// This file explains:
//   ✔ Why we read files
//   ✔ Where file reading is used
//   ✔ When you should avoid reading from disk
//   ✔ Safe and clean Go examples
//   ✔ Full explanations inside comments

import (
    "bufio"
    "fmt"
    "io"
    "os"
)

func ReadFileGolang() {
    fmt.Println("Reading Files in Go — Examples Below")

    ReadWholeFile()
    ReadWithFileHandle()
    ReadBuffered()
    ReadLineByLine()
}

// ------------------------------------------------------------
// 1) WHY DO WE READ FILES?
// ------------------------------------------------------------
// ✔ loading configuration
// ✔ reading user-uploaded files
// ✔ processing text (CSV, logs, JSON)
// ✔ decoding images/audio/binary content
// ✔ reading templates, assets, or local metadata
// ✔ loading cached outputs from disk

// If your program needs to use existing data → you read a file.

// ------------------------------------------------------------
// 2) SIMPLE WAY — os.ReadFile
// ------------------------------------------------------------
// Best for small files.
// Avoid for very large files (loads entire file into memory).

func ReadWholeFile() {
    data, err := os.ReadFile("simple.txt")
    if err != nil {
        fmt.Println("simple.txt not found, skipping")
        return
    }

    fmt.Println("Read whole file (simple.txt):")
    fmt.Println(string(data))
}

// ------------------------------------------------------------
// 3) USING os.Open — streaming read
// ------------------------------------------------------------
// Useful when:
//   ✔ file is large
//   ✔ you want to read in parts
//   ✔ you want to manually control buffer size

func ReadWithFileHandle() {
    f, err := os.Open("manual.txt")
    if err != nil {
        fmt.Println("manual.txt not found, skipping")
        return
    }
    defer f.Close()

    buf := make([]byte, 32) // read in 32-byte chunks

    fmt.Println("Reading manual.txt in chunks:")
    for {
        n, err := f.Read(buf)
        if err == io.EOF {
            break
        }
        if err != nil {
            panic(err)
        }
        fmt.Print(string(buf[:n]))
    }
    fmt.Println()
}

// ------------------------------------------------------------
// 4) BUFFERED READING — best for large text files
// ------------------------------------------------------------
// bufio.Reader improves performance by reducing syscalls.
// Recommended for:
//   ✔ log processing
//   ✔ reading huge CSV/JSON
//   ✔ servers scanning files efficiently

func ReadBuffered() {
    f, err := os.Open("buffered.txt")
    if err != nil {
        fmt.Println("buffered.txt not found, skipping")
        return
    }
    defer f.Close()

    reader := bufio.NewReader(f)
    fmt.Println("Buffered read of buffered.txt:")

    for {
        line, err := reader.ReadString('\n')
        fmt.Print(line)
        if err == io.EOF {
            break
        }
        if err != nil {
            panic(err)
        }
    }
}

// ------------------------------------------------------------
// 5) READING LINE-BY-LINE — scanner (simple + clean)
// ------------------------------------------------------------
// Use bufio.Scanner for structured text (logs, configs, CSV).

func ReadLineByLine() {
    f, err := os.Open("buffered.txt")
    if err != nil {
        fmt.Println("buffered.txt not found, skipping")
        return
    }
    defer f.Close()

    scanner := bufio.NewScanner(f)

    fmt.Println("Reading buffered.txt line-by-line:")
    for scanner.Scan() {
        fmt.Println(scanner.Text())
    }

    if err := scanner.Err(); err != nil {
        panic(err)
    }
}

// ------------------------------------------------------------
// 6) WHERE FILE READING IS COMMON
// ------------------------------------------------------------
// ✔ backends loading configs, templates
// ✔ microservices reading uploaded files before processing
// ✔ log processors
// ✔ CSV/JSON importers
// ✔ workers parsing documents or generating reports
// ✔ reading cached models or metadata

// ------------------------------------------------------------
// 7) WHEN TO AVOID READING FILES
// ------------------------------------------------------------
// ✘ 1) When files are huge and exceed RAM
//       → use streaming, not ReadFile
//
// ✘ 2) Inside Docker (filesystem ephemeral)
//       → store persistent data in S3/MinIO/DB
//
// ✘ 3) When concurrency is high
//       → use database/cache instead of file locks
//
// ✘ 4) When reading secrets
//       → use secure env variables or encrypted storage
//
// ✘ 5) When file access becomes a bottleneck
//       → use caching or memory-mapped files

// ------------------------------------------------------------
// 8) READING ONLY PART OF A FILE (RANGE READ)
// ------------------------------------------------------------
// Useful for media servers, APIs serving video ranges.

func ReadRange(path string, start, length int64) ([]byte, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()

    buf := make([]byte, length)
    _, err = f.ReadAt(buf, start)
    return buf, err
}
