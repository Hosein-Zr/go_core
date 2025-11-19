package modules
import (
    "fmt"
)

func SliceDefinitionType() {
    fmt.Println("=== Slice Creation Techniques ===")

    literalSyntax()
    makeAndAppend()
    makeAndAssign()

    fmt.Println("\n=== Conclusion ===")
    conclusion()
}

// -------------------------------------------------------------
// 1) Literal Syntax: []int{1,2,3}
// -------------------------------------------------------------
func literalSyntax() {
    fmt.Println("\n--- 1) Literal Syntax ---")

    // This is the slice literal syntax.
    // It is the MOST efficient when you already know the values.
    // Compiler allocates the backing array at COMPILE TIME.
    nums := []int{1, 2, 3}

    // The compiler fills the values directly.
    fmt.Println("Literal:", nums)
}

// -------------------------------------------------------------
// 2) make + append
// -------------------------------------------------------------
func makeAndAppend() {
    fmt.Println("\n--- 2) make() + append ---")

    // Using make to preallocate capacity for performance
    // in scenarios where we will append items dynamically.
    s := make([]int, 0, 3)

    // Append values manually
    // The compiler must run append logic, check capacity, adjust slice header.
    s = append(s, 1)
    s = append(s, 2)
    s = append(s, 3)

    fmt.Println("make+append:", s)
}

// -------------------------------------------------------------
// 3) make + direct index assignment
// -------------------------------------------------------------
func makeAndAssign() {
    fmt.Println("\n--- 3) make() + index assignment ---")

    // Preallocate fixed length because we know exact size.
    s := make([]int, 3)

    // Assign each element manually.
    // This avoids append overhead, but still not as clean/optimal as literal syntax.
    s[0] = 1
    s[1] = 2
    s[2] = 3

    fmt.Println("make+assign:", s)
}

// -------------------------------------------------------------
// Final summary printed as output
// -------------------------------------------------------------
func conclusion() {
    fmt.Println(`
1) Literal syntax ( []int{1,2,3} ):
   - Best when values are known at creation time
   - Compiler optimizes backing array at compile-time
   - CLEANEST and FASTEST

2) make() + append:
   - Best when values come dynamically (loops, DB, network, etc.)
   - Preallocating capacity avoids reallocations
   - Good for performance during dynamic growth

3) make() + assignment:
   - Good when you know exact size but will assign values manually
   - Still less clean than literal syntax
   - Slightly more instructions than literal

BOTTOM LINE:
Use literal syntax when values are fixed.
Use make(cap) when building slices dynamically or for high-performance loops.
`)
}
