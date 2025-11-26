package modules

// Base64 in Go — Complete Explanation and Examples
// -------------------------------------------------
// This file explains what Base64 is, why it exists, when to use it,
// when NOT to use it, and provides several complete Go examples.
// All explanations are written directly inside comments.

import (
    "encoding/base64"
    "fmt"
)

func Base64Golang() {
    // --------------------------------------------------------
    // 1) WHAT IS BASE64?
    // --------------------------------------------------------
    // Base64 is NOT encryption. It is NOT compression.
    // Base64 is ONLY an encoding method.
    // Its purpose: convert binary data (bytes) into ASCII text
    // so it can safely travel over systems that may corrupt binary data
    // (e.g., old email systems, JSON, query params, text-only protocols).
    //
    // HOW IT WORKS: It takes 3 bytes → converts to 4 ASCII characters.
    // The output uses only A-Z, a-z, 0-9, +, / and '=' for padding.

    original := "Hello Golang!"
    fmt.Println("Original:", original)

    // --------------------------------------------------------
    // 2) ENCODING A STRING TO BASE64
    // --------------------------------------------------------
    encoded := base64.StdEncoding.EncodeToString([]byte(original))
    fmt.Println("Base64 Encoded:", encoded)

    // --------------------------------------------------------
    // 3) DECODING BASE64 BACK TO BYTES
    // --------------------------------------------------------
    decodedBytes, err := base64.StdEncoding.DecodeString(encoded)
    if err != nil {
        panic(err)
    }
    decoded := string(decodedBytes)
    fmt.Println("Decoded:", decoded)

    // --------------------------------------------------------
    // 4) URL-SAFE BASE64
    // --------------------------------------------------------
    // Some characters (+ and /) are not safe in URLs.
    // urlEncoding replaces them:
    // + → -
    // / → _
    // No padding '=' by default.

    urlEncoded := base64.RawURLEncoding.EncodeToString([]byte(original))
    fmt.Println("URL-Safe Base64:", urlEncoded)

    urlDecodedBytes, _ := base64.RawURLEncoding.DecodeString(urlEncoded)
    fmt.Println("URL-Decoded:", string(urlDecodedBytes))

    // --------------------------------------------------------
    // 5) WHEN TO USE BASE64
    // --------------------------------------------------------
    // ✔ When sending binary data in: 
    //    - JSON
    //    - HTTP headers
    //    - URLs
    //    - WebSocket messages
    //    - Cookies that can't store raw bytes
    // ✔ When embedding files inside Go source code.
    // ✔ When storing small binary blobs in plain-text databases.
    // ✔ When encoding images/audio/files for transport.
    //
    // Basically: use Base64 when you need binary → safe text.

    // --------------------------------------------------------
    // 6) WHEN *NOT* TO USE BASE64
    // --------------------------------------------------------
    // ✘ Not for passwords — use hashing (Argon2, bcrypt, scrypt).
    // ✘ Not for security — Base64 is reversible, not encryption.
    // ✘ Not for large files — increases size by ~33%.
    // ✘ Not for secrets in JWT or cookies — use proper signing/encryption.
    // ✘ Not for sensitive data unless combined with encryption.

    // --------------------------------------------------------
    // 7) BASE64 + ENCRYPTION (CORRECT PATTERN)
    // --------------------------------------------------------
    // Sometimes you *first* encrypt the data, then Base64-encode the
    // encrypted bytes so you can place them in JSON or transfer over network.
    //
    //   encryptedBytes  → base64 → send over JSON
    //
    // Base64 is only the container, encryption provides security.

    // --------------------------------------------------------
    // 8) ENCODING RAW BYTES
    // --------------------------------------------------------
    raw := []byte{10, 20, 30, 40, 50}
    rawEncoded := base64.StdEncoding.EncodeToString(raw)
    fmt.Println("Raw bytes Base64:", rawEncoded)

    // --------------------------------------------------------
    // 9) DECODING INTO RAW BYTES
    // --------------------------------------------------------
    rawDecoded, err := base64.StdEncoding.DecodeString(rawEncoded)
    if err != nil {
        panic(err)
    }
    fmt.Println("Raw decoded bytes:", rawDecoded)
}
