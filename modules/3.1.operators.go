
package modules

import (
    "fmt"
)

// OperatorsAdvancedDemo demonstrates comparison,
// logical, and bitwise operators in Go.
// All important lines have inline comments for clarity.
func OperatorsAdvancedDemo() {
    fmt.Println("=== Advanced Go Operators Demo ===")

    // ----------------------------------------------------
    // 1. COMPARISON OPERATORS
    // ----------------------------------------------------

    a := 10        // define variable a
    b := 20        // define variable b

    fmt.Println("a == b :", a == b) // false, 10 is not equal to 20
    fmt.Println("a != b :", a != b) // true, they differ
    fmt.Println("a < b  :", a < b)  // true
    fmt.Println("a <= b :", a <= b) // true
    fmt.Println("a > b  :", a > b)  // false
    fmt.Println("a >= b :", a >= b) // false

    // ----------------------------------------------------
    // 2. LOGICAL (BOOLEAN) OPERATORS
    // ----------------------------------------------------

    x := true
    y := false

    fmt.Println("x && y =", x && y) // AND: true && false = false
    fmt.Println("x || y =", x || y) // OR : true || false = true
    fmt.Println("!x     =", !x)     // NOT: !true = false

    // Short-circuit example:
    // Here `false && something()` will NOT call the function.
    if false && debugPrint() {
        fmt.Println("This line is never printed")
    }

    // ----------------------------------------------------
    // 3. BITWISE OPERATORS
    // ----------------------------------------------------

    p := 6 // binary: 110
    q := 3 // binary: 011

    // AND: only bits that are 1 in both operands stay 1.
    fmt.Println("p & q  =", p & q) // 2 (010)

    // OR: bits that are 1 in either operand.
    fmt.Println("p | q  =", p | q) // 7 (111)

    // XOR: bits that differ become 1.
    fmt.Println("p ^ q  =", p ^ q) // 5 (101)

    // AND NOT: clear bits of p where q has 1.
    fmt.Println("p &^ q =", p &^ q) // 4 (100)

    // Shifts:
    fmt.Println("p << 1 =", p << 1) // 12 (1100)
    fmt.Println("p >> 1 =", p >> 1) // 3  (011)

    fmt.Println("=== Demo Finished ===")
}

// debugPrint shows short-circuiting behavior.
// If logical operator prevents it from running, you will never see this text.
func debugPrint() bool {
    fmt.Println("debugPrint() was called")
    return true
}
