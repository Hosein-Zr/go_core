package modules

//
// type_conversion.go
//
// This file demonstrates:
//
//   - What type conversion is in Go
//   - Why Go requires explicit conversion
//   - Numeric conversions
//   - String ↔ byte conversions
//   - String ↔ int conversions
//   - Custom defined types
//   - Interface conversions (type assertions)
//   - When NOT to use conversions
//   - Real backend examples
//
// --------------------------------------------------------------

import (
	"fmt"
	"strconv"
)

func TypeConversionGolang() {
	fmt.Println("=== Type Conversion Demo ===")

	// ----------------------------------------------------------
	// 1) Numeric Conversions
	// ----------------------------------------------------------
	fmt.Println("\n#1 Numeric Conversions")

	var x int = 10
	var y float64 = float64(x) // explicit conversion
	fmt.Println("int → float64:", y)

	var z int8 = int8(x) // must fit in range (-128..127)
	fmt.Println("int → int8:", z)

	// ----------------------------------------------------------
	// 2) string ↔ []byte (VERY COMMON IN BACKEND)
	// ----------------------------------------------------------
	fmt.Println("\n#2 String ↔ Byte Slice Conversions")

	s := "hello"
	b := []byte(s)        // string → bytes
	s2 := string(b)       // bytes → string
	fmt.Println("string → []byte → string:", s2)

	// ----------------------------------------------------------
	// 3) string ↔ int (using strconv)
	// ----------------------------------------------------------
	fmt.Println("\n#3 String ↔ Int Conversions")

	str := "123"
	n, _ := strconv.Atoi(str) // string → int
	fmt.Println("string → int:", n)

	str2 := strconv.Itoa(456) // int → string
	fmt.Println("int → string:", str2)

	// ----------------------------------------------------------
	// 4) float ↔ string
	// ----------------------------------------------------------
	fmt.Println("\n#4 Float ↔ String Conversions")

	f := 3.1415
	fs := strconv.FormatFloat(f, 'f', 2, 64) // 2 decimals
	fmt.Println("float → string:", fs)

	f2, _ := strconv.ParseFloat("2.71828", 64)
	fmt.Println("string → float:", f2)

	// ----------------------------------------------------------
	// 5) Custom Type Conversions
	// ----------------------------------------------------------
	fmt.Println("\n#5 Custom Types")

	type UserID int
	var id UserID = 99
	var rawInt int = int(id) // explicit
	fmt.Println("UserID → int:", rawInt)

	// ----------------------------------------------------------
	// 6) Interface Conversions (Type Assertions)
	// ----------------------------------------------------------
	fmt.Println("\n#6 Interface Type Assertions")

	var any interface{} = "hello"

	// convert interface{} → string
	strVal, ok := any.(string)
	if ok {
		fmt.Println("interface{} → string:", strVal)
	}

	// WRONG assertion (will fail)
	_, ok = any.(int)
	fmt.Println("interface{} → int success?", ok)

	// ----------------------------------------------------------
	// 7) When NOT to use conversions (danger)
	// ----------------------------------------------------------
	fmt.Println("\n#7 Dangerous Conversions")

	var big int = 300
	var small int8 = int8(big) // overflow → wraps around
	fmt.Println("300 → int8 (overflow):", small)

	// ----------------------------------------------------------
	// 8) Real Backend Examples
	// ----------------------------------------------------------
	fmt.Println("\n#8 Real Backend Examples")

	// Example A: reading JSON request body into byte slice
	body := []byte(`{"msg":"hello"}`)
	fmt.Println("HTTP body bytes:", body)

	// Example B: converting ID from URL param (string) to int
	urlID := "42"
	intID, _ := strconv.Atoi(urlID)
	fmt.Println("URL param string → int:", intID)

	// Example C: converting []byte message from Kafka
	message := []byte("99")
	orderID, _ := strconv.Atoi(string(message))
	fmt.Println("Kafka message → orderID (int):", orderID)

	fmt.Println("\n=== Done ===")
}

/*
=====================================================================
EXPLANATION
=====================================================================

WHY GO REQUIRES EXPLICIT CONVERSION?
------------------------------------
Go avoids hidden magic. You *must* convert:

    var x int = 10
    var y float64 = x   ❌ invalid
    var y float64 = float64(x)  ✅ correct

This prevents bugs (overflow, precision loss).

NUMERIC CONVERSIONS
-------------------
Explicit and safe only if within range.

    int → float64
    float64 → int
    int → int8

STRING ↔ BYTE SLICE
-------------------
Extremely common in backends.

    []byte(s)     string → bytes
    string(b)     bytes → string

Used for:
- HTTP bodies
- JSON messages
- Kafka/RabbitMQ payloads

STRING ↔ INT (strconv)
----------------------
NEVER use direct cast:

    string(123)    ❌ TERRIBLE (gives '{')

Always use:

    strconv.Atoi()
    strconv.Itoa()

INTERFACE ASSERTIONS
--------------------
interface{} must be asserted:

    v, ok := x.(string)

CUSTOM TYPES
------------
Useful for strong typing:

    type UserID int

DANGEROUS CONVERSIONS
---------------------
Overflow examples:

    int(300) → int8 = 44

REAL BACKEND USE CASES
----------------------
- URL params (string → int)
- JSON body ([]byte → string)
- Kafka messages ([]byte → int)
- DB integer IDs (string → int)

=====================================================================
*/
