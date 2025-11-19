package modules

import (
	"errors"
	"fmt"
)


// ======================================================
//  WHAT IS AN ERROR IN GO?
// ======================================================
//
// In Go, error handling is SIMPLE and EXPLICIT.
//
// The 'error' type is just an interface:
//
//     type error interface {
//         Error() string
//     }
//
// Any type that has an Error() string method becomes an error.
//


// ======================================================
//  1. CREATING BASIC ERRORS
// ======================================================

func basicErrorExample() error {

	// Simple error creation
	return errors.New("something went wrong")
}


// ======================================================
//  2. fmt.Errorf — FORMATTED ERRORS
// ======================================================
// fmt.Errorf allows adding variables into an error message.
//

func formattedErrorExample(username string) error {
	if username == "" {
		return fmt.Errorf("invalid username: '%s'", username)
	}
	return nil
}


// ======================================================
//  3. ERROR WRAPPING (%w)
// ======================================================
//
// %w allows wrapping one error inside another error.
// This keeps the ORIGINAL error for inspection.
//

func wrappedErrorExample() error {
	baseErr := errors.New("database connection failed")

	// Wrap the base error inside a new error
	return fmt.Errorf("user service failed: %w", baseErr)
}


// ======================================================
//  4. UNWRAPPING & CHECKING ERRORS
// ======================================================
//
// errors.Is(err, target)
//    Checks if err is or wraps 'target'.
//
// errors.Unwrap(err)
//    Returns the inner error.
//

var ErrNotFound = errors.New("not found") // sentinel error

func findUser(id int) (string, error) {
	if id == 0 {
		return "", ErrNotFound
	}
	return "Alice", nil
}


// ======================================================
//  5. CUSTOM ERROR TYPE
// ======================================================
//
// Create your own struct to represent richer errors.
//

type ValidationError struct {
	Field string
	Msg   string
}

// Implement Error() method → now ValidationError is an error.
func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error in field '%s': %s", e.Field, e.Msg)
}

func validateAge(age int) error {
	if age < 0 {
		return ValidationError{Field: "age", Msg: "cannot be negative"}
	}
	return nil
}


// ======================================================
//  6. PANIC VS ERROR
// ======================================================
//
// panic → program stops (like exception)
// error → expected issue, should return normally
//
// RULE:
// Use panic ONLY for:
//   - programmer mistakes
//   - impossible states
//   - fatal errors during initialization
//

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}


// ======================================================
//  MAIN (RUN EVERYTHING)
// ======================================================

func ErrorGolang() {

	fmt.Println("========== BASIC ERROR ==========")

	err := basicErrorExample()
	fmt.Println("basicErrorExample →", err)


	fmt.Println("\n========== FORMATTED ERROR ==========")

	err = formattedErrorExample("")
	fmt.Println("formattedErrorExample →", err)


	fmt.Println("\n========== WRAPPED ERROR ==========")

	err = wrappedErrorExample()
	fmt.Println("wrappedErrorExample →", err)

	// Get the inner error
	fmt.Println("Unwrapped →", errors.Unwrap(err))


	fmt.Println("\n========== CHECKING ERRORS (errors.Is) ==========")

	user, err := findUser(0)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("User not found error detected!")
	} else {
		fmt.Println("User:", user)
	}


	fmt.Println("\n========== CUSTOM ERROR TYPE ==========")

	err = validateAge(-5)

	// Type assertion: find exact error type
	if ve, ok := err.(ValidationError); ok {
		fmt.Println("Custom validation error caught →", ve)
		fmt.Println("Field with issue:", ve.Field)
	}


	fmt.Println("\n========== PANIC VS ERROR ==========")

	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("Error while dividing:", err)
	} else {
		fmt.Println("Result:", result)
	}

	fmt.Println("\nProgram completed normally.")
}
