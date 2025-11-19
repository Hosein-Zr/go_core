package modules

import (
	"fmt"
)

// ======================================================
//  WHAT IS AN INTERFACE?
// ======================================================
//
// An interface is a TYPE that defines a set of METHOD SIGNATURES.
// Any type that implements those methods AUTOMATICALLY satisfies
// the interface (no "implements" keyword like Java / C#).
//
// Go uses **implicit implementation**.
//
// Example:
//   type Speaker interface {
//       Speak()
//   }
//
// Any type with a Speak() method becomes a Speaker.
//
// ======================================================


// Define an interface
type Speaker interface {
	Speak()
}

// Define another interface
type Walker interface {
	Walk()
}


// ======================================================
//  TYPES IMPLEMENTING INTERFACES
// ======================================================


// Person has a Speak() method → it satisfies Speaker automatically.
func (p Person) Speak() {
	fmt.Println(p.Name, "says: Hello!")
}

// Person has a Walk() method → it satisfies Walker also.
func (p Person) Walk() {
	fmt.Println(p.Name, "is walking.")
}


// Another struct type
type Dog struct {
	Name string
}

// Dog also has Speak() → it satisfies Speaker.
func (d Dog) Speak() {
	fmt.Println(d.Name, "barks: Woof!")
}


// ======================================================
//  INTERFACE VALUES
// ======================================================
//
// An interface value contains:
//   - a concrete type
//   - a value of that concrete type
//
// conceptually: (type, value)
//


// ======================================================
//  FUNCTION USING INTERFACE
// ======================================================
//
// We can write functions that accept ANY type that satisfies the interface.
//

func makeItSpeak(s Speaker) {
	fmt.Print("makeItSpeak → ")
	s.Speak()
}

// ======================================================
//  EMPTY INTERFACE
// ======================================================
//
// interface{} means "ANY TYPE"
// It is similar to "any" or "Object" in other languages.
//


// ======================================================
//  TYPE ASSERTION
// ======================================================
//
// Used to get the concrete type from an interface value.
//


// ======================================================
//  INTERFACE EMBEDDING
// ======================================================
//
// You can combine multiple interfaces into a bigger one.
//

type SpeakerWalker interface {
	Speaker
	Walker
}


// ======================================================
//  MAIN FUNCTION — USING EVERYTHING
// ======================================================

func InterfaceGolang() {

	p := Person{Name: "Alice"}
	d := Dog{Name: "Rex"}

	// Both Person and Dog satisfy Speaker
	makeItSpeak(p)
	makeItSpeak(d)

	// Person also satisfies Walker
	p.Walk()

	// Using interface variable directly
	var s Speaker

	s = p
	s.Speak()

	s = d
	s.Speak()

	// ------------------------------------------
	// EMPTY INTERFACE (holds ANY type)
	// ------------------------------------------

	var any interface{}

	any = 123
	fmt.Println("\nEmpty interface holding int:", any)

	any = "Hello"
	fmt.Println("Empty interface holding string:", any)

	any = p
	fmt.Println("Empty interface holding struct:", any)

	// ------------------------------------------
	// TYPE ASSERTION
	// ------------------------------------------

	// Get the concrete type back
	val, ok := any.(Person)
	if ok {
		fmt.Println("\nType assertion successful → Person name is:", val.Name)
	}

	// ------------------------------------------
	// TYPE SWITCH
	// ------------------------------------------

	// Also used to detect actual type inside interface{}
	fmt.Println("\nType switch example:")

	switch v := any.(type) {
	case Person:
		fmt.Println("any contains a Person named:", v.Name)
	case int:
		fmt.Println("any contains an int")
	default:
		fmt.Println("unknown type")
	}

	// ------------------------------------------
	// INTERFACE EMBEDDING
	// ------------------------------------------

	var sw SpeakerWalker = p // Person implements both Speak() & Walk()
	sw.Speak()
	sw.Walk()
}
