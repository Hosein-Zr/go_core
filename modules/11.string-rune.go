package modules

import (
	"fmt"
)

func StringRune() {

	// ============================
	//  STRING BASICS
	// ============================
	// A string in Go is a READ-ONLY slice of bytes (not characters!).
	// It stores raw bytes using UTF-8 encoding.
	str := "سلام" // Persian word => each character takes 2–3 bytes in UTF-8.

	// Printing the string normally
	fmt.Println("String:", str)

	// Let's check the length of the string
	// "len" returns number of BYTES, not characters.
	fmt.Println("len(str):", len(str)) // You will see > characters because Persian uses multi-byte UTF-8.

	// ============================
	//  RUNE BASICS
	// ============================
	// A rune is an alias for "int32".
	// Rune represents ONE UNICODE CODE-POINT (a real character).
	// So rune = a real character, no matter how many bytes it needs.

	runes := []rune(str) // Convert string → slice of runes (characters)

	fmt.Println("Number of runes (characters):", len(runes))

	// Printing each rune one by one
	for i, r := range runes {
		fmt.Printf("Rune %d = %c (Unicode: U+%04X)\n", i, r, r)
	}

	// ============================
	//  HOW TO INDEX STRINGS
	// ============================
	// If we try to index a UTF-8 string directly:
	b := str[0] // ❗ this gives us a BYTE, not a character.
	fmt.Println("\nByte at index 0 (str[0]):", b)
	fmt.Printf("Byte at index 0 in hex: 0x%X\n", b)

	// To properly index characters, convert to runes:
	fmt.Println("Rune at index 0 (runes[0]):", string(runes[0]))

	// ============================
	//  FOR-RANGE AUTOMATIC RUNE DECODING
	// ============================
	// "for range" automatically decodes UTF-8 and gives you runes.

	fmt.Println("\nIterating string using range:")
	for i, r := range str {
		fmt.Printf("Index byte=%d, character=%c, Unicode=%U\n", i, r, r)
	}

	// ============================
	//  CONCATENATION
	// ============================
	// Strings are immutable → when you add strings, Go creates a new one.

	s1 := "Go"
	s2 := "Lang"
	combined := s1 + s2 // new string created
	fmt.Println("\nConcatenated string:", combined)

	// ============================
	//  CONVERTING RUNE → STRING
	// ============================
	// A rune can be converted to a string directly.
	letter := rune('ا')
	fmt.Println("Rune to string:", string(letter))

	// ============================
	//  BUILDING STRING FROM RUNES
	// ============================
	// You can build a string from []rune:

	persianRunes := []rune{'س', 'ل', 'ا', 'م'}
	newString := string(persianRunes)
	fmt.Println("String from runes:", newString)

	// ============================
	//  REAL DIFFERENCE SUMMARY
	// ============================
	// string = collection of bytes (UTF-8 encoded)
	// rune   = Unicode code point (always a full character)
	//
	// For multi-byte languages (Persian, Arabic, Emoji):
	//   - len(str) counts bytes
	//   - len([]rune(str)) counts characters
}
