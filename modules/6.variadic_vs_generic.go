package modules

import (
    "fmt"
    "testing"
)

// -------------------------------------------------------------
// 1. GENERIC VERSION (NO BOXING, FAST)
// -------------------------------------------------------------

func PrintGeneric[T any](v T) {
    fmt.Sprint(v) // use Sprint instead of Println to avoid actual I/O
}

// -------------------------------------------------------------
// 2. VARIADIC INTERFACE VERSION (BOXING, SLOWER)
// -------------------------------------------------------------

func Ve(args ...interface{}) {
    fmt.Sprint(args...) // avoid Println for fair comparison
}

// -------------------------------------------------------------
// 3. BENCHMARKS
// -------------------------------------------------------------

func Benchmark_PrintGeneric_Int(b *testing.B) {
    for i := 0; i < b.N; i++ {
        PrintGeneric(42) // no interface conversion
    }
}

func Benchmark_PrintVariadic_Int(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Ve(42) // 42 is boxed into interface{}
    }
}

func Benchmark_PrintGeneric_String(b *testing.B) {
    for i := 0; i < b.N; i++ {
        PrintGeneric("hello")
    }
}

func Benchmark_PrintVariadic_String(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Ve("hello") // string also boxed
    }
}

func Benchmark_PrintGeneric_Struct(b *testing.B) {
    type User struct {
        ID   int
        Name string
    }
    u := User{10, "ali"}

    for i := 0; i < b.N; i++ {
        PrintGeneric(u)
    }
}

func Benchmark_PrintVariadic_Struct(b *testing.B) {
    type User struct {
        ID   int
        Name string
    }
    u := User{10, "ali"}

    for i := 0; i < b.N; i++ {
        Ve(u) // struct boxed into interface{}
    }
}

// -------------------------------------------------------------
// 4. OPTIONAL: baseline benchmark for ZERO overhead
// -------------------------------------------------------------

func BaselineTyped(b *testing.B) {
    for i := 0; i < b.N; i++ {
        _ = 42 // fastest possible path
    }
}
