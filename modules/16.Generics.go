package modules

import (
	"fmt"
)

// ============================================================
//  WHAT ARE GENERICS?
// ============================================================
//
// Generics allow us to write functions and types that work with
// ANY data type while still keeping type safety.
//
// Syntax:
//    func Name[T any](param T) T {...}
//
// T = type parameter
// any = constraint (means any type is allowed)
//
// ============================================================

// ============================================================
//  GENERIC FUNCTION (simple example)
// ============================================================

// Identity function returns exactly what you give it.
// T can be int, string, float, struct, anything.
func Identity[T any](value T) T {
	return value
}

// ============================================================
//  GENERIC FUNCTION WITH MULTIPLE TYPE PARAMETERS
// ============================================================

func Pair[A any, B any](a A, b B) (A, B) {
	return a, b
}

// ============================================================
//  BUILT-IN CONSTRAINTS
// ============================================================
//
// Go includes several predeclared constraints:
//
// - any
// - comparable    → type supports == and !=
// - ~int / ~string → type set using underlying type
//

// Only comparable types allowed (can compare using ==)
func AreEqual[T comparable](a, b T) bool {
	return a == b
}

// ============================================================
//  GENERIC TYPE (STRUCT)
// ============================================================

type Box[T any] struct {
	Value T
}

// Method on generic type
func (b Box[T]) Get() T {
	return b.Value
}

// ============================================================
//  TYPE SETS (UNION TYPES)
// ============================================================
// You can define custom constraints using type sets:
//
// Example: Numeric types
//

// constraint for numeric types
type Number interface {
	~int | ~float64 | ~float32 | ~int32 | ~int64
}

// Generic add function for numbers only
func Add[T Number](a, b T) T {
	return a + b
}

// ============================================================
//  GENERIC SLICE FUNCTION
// ============================================================

// Works with any type T
func First[T any](items []T) T {
	return items[0]
}

// Filter function using constraint
func Filter[T any](items []T, predicate func(T) bool) []T {
	result := []T{}
	for _, v := range items {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// ============================================================
//  REAL-WORLD USE CASE: GENERIC REPOSITORY PATTERN
// ============================================================

// Model entity
type User struct {
	ID   int
	Name string
}

// Constraint: all entities must have an ID field
type Entity interface {
	// ~User // means ANY type whose underlying type is User
}

// Generic repository
type Repository[T Entity] struct {
	data []T
}

func (r *Repository[T]) Add(item T) {
	r.data = append(r.data, item)
}

func (r *Repository[T]) GetAll() []T {
	return r.data
}

// ============================================================
//  MAIN FUNCTION — USING EVERYTHING
// ============================================================

func Generics() {

	// -----------------------------------------
	// Simple generic function
	// -----------------------------------------
	// fmt.Println("Identity int:", Identity)
	fmt.Println("Identity string:", Identity[string]("Hello"))

	// -----------------------------------------
	// Multiple type parameters
	// -----------------------------------------
	a, b := Pair[int, string](10, "Hello")
	fmt.Println("\nPair:", a, b)

	// -----------------------------------------
	// Built-in comparable constraint
	// -----------------------------------------
	fmt.Println("AreEqual:", AreEqual[int](5, 5))
	fmt.Println("AreEqual:", AreEqual[string]("A", "B"))

	// -----------------------------------------
	// Generic struct (Box[T])
	// -----------------------------------------
	intBox := Box[int]{Value: 42}
	strBox := Box[string]{Value: "Generics!"}

	fmt.Println("\nBox int:", intBox.Get())
	fmt.Println("Box string:", strBox.Get())

	// -----------------------------------------
	// Type set: Number (union types)
	// -----------------------------------------
	fmt.Println("\nAdd int:", Add[int](10, 20))
	fmt.Println("Add float:", Add[float64](2.5, 3.5))

	// -----------------------------------------
	// Generic slice functions
	// -----------------------------------------
	names := []string{"Alice", "Bob", "Charlie"}
	fmt.Println("\nFirst:", First[string](names))

	// Filter: keep only names with length > 3
	filtered := Filter[string](names, func(s string) bool {
		return len(s) > 3
	})
	fmt.Println("Filtered:", filtered)

	// -----------------------------------------
	// Generic Repository (real-world example)
	// -----------------------------------------
	userRepo := Repository[User]{}

	userRepo.Add(User{ID: 1, Name: "Habib"})
	userRepo.Add(User{ID: 2, Name: "Sara"})

	fmt.Println("\nUser repository:", userRepo.GetAll())
}
