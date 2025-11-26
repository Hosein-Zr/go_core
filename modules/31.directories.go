package modules

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func DirectoriesGolang() {

	// ============================================================
	// 1) CREATING DIRECTORIES
	// ============================================================

	// ------------------------------------------------------------
	// os.Mkdir - creates *ONE* directory
	// Requires parent to already exist.
	// ------------------------------------------------------------
	err := os.Mkdir("example", 0755) // rwxr-xr-x
	if err != nil && !os.IsExist(err) {
		log.Fatal("os.Mkdir error:", err)
	}
	fmt.Println("Created directory: example")

	// ------------------------------------------------------------
	// os.MkdirAll - creates nested directories
	// It will create parent folders if they do not exist.
	// ------------------------------------------------------------
	err = os.MkdirAll("example/nested/structure", 0755)
	if err != nil {
		log.Fatal("os.MkdirAll error:", err)
	}
	fmt.Println("Created nested directories: example/nested/structure")

	// ============================================================
	// 2) READING DIRECTORIES (LISTING FILES)
	// ============================================================
	entries, err := os.ReadDir("example")
	if err != nil {
		log.Fatal("os.ReadDir error:", err)
	}

	fmt.Println("\nContents of 'example':")
	for _, entry := range entries {
		infoType := "File"
		if entry.IsDir() {
			infoType = "Directory"
		}
		fmt.Printf(" - %s: %s\n", infoType, entry.Name())
	}

	// ============================================================
	// 3) CHANGING DIRECTORIES
	// ============================================================
	fmt.Println("\nCurrent working directory BEFORE Chdir:")
	showCwd()

	err = os.Chdir("example")
	if err != nil {
		log.Fatal("os.Chdir error:", err)
	}

	fmt.Println("Current working directory AFTER Chdir:")
	showCwd()

	// Return back
	os.Chdir("..")

	// ============================================================
	// 4) REMOVING DIRECTORIES
	// ============================================================
	// ------------------------------------------------------------
	// os.Remove - removes a single empty directory OR a file
	// ------------------------------------------------------------
	err = os.Remove("example/nested/structure")
	if err != nil {
		log.Println("os.Remove (expected issue, usually non-empty):", err)
	}

	// ------------------------------------------------------------
	// os.RemoveAll - deletes folder and ALL contents recursively
	// USE WITH EXTREME CARE!
	// ------------------------------------------------------------
	err = os.RemoveAll("example")
	if err != nil {
		log.Fatal("os.RemoveAll error:", err)
	}
	fmt.Println("\nRemoved 'example' directory recursively!")

	// ============================================================
	// 5) PRACTICAL APPLICATIONS
	// ============================================================

	// -----------------------------
	// A) Organizing files example
	// -----------------------------
	fmt.Println("\nOrganizing files example:")
	os.MkdirAll("organize/images", 0755)
	os.MkdirAll("organize/docs", 0755)

	// Create fake files
	os.WriteFile("organize/file1.png", []byte("image"), 0644)
	os.WriteFile("organize/file2.jpg", []byte("image"), 0644)
	os.WriteFile("organize/file3.pdf", []byte("pdf"), 0644)

	// Move files based on type
	files, _ := os.ReadDir("organize")
	for _, f := range files {
		if f.IsDir() {
			continue
		}

		name := f.Name()
		if filepath.Ext(name) == ".png" || filepath.Ext(name) == ".jpg" {
			os.Rename("organize/"+name, "organize/images/"+name)
		} else if filepath.Ext(name) == ".pdf" {
			os.Rename("organize/"+name, "organize/docs/"+name)
		}
	}
	fmt.Println("Organized files into folders.")

	// -----------------------------
	// B) Batch Processing Example
	// -----------------------------
	fmt.Println("\nBatch processing example:")
	filepath.Walk("organize", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		fmt.Println(" - processing:", path)
		return nil
	})

	// Cleanup
	os.RemoveAll("organize")

	// ============================================================
	// 6) BEST PRACTICES EXPLAINED
	// ============================================================

	/*
		🔥 ERROR HANDLING
		Always check for:
		  - os.IsNotExist(err)
		  - os.IsExist(err)
		  - permissions errors

		🔥 PERMISSIONS
		Use 0755 for directories, 0644 for files.
		Never use 0777 (unsafe).

		🔥 CROSS-PLATFORM COMPATIBILITY
		Windows paths: "C:\\temp"
		Unix paths:    "/tmp"

		Use filepath.Join() for safe path building everywhere.

		🔥 SECURITY NOTE
		Never accept raw user input as a file path.
		Always sanitize with filepath.Clean().
	*/
}

func showCwd() {
	path, _ := os.Getwd()
	fmt.Println(" →", path)
}
