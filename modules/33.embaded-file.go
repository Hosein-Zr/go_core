// embed_tutorial.go
//
// Teaching-oriented explanation of the Go "embed" directive.
// This file demonstrates:
//
//   - What the `embed` directive does
//   - Embedding single files, multiple files, entire directories
//   - Using embed.FS to read embedded files
//   - Backend use cases (templates, migrations, configs, assets)
//   - Best practices (file size, memory, security)
//   - When NOT to use embed
//
// Go Version Requirement: GO 1.16+
// --------------------------------------------------------------

package modules

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
)

// --------------------------------------------------------------
// 1) EMBEDDING A SINGLE FILE
// --------------------------------------------------------------
// The directive //go:embed must be placed **immediately above** the variable.
//
// The file is embedded at compile-time into your binary.
// This means:
//
//  - No need to ship external files.
//  - No dependency on file paths on the server.
//  - Perfect for config files and templates.
//
// NOTE: Variable type must be string OR []byte OR embed.FS
// --------------------------------------------------------------

// go:embed config.txt
var singleFile string

// --------------------------------------------------------------
// 2) EMBEDDING MULTIPLE FILES
// --------------------------------------------------------------
// Supports file lists or wildcards.
// Stored as []byte or string.
// --------------------------------------------------------------

// go:embed VERSION.txt banner.txt
var multiFile embed.FS

// --------------------------------------------------------------
// 3) EMBEDDING AN ENTIRE DIRECTORY
// --------------------------------------------------------------
// Perfect for embedding static assets:
// - HTML templates
// - SQL migrations
// - Email templates
// - Public assets
//
// Pattern: //go:embed templates/*
// --------------------------------------------------------------

// go:embed templates/*
var templateFS embed.FS

// --------------------------------------------------------------
// 4) BACKEND USE CASES
// --------------------------------------------------------------
// Embedding SQL migrations
// --------------------------------------------------------------

// go:embed migrations/*.sql
var migrationFS embed.FS

// Embedding static public files (SPA frontend, icons, CSS)
// go:embed public/*
var publicFS embed.FS

// --------------------------------------------------------------
// 5) RUN EXAMPLE
// --------------------------------------------------------------
func EmbadedGolang() {
	fmt.Println("======== EMBED DEMO ========")

	// ------------------------
	// SINGLE FILE
	// ------------------------
	fmt.Println("\n--- Single File: config.txt ---")
	fmt.Println(singleFile) // prints the embedded content

	// ------------------------
	// MULTI-FILE (FS)
	// ------------------------
	fmt.Println("\n--- Reading multi embedded files ---")
	printFileFromFS(multiFile, "VERSION.txt")
	printFileFromFS(multiFile, "banner.txt")

	// ------------------------
	// TEMPLATE DIRECTORY
	// ------------------------
	fmt.Println("\n--- Listing template directory ---")
	listDir(templateFS, "templates")

	// ------------------------
	// MIGRATIONS (backend)
	// ------------------------
	fmt.Println("\n--- SQL Migrations ---")
	listDir(migrationFS, "migrations")

	// ------------------------
	// PUBLIC ASSETS
	// ------------------------
	fmt.Println("\n--- Public Assets ---")
	listDir(publicFS, "public")
}

// --------------------------------------------------------------
// Helpers
// --------------------------------------------------------------
func printFileFromFS(f embed.FS, name string) {
	data, err := f.ReadFile(name)
	if err != nil {
		log.Println("Error reading:", err)
		return
	}
	fmt.Printf("[%s]\n%s\n", name, data)
}

func listDir(f embed.FS, path string) {
	items, err := fs.ReadDir(f, path)
	if err != nil {
		log.Println("Failed to read directory:", err)
		return
	}
	for _, item := range items {
		fmt.Println(" -", item.Name())
	}
}

/*
=====================================================================
EXPLANATION OF EVERYTHING ABOVE
=====================================================================

WHAT IS EMBED?
--------------
`embed` lets you embed external files into your Go binary at compile time.
This removes the need to ship extra files alongside your executable.


WHY BACKEND DEVELOPERS USE IT?
-------------------------------
- Ship a single binary → no file synchronization problems
- Embed SQL migrations → easy deployment on servers
- Embed templates → no missing file errors
- Embed configuration defaults
- Embed static assets for small dashboards or admin panels
- Perfect for serverless, Docker, microservices


RULES OF EMBED
--------------
- Must import: "embed"
- Directive must be EXACTLY one line above variable
- Allowed variable types: string, []byte, or embed.FS
- Paths are relative to the file where //go:embed is defined
- Compile-time only (files must exist before building)


BEST PRACTICES
--------------
✔ Keep embedded files small (<5–10 MB total)
✔ Use embed.FS for multiple files
✔ Use directory embedding for templates/migrations
✔ Make embedded config files read-only
✔ Use consistent project structure:
    /templates
    /migrations
    /public
    /configs

WHEN NOT TO USE EMBED
----------------------
❌ Large files (videos, images, multi-GB assets)
❌ User uploads
❌ Dynamic content (embed is compile-time only)
❌ Anything that might change without recompiling
❌ Secrets (NEVER embed secrets — too easy to leak)

PLATFORM BENEFITS
------------------
✔ Works equally well on all OSes
✔ No need to change file paths in Windows/Linux
✔ Great for Docker (single portable binary)
✔ Simplifies CI/CD deployment

REAL BACKEND EXAMPLES
---------------------
- embed migrations/*.sql → apply using golang-migrate or goose
- embed templates/*.html → html/template or echo.GT
- embed public/* → http.FileServer(embed.FS)
- embed queries → SQLC uses embed for query files
- embed default config → fallback when no file exists

=====================================================================
*/
 