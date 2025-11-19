package modules;
func Pointers()  {
	// ********** Pointers are variables that store the memory address of another variable. then poiners are memory address holders. 
	// They allow for direct memory access and manipulation, which can lead to more efficient code.

	// Declaring a pointer
	var p *int

	// Assigning the address of a variable to a pointer
	x := 42
	p = &x // *& operator gives the address of x


	// *Dereferencing a pointer to access the value it points to
	println("Value of x via pointer p:", *p) // * operator dereferences the pointer

	// Modifying the value at the memory address via the pointer
	*p = 100
	println("New value of x after modifying via pointer p:", x)

	// Pointers and Functions
	// Passing a pointer to a function allows the function to modify the original variable
	increment := func(n *int) {
		*n++ // Increment the value at the address n points to
	}

	increment(&x) // Pass the address of x
	println("Value of x after incrementing via function:", x)

	// Pointers to Structs
	type Person struct {
		Name string
		Age  int
	}

	person := Person{Name: "Alice", Age: 30}
	personPtr := &person // Pointer to struct

	// Modifying struct fields via pointer
	personPtr.Age = 31
	println("Person's new age via pointer:", person.Age)

	// Nil Pointers
	var nilPtr *int
	if nilPtr == nil {
		println("nilPtr is a nil pointer")
	}

	// Pointer Arithmetic is not allowed in Go, unlike languages like C/C++
}