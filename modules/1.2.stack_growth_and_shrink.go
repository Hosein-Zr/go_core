

package modules

import (
    "fmt"  // for printing the recursion depth
)

// StackDemo is the entry point called from main.go.
// This function will trigger deep recursion to force stack growth.
func StackDemo() {
    fmt.Println("=== Stack Growth Demo ===")

    // Call recursive function starting from depth = 1.
    // Each deeper call pushes more stack frames.
    deep(1)

    fmt.Println("=== Stack Growth Demo Finished ===")
}

// deep is a recursive function used to force stack growth.
// It takes current recursion depth and prints it.
func deep(n int) {

    // Create a 1 KB local variable.
    // This is placed on the stack frame.
    buf := make([]byte, 1024)

    // Touch the first byte so compiler doesn't optimize it out.
    buf[0] = byte(n)

    // Print the current depth so we can see recursion progression.
    fmt.Println("Depth:", n)

    // Stop recursion after 20 layers.
    // You can increase this (ex: 200, 2000) to force massive stack growth.
    if n < 20 {
        // Recurse with a larger depth.
        // This creates a new stack frame → stack grows.
        deep(n + 1)
    }

    // When function unwinds, frames are removed.
    // Eventually Go may shrink the stack back down.
}
