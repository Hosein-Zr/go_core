package modules

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func FilePathGolang() {

	// ------------------------------------------------------------
	// 1) BASIC JOINING OF PATHS
	// ------------------------------------------------------------
	// filepath.Join creates OS-safe paths
	// Windows → "uploads\\images\\avatar.png"
	// Linux   → "uploads/images/avatar.png"
	userUploads := filepath.Join("uploads", "images", "avatar.png")
	fmt.Println("Joined path:", userUploads)

	// ------------------------------------------------------------
	// 2) CLEANING PATHS
	// ------------------------------------------------------------
	// filepath.Clean removes "..", extra "/", etc.
	dirty := "uploads/////images/../images/avatar.png"
	clean := filepath.Clean(dirty)
	fmt.Println("Clean path:", clean)

	// ------------------------------------------------------------
	// 3) ABSOLUTE PATHS (Convert relative → real full path)
	// ------------------------------------------------------------
	abs, err := filepath.Abs(userUploads)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Absolute path:", abs)

	// ------------------------------------------------------------
	// 4) GETTING DIRECTORY & FILENAME
	// ------------------------------------------------------------
	dir := filepath.Dir(abs)
	file := filepath.Base(abs)
	ext  := filepath.Ext(abs)
	fmt.Println("Dir:", dir)
	fmt.Println("File:", file)
	fmt.Println("Ext:", ext)

	// ------------------------------------------------------------
	// 5) WALKING DIRECTORIES  (ESSENTIAL FOR BACKENDS)
	// ------------------------------------------------------------
	// Example: scanning a folder for uploaded files, media, logs, cache
	fmt.Println("\nWalking directory (uploads):")

	filepath.Walk("uploads", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err 
		}
		fmt.Println("  →", path)
		return nil
	})

	// ------------------------------------------------------------
	// 6) MATCHING FILES WITH GLOB
	// ------------------------------------------------------------
	// Very useful for:
	// - auto-loading templates (*.html)
	// - loading migrations (*.sql)
	// - finding cache files (*.tmp)
	fmt.Println("\nGlob matching (*.png inside uploads/images):")

	matches, _ := filepath.Glob("uploads/images/*.png")
	for _, m := range matches {
		fmt.Println("  Found:", m)
	}

	// ------------------------------------------------------------
	// 7) SECURE FILEPATH HANDLING (VERY IMPORTANT)
	// ------------------------------------------------------------
	// filepath.Clean helps reduce security issues,
	// but is NOT enough for user-controlled paths.
	//
	// Example of a dangerous input:
	userInput := "../../etc/passwd"
	safeBase := "uploads"

	// ALWAYS re-construct path using Join + Clean
	safePath := filepath.Join(safeBase, filepath.Clean(userInput))

	fmt.Println("\nUser input sanitized:", safePath)

	// ------------------------------------------------------------
	// 8) ADVANCED USE CASE — RESOLVING REAL PATHS
	// ------------------------------------------------------------
	// Example:
	// In backend microservices you often:
	//  - resolve template directories
	//  - resolve config directories relative to a project root
	//  - resolve storage roots
	realPath, err := filepath.EvalSymlinks(abs)
	if err == nil {
		fmt.Println("Real resolved path:", realPath)
	}

	// ------------------------------------------------------------
	// 9) ADVANCED USE CASE — BUILDING FILE STORAGE STRUCTURE
	// ------------------------------------------------------------
	// Backend example:
	// Your system stores user files using year/month/day folders:
	userID := "12345"
	filename := "profile.png"

	storagePath := filepath.Join(
		"storage",
		"users",
		userID,
		"images",
		filename,
	)
	fmt.Println("\nBackend storage path:", storagePath)

	// ------------------------------------------------------------
	// 10) WHERE YOU SHOULD *NOT* USE FILEPATH
	// ------------------------------------------------------------
	// ❌ DO NOT USE FILEPATH FOR URLS
	// filepath.Join("https://api.com", "users")
	// becomes: "https:/api.com/users" → WRONG
	//
	// ❌ DO NOT TRUST USER INPUT DIRECTLY
	// Never do this:
	//   userFile := filepath.Join("uploads", userProvidedPath)
	//
	// They can inject:  "../../etc/shadow"
	//
	// ❌ DO NOT USE FILEPATH FOR NETWORK PATHS
	// Not suitable for:
	//   s3://bucket/file
	//   gs://path/to/file
	//
	// ❌ DO NOT USE FILEPATH TO CONCATENATE UNIX COMMANDS
	// It's for filesystem paths ONLY.
}
