package advance
// command_line.go
//
// This file explains command-line argument handling in Go.
// Includes:
//   - os.Args (raw argument slice)
//   - Manual parsing
//   - flag package (recommended)
//   - Default values, usage text
//   - Validation of inputs
//   - Best practices & considerations
//
// You can run it like:
//
//   go run command_line.go start -port=8080 -env=prod
//   go run command_line.go status
//   go run command_line.go help


import (
	"flag"
	"fmt"
	"os"
)

func main() {
	fmt.Println("=== Command Line Demo ===")

	// If no args => show help.
	if len(os.Args) < 2 {
		printGeneralHelp()
		return
	}

	// First argument treated as a subcommand.
	subcommand := os.Args[1]

	switch subcommand {
	case "start":
		handleStart()
	case "status":
		handleStatus()
	case "help":
		printGeneralHelp()
	default:
		fmt.Println("Unknown command:", subcommand)
		printGeneralHelp()
	}
}

//
// ------------------------------------------------------------
// Subcommand: start
// Demonstrates flag package usage.
// ------------------------------------------------------------
// Usage:
//   go run command_line.go start -port=8080 -env=prod
//
func handleStart() {
	// Important:
	// flag.CommandLine operates on os.Args *AFTER* the subcommand.
	// So we create a NEW FlagSet for proper parsing.
	startFlags := flag.NewFlagSet("start", flag.ExitOnError)

	// Define flags.
	port := startFlags.Int("port", 3000, "Port number the server will listen on")
	env := startFlags.String("env", "dev", "Environment: dev | stage | prod")
	debug := startFlags.Bool("debug", false, "Enable debug mode")

	// Parse ONLY args after "start"
	startFlags.Parse(os.Args[2:])

	// Validation
	if *port <= 0 || *port > 65535 {
		fmt.Println("Error: invalid port:", *port)
		return
	}
	if !isValidEnv(*env) {
		fmt.Println("Error: invalid env:", *env)
		return
	}

	fmt.Println("=== Starting Server ===")
	fmt.Println("Port :", *port)
	fmt.Println("Env  :", *env)
	fmt.Println("Debug:", *debug)
	fmt.Println("Remaining non-flag args:", startFlags.Args())
}

//
// ------------------------------------------------------------
// Subcommand: status
// Demonstrates os.Args raw parsing.
// ------------------------------------------------------------
// Usage:
//   go run command_line.go status
//
func handleStatus() {
	fmt.Println("=== Status Command ===")
	fmt.Println("os.Args:", os.Args)
}

//
// ------------------------------------------------------------
// Validate environment flag
// ------------------------------------------------------------
func isValidEnv(env string) bool {
	switch env {
	case "dev", "stage", "prod":
		return true
	}
	return false
}

//
// ------------------------------------------------------------
// General help output
// ------------------------------------------------------------
func printGeneralHelp() {
	fmt.Println("\nCOMMAND LINE TOOL")
	fmt.Println("Usage:")
	fmt.Println("  command_line.go <command> [flags]")
	fmt.Println("\nCommands:")
	fmt.Println("  start        Start the server")
	fmt.Println("  status       Print status info")
	fmt.Println("  help         Show this help screen")
	fmt.Println("\nExamples:")
	fmt.Println("  go run command_line.go start -port=8080 -env=prod -debug")
	fmt.Println("  go run command_line.go status")
	fmt.Println()
}

/*
=====================================================================
DETAILED EXPLANATION (MATCHES THE SLIDE)
=====================================================================

KEY CONCEPTS
------------

1. os.Args slice
   - Raw access to all command-line arguments.
   - os.Args[0] = program name
   - os.Args[1:] = actual arguments

2. Parsing arguments manually
   - Useful for custom behavior.
   - Not recommended for real CLI tools.

3. flag package
   - Standard, recommended for CLI flags.
   - Supports: -port=8080, -env prod, -debug
   - Automatically provides -h / -help output.

4. Default values and usage
   - flag.Int("port", 3000, "port help text")
   - Default values appear in help output.

CONSIDERATIONS
--------------

✔ Order of arguments:
    go run main.go start -port=8080
    "start" is NOT a flag → must be handled manually.

✔ Flag reuse:
    Each subcommand must have its own FlagSet.

✔ Order of flags:
    Go is flexible:
      -port=3000
      -port 3000
    Both work.

✔ Default values:
    Provide reasonable defaults (dev env, port 3000, debug false).

✔ Help output:
    flag package adds "-h" automatically.
    Subcommands should print their own help when needed.

BEST PRACTICES
--------------

✔ Clear documentation:
    Explain every flag using flag.String(..., helpText).

✔ Consistent naming:
    Use lower-case, hyphen-separated:
      -port
      -env
      -debug

✔ Validation:
    Always validate:
      - Port range
      - Unknown env values
      - Missing required flags

=====================================================================
*/
