package modules

import (
	"fmt"
)


// ======================================================
//  DEFINING STRUCTS
// ======================================================

// A struct is a collection of fields (variables grouped together).
// It is used to create custom data types.

type Person struct {
	Name string
	Age  int
	Job  string
}

// Another struct example (nested structs)
type Address struct {
	City   string
	Street string
	Number int
}

// A struct that contains another struct
type Employee struct {
	ID      int
	Details Person   // Embedded struct
	Addr    Address  // Nested struct
}


func StructTypeGolang() {

	// ======================================================
	//  CREATING STRUCT VALUES
	// ======================================================

	// Method 1: Using field names (recommended)
	p1 := Person{
		Name: "Alice",
		Age:  30,
		Job:  "Engineer",
	}

	// Method 2: Without field names (order matters)
	// (Usually avoided because it's easy to break)
	p2 := Person{"Bob", 25, "Doctor"}

	// Method 3: Zero-value struct (fields get zero-values)
	var p3 Person  // All fields start with their zero values: "" and 0

	// Method 4: Using new() — returns a pointer to zero-value struct
	p4 := new(Person) // *Person (pointer)

	fmt.Println("Person 1:", p1)
	fmt.Println("Person 2:", p2)
	fmt.Println("Person 3:", p3)
	fmt.Println("Person 4 pointer:", p4)
	fmt.Println("Person 4 value:", *p4)

	// ======================================================
	//  MODIFYING STRUCT FIELDS
	// ======================================================

	// Direct modification
	p1.Age = 31

	// Modifying through pointer
	pPtr := &p1
	pPtr.Job = "Senior Engineer"

	fmt.Println("\nModified Person 1:", p1)

	// ======================================================
	//  ACCESSING STRUCT FIELDS
	// ======================================================

	fmt.Println("\nName:", p1.Name)
	fmt.Println("Age:", p1.Age)
	fmt.Println("Job:", p1.Job)

	// ======================================================
	//  NESTED STRUCTS
	// ======================================================

	emp := Employee{
		ID: 1,
		Details: Person{
			Name: "Charlie",
			Age:  40,
			Job:  "Manager",
		},
		Addr: Address{
			City:   "Tehran",
			Street: "Azadi",
			Number: 10,
		},
	}

	fmt.Println("\nEmployee:", emp)
	fmt.Println("Employee City:", emp.Addr.City)
	fmt.Println("Employee Name:", emp.Details.Name)

	// ======================================================
	//  ANONYMOUS STRUCT
	// ======================================================
	// A struct without a name (useful for one-time data)

	car := struct {
		Brand string
		Year  int
	}{
		Brand: "Toyota",
		Year:  2020,
	}

	fmt.Println("\nAnonymous struct:", car)

	// ======================================================
	//  EMBEDDED (ANONYMOUS) FIELDS
	// ======================================================

	// You can embed structs to promote their fields

	type Animal struct {
		Name string
	}

	type Dog struct {
		Animal     // embedded → field promoted
		Breed string
	}

	d := Dog{
		Animal: Animal{Name: "Rex"},
		Breed:  "German Shepherd",
	}

	// Now you can access Name directly (promoted from Animal)
	fmt.Println("\nDog name:", d.Name)
	fmt.Println("Dog breed:", d.Breed)

	// ======================================================
	//  STRUCT METHODS
	// ======================================================
	// You can attach methods to struct types

	// Method with value receiver
	// (makes a COPY of struct)
	p1.sayHello()

	// Method with pointer receiver
	// (modifies original struct)
	p1.increaseAge(1)
	fmt.Println("Person after increaseAge():", p1)

	// ======================================================
	//  COMPARING STRUCTS
	// ======================================================
	// Structs are comparable ONLY if all fields are comparable.

	pA := Person{Name: "Ali", Age: 20, Job: "Teacher"}
	pB := Person{Name: "Ali", Age: 20, Job: "Teacher"}

	fmt.Println("\nStructs equal:", pA == pB) // true

	// ======================================================
	//  STRUCT VS MAP (IMPORTANT)
	// ======================================================
	// struct → fixed shape, compile-time type-safe, fast
	// map    → dynamic, flexible but slower

	// Example map:
	user := map[string]interface{}{
		"name": "Habib",
		"age":  28,
	}

	fmt.Println("\nMap example:", user)

	// Example struct:
	userStruct := struct {
		Name string
		Age  int
	}{
		Name: "Habib",
		Age:  28,
	}

	fmt.Println("Struct example:", userStruct)
}


// ======================================================
//  METHODS ON STRUCT
// ======================================================

// Value receiver (copy)
func (p Person) sayHello() {
	fmt.Println("\nHello! My name is", p.Name)
}

// Pointer receiver (modifies original)
func (p *Person) increaseAge(amount int) {
	p.Age += amount
}
