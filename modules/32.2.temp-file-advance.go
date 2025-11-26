// backend_temp.go
//
// Backend-Oriented Temporary File Usage in Go
//
// This file demonstrates backend-specific use cases for temporary files:
//   1) Handling uploads safely
//   2) Processing images/media
//   3) Caching expensive results
//   4) Generating ZIP/PDF files in temp directories
//   5) Streaming large data without memory explosion
//   6) Passing temp files to external commands (FFmpeg)
//   7) Automatic cleanup + isolation of temp folders

package modules

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// ------------------------------------------------------------
// 1) UPLOAD HANDLING USING TEMP FILE
// ------------------------------------------------------------
// This is how real backends store uploads safely BEFORE processing.
func handleUpload(upload io.Reader) (string, error) {
	tempFile, err := os.CreateTemp("", "upload-*")
	if err != nil {
		return "", err
	}
	// Caller cleans: tempFile.Name()
	defer tempFile.Close()

	// Stream upload → temp file (avoids loading into RAM)
	_, err = io.Copy(tempFile, upload)
	if err != nil {
		return "", err
	}

	return tempFile.Name(), nil
}

// ------------------------------------------------------------
// 2) MEDIA PROCESSING (using temp files)
// ------------------------------------------------------------
// In real systems, you NEVER process uploaded media in memory.
// You always write to a temp file, then pass that file to a library.
//
// We simulate “processing” here.
func processMedia(tempPath string) (string, error) {
	processed, err := os.CreateTemp("", "processed-*")
	if err != nil {
		return "", err
	}
	defer processed.Close()

	// Fake "processing": just read & rewrite.
	src, _ := os.ReadFile(tempPath)
	newContent := append([]byte("[processed] "), src...)
	processed.Write(newContent)

	return processed.Name(), nil
}

// ------------------------------------------------------------
// 3) CACHING EXAMPLE (temp folders used as cache)
// ------------------------------------------------------------
// Use-case:
// - expensive computation (example: generating thumbnails)
// - save results in cache dir
func cacheExample(key string, data []byte) (string, error) {
	cacheDir, err := os.MkdirTemp("", "cache-*")
	if err != nil {
		return "", err
	}

	// Real backends use a persistent dir like: /var/cache/app/
	cachePath := filepath.Join(cacheDir, key+".bin")
	err = os.WriteFile(cachePath, data, 0600)
	if err != nil {
		return "", err
	}

	return cachePath, nil
}

// ------------------------------------------------------------
// 4) GENERATING ZIP FILES USING TEMP DIRECTORIES
// ------------------------------------------------------------
// Real scenario: user wants to download multiple files → we create a ZIP.
func generateZip(files [][]byte) (string, error) {
	tempZip, err := os.CreateTemp("", "export-*.zip")
	if err != nil {
		return "", err
	}
	defer tempZip.Close()

	zipWriter := zip.NewWriter(tempZip)
	defer zipWriter.Close()

	for i, data := range files {
		f, err := zipWriter.Create(fmt.Sprintf("file_%d.txt", i))
		if err != nil {
			return "", err
		}
		_, _ = f.Write(data)
	}

	return tempZip.Name(), nil
}

// ------------------------------------------------------------
// 5) STREAMING LARGE DATA SAFELY
// ------------------------------------------------------------
// Instead of loading 2GB video into memory → stream into temp file.
func streamLargeData(reader io.Reader) (string, error) {
	tempPath, err := os.CreateTemp("", "large-*")
	if err != nil {
		return "", err
	}
	defer tempPath.Close()

	_, err = io.Copy(tempPath, reader)
	if err != nil {
		return "", err
	}

	return tempPath.Name(), nil
}

// ------------------------------------------------------------
// 6) PASSING TEMP FILES TO EXTERNAL COMMANDS (FFmpeg, ImageMagick)
// ------------------------------------------------------------
func runExternalTool(tempInput string) (string, error) {
	output, err := os.CreateTemp("", "tool-output-*")
	if err != nil {
		return "", err
	}
	output.Close()

	// Example: ffmpeg -i tempInput outputPath
	cmd := exec.Command("bash", "-c", fmt.Sprintf("cat '%s' > '%s'", tempInput, output.Name()))
	if err := cmd.Run(); err != nil {
		return "", err
	}

	return output.Name(), nil
}

// ------------------------------------------------------------
// DEMO MAIN
// ------------------------------------------------------------
func TempFileAdvance() {
	fmt.Println("=== Backend Temporary File Demo ===")

	// 1) Simulate upload
	uploadPath, _ := handleUpload(
		io.NopCloser(
			// pretend user uploaded this
			// (in real life: request.Body)
			// large file → streamed
			io.NewSectionReader(
				os.Stdin, 0, 0,
			),
		),
	)
	fmt.Println("Temp upload stored at:", uploadPath)

	// 2) Process media
	processed, _ := processMedia(uploadPath)
	fmt.Println("Processed output:", processed)

	// 3) Cache example
	cachePath, _ := cacheExample("mycache", []byte("cached-data"))
	fmt.Println("Cached at:", cachePath)

	// 4) Create ZIP
	zipPath, _ := generateZip([][]byte{
		[]byte("hello"),
		[]byte("world"),
	})
	fmt.Println("Generated ZIP:", zipPath)

	// 5) Stream large data example (reader simulated)
	largePath, _ := streamLargeData(io.NopCloser(io.LimitReader(os.Stdin, 0)))
	fmt.Println("Large streamed temp file:", largePath)

	// 6) Run external command (FFmpeg-like)
	output, _ := runExternalTool(processed)
	fmt.Println("External tool output:", output)

	// Cleanup (usually done by worker or job manager)
	os.Remove(uploadPath)
	os.Remove(processed)
	os.Remove(cachePath)
	os.Remove(zipPath)
	os.Remove(largePath)
	os.Remove(output)

	fmt.Println("\nAll temporary backend files cleaned.")
}
