package modules

import (
	"fmt"
	"strconv"
	"strings"
)


// ======================================================
//  NUMBER PARSING IN GO (strconv package)
// ======================================================
//
// Go does NOT automatically convert strings to numbers.
// You MUST use strconv package:
//     strconv.Atoi           → string → int
//     strconv.ParseInt       → string → int64 (base supported)
//     strconv.ParseUint      → string → uint64
//     strconv.ParseFloat     → string → float64
//
// And you ALWAYS get (value, error).
//
// This file explains ALL of them clearly.
//


func NumberParsingGolang() {

	// ======================================================
	// 1. PARSE STRING → INT (MOST COMMON)
	// ======================================================

	// Atoi = "ASCII to integer"
	i, err := strconv.Atoi("123")
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Atoi result:", i) // 123



	// ======================================================
	// 2. PARSE STRING → INT64 WITH BASE (BINARY, HEX, ETC.)
	// ======================================================

	// ParseInt(value, base, bitSize)
	// base = 10 (decimal), 2 (binary), 16 (hex) ...
	// bitSize = 8,16,32,64

	hexVal, err := strconv.ParseInt("FF", 16, 64)
	fmt.Println("Hex FF →", hexVal) // 255

	binVal, _ := strconv.ParseInt("1011", 2, 64)
	fmt.Println("Binary 1011 →", binVal) // 11



	// ======================================================
	// 3. PARSE STRING → UINT (UNSIGNED INT)
	// ======================================================

	u, err := strconv.ParseUint("42", 10, 32)
	fmt.Println("Uint:", u) // 42



	// ======================================================
	// 4. PARSE STRING → FLOAT
	// ======================================================

	f, err := strconv.ParseFloat("3.14159", 64)
	fmt.Println("Float:", f) // 3.14159



	// ======================================================
	// 5. TRIM STRING BEFORE PARSING
	// ======================================================

	trimmed := strings.TrimSpace("   200  ")
	num, _ := strconv.Atoi(trimmed)
	fmt.Println("Trimmed parse:", num) // 200



	// ======================================================
	// 6. REMOVE COMMAS IN NUMBERS (e.g. "1,234.56")
	// ======================================================

	withCommas := "1,234,567.89"
	clean := strings.ReplaceAll(withCommas, ",", "")

	f2, _ := strconv.ParseFloat(clean, 64)
	fmt.Println("Parsed comma number:", f2) // 1234567.89



	// ======================================================
	// 7. DETECT INT OR FLOAT AND PARSE AUTOMATICALLY
	// ======================================================

	value := "12.4"

	if strings.Contains(value, ".") {
		ff, _ := strconv.ParseFloat(value, 64)
		fmt.Println("Auto-detected float:", ff)
	} else {
		ii, _ := strconv.Atoi(value)
		fmt.Println("Auto-detected int:", ii)
	}



	// ======================================================
	// 8. STRING → BOOL
	// ======================================================
	//
	// Accepts:
	//   "1", "t", "true", "True", "TRUE"  → true
	//   "0", "f", "false", "False"        → false

	b, _ := strconv.ParseBool("true")
	fmt.Println("Bool:", b)



	// ======================================================
	// 9. NUMBER → STRING
	// ======================================================

	s1 := strconv.Itoa(100)
	fmt.Println("Int to string:", s1) // "100"

	s2 := strconv.FormatFloat(3.14, 'f', -1, 64)
	fmt.Println("Float to string:", s2) // "3.14"



	// ======================================================
	// 10. INT → STRING (ANY BASE)
	// ======================================================

	hexStr := strconv.FormatInt(255, 16)
	fmt.Println("255 to hex:", hexStr) // "ff"

	binStr := strconv.FormatInt(10, 2)
	fmt.Println("10 to binary:", binStr) // "1010"
}
