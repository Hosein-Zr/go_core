package modules

func Closures()  {
	//  there there are roles of closures in go programming language
	// closures means a function value that references variables from outside its body.
	// The function may access and assign to the referenced variables;
	// in this sense the function is "bound" to the variables.
	//
	// Closures are often used for:
	// 1. Data Encapsulation
	// 2. Function Factories
	// 3. Maintaining State in Goroutines

	// The inner function remembers the variable count
	// Even after the outer function has finished executing
	// So every call to counter() keeps using the same count


// Closures are better when you want:
// private internal state
// simple syntax
// no boilerplate
// no exporting variables
// encapsulation like in OOP classes

	// Example 1: Data Encapsulation
	counter := func() func() int {
		count := 0
		return func() int {
			count++
			return count
		}
	}()

	println("Counter:", counter()) // Output: Counter: 1
	println("Counter:", counter()) // Output: Counter: 2

	// Example 2: Function Factory
	multiplier := func(factor int) func(int) int {
		return func(x int) int {
			return x * factor
		}
	}

	double := multiplier(2)
	triple := multiplier(3)
	println("Double 5:", double(5)) // Output: Double 5: 10	
	println("Triple 5:", triple(5)) // Output: Triple 5: 15

	// Example 3: Maintaining State in Goroutines
	startWorker := func() func(int) {
		taskID := 0
		return func(task int) {
			taskID++
			println("Worker processing task", task, "with internal ID", taskID)
		}
	}

	worker := startWorker()
	worker(1) // Output: Worker processing task 1 with internal ID 1
	worker(2) // Output: Worker processing task 2 with internal ID 2
}