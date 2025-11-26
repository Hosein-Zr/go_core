package modules

// Writing Files in Go — Complete Guide
// ------------------------------------
// This file explains:
//   ✔ Why we write files
//   ✔ Where file writing is used in real software
//   ✔ When you should AVOID writing files
//   ✔ Safe, clean, and modern Go examples
//   ✔ Full explanations inside comments

import (
    "bufio"
    "fmt"
    "os"
)

func WriteFileGolang() {
    // ------------------------------------------------------------
    // 1) WHY DO WE WRITE FILES?
    // ------------------------------------------------------------
    // Writing files is essential when you need persistent data:
    //   ✔ logs
    //   ✔ reports
    //   ✔ user-uploaded files (images, PDFs)
    //   ✔ video/document conversions
    //   ✔ caching results on disk
    //   ✔ saving binary or text output
    // If data must remain AFTER program exit → write to file.

    fmt.Println("Writing Files in Go — Examples Below")

    WriteSimpleFile()
    WriteWithCreate()
    WriteBuffered()
}

// ------------------------------------------------------------
// 2) SIMPLE WAY — os.WriteFile
// ------------------------------------------------------------
// Use when you want to write small text/binary data in one shot.

func WriteSimpleFile() {
    data := []byte("Hello from Go file writing!\n")

    err := os.WriteFile("simple.txt", data, 0644)
    if err != nil {
        panic(err)
    }

    fmt.Println("simple.txt created using os.WriteFile")
}

// ------------------------------------------------------------
// 3) USING os.Create — manual writing
// ------------------------------------------------------------
// Useful when you want more control:
//   ✔ writing multiple times
//   ✔ streaming data
//   ✔ controlling file permissions

func WriteWithCreate() {
    f, err := os.Create("manual.txt")
    if err != nil {
        panic(err)
    }
    defer f.Close()

    f.WriteString("Line 1: Go is writing files!\n")
    f.Write([]byte("Line 2: Written as bytes.\n"))

    fmt.Println("manual.txt created with os.Create + WriteString/Write")
}

// ------------------------------------------------------------
// 4) BUFFERED WRITING — best for large files
// ------------------------------------------------------------
// bufio.Writer keeps data in memory until full → fewer disk writes.
// Recommended for:
//   ✔ large logs
//   ✔ big text files
//   ✔ exporting huge JSON/CSV

func WriteBuffered() {
    f, err := os.Create("buffered.txt")
    if err != nil {
        panic(err)
    }
    defer f.Close()

    writer := bufio.NewWriter(f)

    for i := 1; i <= 5; i++ {
        writer.WriteString(fmt.Sprintf("Buffered line %d\n", i))
    }

    writer.Flush() // IMPORTANT: writes remaining buffer to disk

    fmt.Println("buffered.txt created using bufio.Writer")
}

// ------------------------------------------------------------
// 5) WHERE FILE WRITING IS COMMON
// ------------------------------------------------------------
// ✔ Backends saving user uploads
// ✔ Microservices that convert images/video/documents
// ✔ API servers generating logs
// ✔ Workers producing invoices, reports
// ✔ Exporting CSV, JSON, PDF
// ✔ Temporary processing directories

// ------------------------------------------------------------
// 6) WHEN YOU *SHOULD AVOID* WRITING FILES
// ------------------------------------------------------------
// ✘ 1) Inside Docker containers (filesystem is ephemeral)
//       → Use cloud storage (S3, R2, MinIO)
//
// ✘ 2) For secrets (tokens, passwords)
//       → Never store sensitive data unencrypted
//
// ✘ 3) When high traffic uploads would fill disk
//       → Offload to object storage
//
// ✘ 4) When data is temporary and small
//       → Use bytes.Buffer or memory instead of disk
//
// ✘ 5) When concurrency is high and files cause race conditions
//       → Use a database or cache instead

// ------------------------------------------------------------
// 7) APPENDING TO A FILE
// ------------------------------------------------------------
// Useful for logs.

func AppendToFile(path string, data string) error {
    f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        return err
    }

    defer f.Close()
    _, err = f.WriteString(data)
    return err
}

// ------------------------------------------------------------
// 8) PERMISSIONS (VERY IMPORTANT!)
// ------------------------------------------------------------
// 0644 → readable by everyone, writable by owner
// 0600 → ONLY owner can read/write (useful for private files)

