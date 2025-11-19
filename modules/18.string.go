package modules

import (
	"fmt"
	"strings"
	"unicode"
)


// ======================================================
//  IMPORTANT NOTE
// ======================================================
//
// In Go, **string is a basic type**, NOT an object.
// So it has NO methods like in Java or Python.
//
// Because string is not an object, you cannot do:
//      "hello".ToUpper()   ❌
//
// Instead, Go uses FUNCTIONS in the `strings` package:
//      strings.ToUpper("hello")  ✔
//
// This file explains ALL important functions for strings.
//


func StringGolang() {

	// A sample string
	str := "Hello World"

	// ======================================================
	//  LENGTH OF STRING
	// ======================================================

	fmt.Println("Length (bytes):", len(str))
	// NOTE: len() returns the number of BYTES, not characters.


	// ======================================================
	//  CHANGING CASE (UPPER / LOWER)
	// ======================================================

	fmt.Println(strings.ToLower(str)) // "hello world"
	fmt.Println(strings.ToUpper(str)) // "HELLO WORLD"


	// ======================================================
	//  TRIMMING SPACES & CHARS
	// ======================================================

	spaced := "   GoLang   "
	fmt.Println("Trim:", strings.TrimSpace(spaced))    // removes leading & trailing spaces
	fmt.Println("Trim Left:", strings.TrimLeft(spaced, " ")) // left side
	fmt.Println("Trim Right:", strings.TrimRight(spaced, " "))


	// ======================================================
	//  SPLIT STRING INTO SLICE
	// ======================================================

	words := strings.Split(str, " ")
	fmt.Println("Split result:", words)
	// Output: ["Hello", "World"]


	// ======================================================
	//  JOIN SLICE INTO STRING
	// ======================================================

	joined := strings.Join([]string{"Go", "is", "fun"}, " - ")
	fmt.Println("Joined:", joined)


	// ======================================================
	//  REPLACE (ALL or FIRST N TIMES)
	// ======================================================

	fmt.Println(strings.Replace(str, "l", "X", 1))  // only first 1 match
	fmt.Println(strings.ReplaceAll(str, "l", "X")) // replace all occurrences


	// ======================================================
	//  CONTAINS / HAS PREFIX / HAS SUFFIX
	// ======================================================

	fmt.Println("Contains 'World'? →", strings.Contains(str, "World"))
	fmt.Println("HasPrefix 'Hell'? →", strings.HasPrefix(str, "Hell"))
	fmt.Println("HasSuffix 'rld'?  →", strings.HasSuffix(str, "rld"))


	// ======================================================
	//  FIND INDEX OF SUBSTRING
	// ======================================================

	fmt.Println("Index of 'World':", strings.Index(str, "World"))
	fmt.Println("Index of 'x':", strings.Index(str, "x")) // -1 if not found


	// ======================================================
	//  COUNT SUBSTRINGS
	// ======================================================

	fmt.Println("Count of 'l':", strings.Count(str, "l"))


	// ======================================================
	//  REPEAT STRING
	// ======================================================

	fmt.Println("Repeat:", strings.Repeat("Go ", 3))


	// ======================================================
	//  CONVERT STRING TO RUNE SLICE (UTF-8 SAFE)
	// ======================================================

	// For Persian/Arabic/Emoji characters, always convert to runes
	persian := "سلام"
	runes := []rune(persian)

	fmt.Println("Persian runes:", runes)
	fmt.Println("Character count:", len(runes)) // correct char count


	// ======================================================
	//  CHECKING LETTER TYPES USING unicode PACKAGE
	// ======================================================

	ch := 'A'
	fmt.Println("Is letter?", unicode.IsLetter(ch))
	fmt.Println("Is digit?", unicode.IsDigit(ch))
	fmt.Println("Is uppercase?", unicode.IsUpper(ch))


	// ======================================================
	//  STRING BUILDER (FAST STRING CONCATENATION)
	// ======================================================
	//
	// strings.Builder is much faster than using "+" many times.
	//

	var builder strings.Builder
	builder.WriteString("Hello ")
	builder.WriteString("Golang ")
	builder.WriteRune('❤')

	fmt.Println("Builder result:", builder.String())


	// ======================================================
	//  RAW STRING LITERALS
	// ======================================================
	//
	// Backticks `` allow multi-line strings without escaping.
	//

	raw := `This is a "raw string".
It spans multiple lines.
\t is NOT interpreted as tab.`

	fmt.Println("\nRaw string literal:\n", raw)
}
