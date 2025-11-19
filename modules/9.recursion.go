package modules

func Recursion()  {
	// recursion is a programming technique where a function calls itself in order to solve a problem.
	// A recursive function typically has two main components:
	// 1. Base Case: This is the condition under which the function stops calling itself, preventing infinite loops.
	// 2. Recursive Case: This is where the function calls itself with modified arguments, gradually approaching the base case.

	// Example 1: Factorial Calculation
	var factorial func(n int) int
	factorial = func(n int) int {
		if n == 0 { // Base case
			return 1
		}
		return n * factorial(n-1) // Recursive case
	}

	println("Factorial of 5:", factorial(5)) // Output: Factorial of 5: 120

	// Example 2: Fibonacci Sequence
	var fibonacci func(n int) int
	fibonacci = func(n int) int {
		if n <= 1 { // Base case
			return n
		}
		return fibonacci(n-1) + fibonacci(n-2) // Recursive case
	}

	println("Fibonacci of 7:", fibonacci(7)) // Output: Fibonacci of 7: 13

	// Example 3: Sum of Array Elements
	var sumArray func(arr []int, index int) int
	sumArray = func(arr []int, index int) int {
		if index >= len(arr) { // Base case
			return 0
		}
		return arr[index] + sumArray(arr, index+1) // Recursive case
	}

	numbers := []int{1, 2, 3, 4, 5}
	println("Sum of array elements:", sumArray(numbers, 0)) // Output: Sum of array elements: 15
}