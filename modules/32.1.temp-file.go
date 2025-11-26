// main.go
//
// Temporary Files / Directories in Go
//
// This file demonstrates:
//   - os.CreateTemp (temporary files)
//   - os.MkdirTemp  (temporary directories)
//   - Why we use temp storage (isolation, auto cleanup, etc.)
//   - Best practices (security, naming)
//   - Practical applications (file processing, testing, caching)
//   - Considerations (platform differences, concurrency)

package modules

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

func TempFileBasic() {
	fmt.Println("=== 1) Basic temporary file (temporary storage + auto cleanup) ===")
	basicTempFile()

	fmt.Println("\n=== 2) Temporary directory for isolation ===")
	tempDirIsolation()

	fmt.Println("\n=== 3) Temp files for file-processing pipeline ===")
	fileProcessingWithTemp()

	fmt.Println("\n=== 4) Temp dirs in tests & caching (conceptual) ===")
	testingAndCachingExamples()

	fmt.Println("\n=== 5) Concurrency considerations ===")
	concurrentTempFiles()
}

// ------------------------------------------------------------
// 1) BASIC TEMPORARY FILE
// ------------------------------------------------------------
// Why use it?
// - Temporary storage: hold intermediate data (upload chunks, generated reports).
// - Automatic cleanup: we usually remove it when finished (defer os.Remove).
// - Default values and usage: uses the OS default temp directory (os.TempDir()).
func basicTempFile() {
	// CreateTemp("", pattern) → uses the **system temp directory**.
	// Pattern "example-*.txt" means Go will create a unique file name
	// like "example-123456.txt". The * is replaced with random chars.
	tempFile, err := os.CreateTemp("", "example-*.txt")
	if err != nil {
		panic(err)
	}
	// Always close when done.
	defer tempFile.Close()

	// Best practice: schedule cleanup as soon as you create it.
	// This ensures the file is deleted even if later code fails.
	defer os.Remove(tempFile.Name())

	fmt.Println("Temporary file created at:", tempFile.Name())

	// Write some data (e.g., uploaded content, intermediate JSON, etc.)
	_, err = tempFile.WriteString("temporary data that will be removed later\n")
	if err != nil {
		panic(err)
	}

	// You can seek/read like a normal file.
	_, _ = tempFile.Seek(0, 0)
	content, _ := io.ReadAll(tempFile)
	fmt.Println("Content inside temp file:", string(content))
}

// ------------------------------------------------------------
// 2) TEMPORARY DIRECTORY FOR ISOLATION
// ------------------------------------------------------------
// Why a temp directory?
// - Isolation: all temp files for a request/job live in a dedicated folder.
// - Easier cleanup: just os.RemoveAll(dir) to remove everything.
// - Useful for: unzip → process → re-zip, image conversions, etc.
func tempDirIsolation() {
	// Create a temporary directory with a unique name.
	tempDir, err := os.MkdirTemp("", "job-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tempDir) // remove directory + all contents

	fmt.Println("Temporary directory:", tempDir)

	// Inside this directory, we can create more files.
	// NOTE: we use filepath.Join for cross-platform compatibility.
	filePath := filepath.Join(tempDir, "input.txt")

	err = os.WriteFile(filePath, []byte("job-scoped temporary data\n"), 0600)
	if err != nil {
		panic(err)
	}
	fmt.Println("Created temp file inside dir:", filePath)
}

// ------------------------------------------------------------
// 3) PRACTICAL APPLICATION: FILE PROCESSING
// ------------------------------------------------------------
// Example scenario:
//   - Client uploads a file.
//   - We stream it into a temp file.
//   - We process it (convert, compress, parse).
//   - We upload the final result to S3/MinIO and delete the temp file.
//
// This demonstrates: "file processing" + "temporary storage".
func fileProcessingWithTemp() {
	// Simulate an "uploaded" file as an in-memory reader.
	uploadedContent := "user uploaded data\n"

	// Create temp file (in OS temp dir) to store the upload before
	// passing it to some external library or encoder.
	tmp, err := os.CreateTemp("", "upload-*")
	if err != nil {
		panic(err)
	}
	defer tmp.Close()
	defer os.Remove(tmp.Name())

	// Copy uploaded content into temp file (in real life: io.Copy from request.Body).
	if _, err := io.WriteString(tmp, uploadedContent); err != nil {
		panic(err)
	}

	// Rewind for processing.
	if _, err := tmp.Seek(0, 0); err != nil {
		panic(err)
	}

	// "Process" the file (here we just read it).
	data, _ := io.ReadAll(tmp)
	fmt.Printf("Processing temporary upload file %s with size %d bytes\n", tmp.Name(), len(data))

	// After processing, you might:
	//   - upload to MinIO/S3
	//   - store metadata in DB
	//   - then delete the temp file (already scheduled by defer os.Remove)
}

// ------------------------------------------------------------
// 4) PRACTICAL: TESTING & CACHING
// ------------------------------------------------------------
// *Testing*
// In unit tests you often create a temporary directory for each test,
// write files there, and clean them afterwards. This avoids touching
// real project files and ensures isolation.
//
// *Caching*
// You can use temp directories as on-disk cache: render templates,
// generate thumbnails, store parsed results, etc. The OS temp folder
// is a natural location when cached data can be safely discarded.
func testingAndCachingExamples() {
	// This function mainly contains conceptual comments,
	// but we’ll still show a minimal example.
	testDir, err := os.MkdirTemp("", "test-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(testDir)

	cacheFile := filepath.Join(testDir, "cache.bin")
	err = os.WriteFile(cacheFile, []byte("cached data"), 0600)
	if err != nil {
		panic(err)
	}

	fmt.Println("Test / cache file stored at:", cacheFile)
}

// ------------------------------------------------------------
// 5) CONSIDERATIONS: PLATFORM DIFFERENCES & CONCURRENCY
// ------------------------------------------------------------
//
// Platform differences:
//   - os.TempDir() returns the correct temp directory path for the OS
//     (e.g., /tmp on Linux/macOS, %TEMP% on Windows).
//   - Use filepath.Join for paths; never hard-code separators.
//
// Concurrency:
//   - os.CreateTemp and os.MkdirTemp generate unique names, so multiple
//     goroutines can safely create temp files/directories at the same time.
//   - Still, each goroutine should manage its own cleanup to avoid races.
//
func concurrentTempFiles() {
	var wg sync.WaitGroup

	// Simulate multiple concurrent workers creating temp files.
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			tmp, err := os.CreateTemp("", fmt.Sprintf("worker-%d-*.log", workerID))
			if err != nil {
				fmt.Println("worker", workerID, "error:", err)
				return
			}
			defer tmp.Close()
			defer os.Remove(tmp.Name())

			_, _ = tmp.WriteString(fmt.Sprintf("log from worker %d\n", workerID))
			fmt.Println("Worker", workerID, "wrote to:", tmp.Name())
		}(i)
	}

	wg.Wait()
}

/*
=====================================================================
BEST PRACTICES SUMMARY (matches the slide)
=====================================================================

Why use temporary files/directories?
  - Temporary storage:
        Hold intermediate data (uploads, generated reports, exports).
  - Isolation:
        Each request/job/test can use its own temp dir.
  - Automatic cleanup:
        Use defer os.Remove / os.RemoveAll so resources are freed.
  - Default values and usage:
        os.TempDir() chooses the correct temp location for the OS.

Best practices:
  - Security:
        * Use 0600 for sensitive temp files so only the current user can read them.
        * Never place secrets in world-readable directories.
        * Do NOT build temp paths from user input; always let CreateTemp/MkdirTemp
          generate unpredictable names.
  - Naming:
        * Use patterns like "upload-*.bin" or "job-*" so logs are understandable.
        * Include job/user/worker IDs only if they are not sensitive.

Practical applications:
  - File processing:
        * Upload → temp file → process → final storage (S3/MinIO/local FS).
  - Testing:
        * Each test creates its own temp dir → writes fixtures → cleans up.
  - Caching:
        * Store computed results/compiled templates in temp dirs
          when data can be regenerated if lost.

Considerations:
  - Platform differences:
        * Always use os.TempDir() and filepath.Join, never hard-code "/tmp".
  - Concurrency:
        * CreateTemp/MkdirTemp are safe for concurrent use.
        * Each goroutine should own and clean up its temp files/dirs.

=====================================================================
*/
