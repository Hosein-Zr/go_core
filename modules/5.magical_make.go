package modules

import (
    "fmt"
)

func MagicalMake() {
    fmt.Println("=== make(), new(), literal — FULL DEMO ===")

    demoMakeSlice()
    demoMakeMap()
    demoMakeChannel()

    demoLiteralSlice()
    demoLiteralMap()
    demoLiteralStruct()
    demoLiteralArray()

    demoNewPointer()

    fmt.Println("\n=== Done ===")
}

// -------------------------------------------------------------
// 1) make() — SLICE
// -------------------------------------------------------------
func demoMakeSlice() {
    fmt.Println("\n--- make() → slice ---")

    // make([]T, len, cap)
    s := make([]int, 0, 5)
    // slice has len=0 cap=5, ready for appending without reallocation
    s = append(s, 10, 20, 30)

    fmt.Println("slice created with make:", s)
    fmt.Println("len:", len(s), "cap:", cap(s))
}

// -------------------------------------------------------------
// 2) make() — MAP
// -------------------------------------------------------------
func demoMakeMap() {
    fmt.Println("\n--- make() → map ---")

    // make(map[key]value, capacity_hint)
    // creates internal hash buckets
    m := make(map[string]int, 10)

    m["x"] = 1
    m["y"] = 2

    fmt.Println("map created with make:", m)
}

// -------------------------------------------------------------
// 3) make() — CHANNEL
// -------------------------------------------------------------
func demoMakeChannel() {
    fmt.Println("\n--- make() → channel ---")

    // make(chan T, buffer_size)
    ch := make(chan string, 2)

    ch <- "hello"
    ch <- "world"

    // receive values
    fmt.Println(<-ch, <-ch)
}

// -------------------------------------------------------------
// 4) Literal syntax — SLICE
// -------------------------------------------------------------
func demoLiteralSlice() {
    fmt.Println("\n--- literal → slice ---")

    // literal syntax is the BEST when values are known
    s := []int{1, 2, 3}

    fmt.Println("slice literal:", s)
}

// -------------------------------------------------------------
// 5) Literal syntax — MAP
// -------------------------------------------------------------
func demoLiteralMap() {
    fmt.Println("\n--- literal → map ---")

    // map literal with predefined keys/values
    m := map[string]int{
        "a": 1,
        "b": 2,
    }

    fmt.Println("map literal:", m)
}

// -------------------------------------------------------------
// 6) Literal syntax — STRUCT
// -------------------------------------------------------------
// type User struct {
//     Name string
//     Age  int
// }

func demoLiteralStruct() {
    fmt.Println("\n--- literal → struct ---")

    // struct literal
    u := User{
        Name: "Ali",
        // Age:  25,
    }

    fmt.Println("struct literal:", u)
}

// -------------------------------------------------------------
// 7) Literal syntax — ARRAY
// -------------------------------------------------------------
func demoLiteralArray() {
    fmt.Println("\n--- literal → array ---")

    // fixed-size array literal
    arr := [3]int{10, 20, 30}

    fmt.Println("array literal:", arr)
}

// -------------------------------------------------------------
// 8) new() — allocate zeroed variable, return POINTER
// -------------------------------------------------------------
func demoNewPointer() {
    fmt.Println("\n--- new() → pointer ---")

    // new(int) allocates an integer *on heap* and returns *pointer to int
    p := new(int)

    // *p is the actual integer
    *p = 42

    fmt.Println("pointer from new():", p)
    fmt.Println("value stored at pointer:", *p)
}

/*
-------------------------------------------------------------
Summary (inside code):

make() is ONLY for:
    - slices
    - maps
    - channels

make() returns the *initialized data structure* (not a pointer):
    slice header + backing array
    map hash table
    channel buffer + sync objects

new() is for:
    - any type
    - allocates zero value and returns *pointer* to it

literal syntax is BEST when:
    - values are known upfront
    - you want the cleanest, fastest initialization

Examples:
    []int{1,2,3}        // slice literal
    map[string]int{"x":1} // map literal
    User{Name:"x"}      // struct literal
    [3]int{1,2,3}       // array literal

-------------------------------------------------------------
*/
