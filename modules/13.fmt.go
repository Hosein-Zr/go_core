package modules

import (
	"fmt"
)

func FMT() {

	// ======================================================
	//  INTRODUCTION TO fmt PACKAGE
	// ======================================================
	// The fmt package handles:
	//   - printing text
	//   - formatting strings
	//   - formatting numbers
	//   - scanning input
	//
	// It is one of the most used packages in Go.

	fmt.Println("=== FMT PACKAGE EXPLAINED ===")

	// ======================================================
	//  BASIC PRINT FUNCTIONS
	// ======================================================

	// fmt.Print() prints WITHOUT newline
	fmt.Print("Hello")
	fmt.Print(" World\n") // we manually added '\n'

	// fmt.Println() prints WITH newline added automatically
	fmt.Println("Hello from Println")

	// fmt.Printf() prints with FORMAT SPECIFIERS
	fmt.Printf("Name: %s, Age: %d\n", "Alice", 30)

	// ======================================================
	//  FORMAT VERBS (VERY IMPORTANT)
	// ======================================================
	// %s  → string
	// %d  → integer
	// %f  → float (decimal)
	// %t  → boolean
	// %v  → default format for ANY value
	// %+v → struct with field names
	// %#v → Go-syntax representation
	// %T  → type of the value

	str := "Golang"
	num := 42
	f := 3.14
	truth := true

	fmt.Printf("\nString: %s\n", str)
	fmt.Printf("Integer: %d\n", num)
	fmt.Printf("Float: %f\n", f)
	fmt.Printf("Boolean: %t\n", truth)

	// %v prints anything
	fmt.Printf("Default format: %v\n", str)

	// %T prints TYPE of variable
	fmt.Printf("Type of num: %T\n", num)

	// ======================================================
	//  FORMATTING STRUCTS
	// ======================================================

	type Person struct {
		Name string
		Age  int
	}

	p := Person{Name: "Alice", Age: 30}

	// %v prints values only
	fmt.Printf("\nStruct default: %v\n", p)

	// %+v prints field names too
	fmt.Printf("Struct with fields: %+v\n", p)

	// %#v prints Go syntax representation
	fmt.Printf("Go-syntax struct: %#v\n", p)

	// ======================================================
	//  SPRINT FUNCTIONS (RETURN STRING)
	// ======================================================
	// fmt.Sprint   → no formatting
	// fmt.Sprintln → adds newline
	// fmt.Sprintf  → applies formatting and returns string

	s1 := fmt.Sprint("Hello ", "Golang")
	s2 := fmt.Sprintln("Hello", "World")
	s3 := fmt.Sprintf("Name=%s, Age=%d", "Bob", 40)

	fmt.Println("\nSprint  :", s1)
	fmt.Println("Sprintln:", s2)
	fmt.Println("Sprintf :", s3)

	// ======================================================
	//  FORMATTING WIDTH AND PRECISION
	// ======================================================
	// %10s  → width 10 (right aligned)
	// %-10s → width 10 (left aligned)
	// %.2f  → 2 decimal float

	fmt.Printf("\nRight aligned : |%10s|\n", "Hi")
	fmt.Printf("Left aligned  : |%-10s|\n", "Hi")
	fmt.Printf("Two decimals  : %.2f\n", 3.14159)

	// ======================================================
	//  PRINT BYTE, RUNE, UNICODE
	// ======================================================

	ch := 'ش' // rune
	b := byte('A')

	// %c → character
	// %U → Unicode code point format
	fmt.Printf("\nRune char: %c\n", ch)
	fmt.Printf("Rune code: %U\n", ch)

	fmt.Printf("Byte char: %c\n", b)
	fmt.Printf("Byte code: %U\n", b)

	// ======================================================
	//  SCANNING INPUT (OPTIONAL)
	// ======================================================
	// fmt.Scan(&var)
	// fmt.Scanln(&var)
	// fmt.Scanf("%d", &var)
	//
	// These read values from standard input.
	//
	// Example (commented to avoid blocking):
	//
	// var input string
	// fmt.Print("Enter your name: ")
	// fmt.Scanln(&input)
	// fmt.Println("You entered:", input)

	// ======================================================
	//  FMT SUMMARY
	// ======================================================
	// Print     → prints no newline
	// Println   → prints newline
	// Printf    → formatted print
	// Sprint*   → returns string instead of printing
	// Format verbs give massive control (types, width, precision)
	// %v / %+v / %#v are extremely useful for debugging
}
