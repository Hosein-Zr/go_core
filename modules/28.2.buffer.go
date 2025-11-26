package modules

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func BufferGolang () {
	fmt.Println("=== 1) Buffered File Writing (Logs) ===")
	bufferedWriteExample()

	fmt.Println("\n=== 2) Buffered File Reading (Fast Parsing) ===")
	bufferedReadExample()

	fmt.Println("\n=== 3) Simulated Video Streaming Buffer ===")
	videoStreamingBuffer()
}

//
// 1. Buffered File Writing
// ------------------------
// This shows why buffering is extremely useful for writing logs,
// where many small writes happen quickly.
//

func bufferedWriteExample() {
	f, err := os.Create("log_buffered.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// bufio.NewWriter creates a buffer in memory (default ~4KB)
	writer := bufio.NewWriter(f)

	for i := 1; i <= 5; i++ {
		writer.WriteString(fmt.Sprintf("Log Line %d\n", i))
	}

	// IMPORTANT:
	// Writer does NOT write to file until Flush() is called
	writer.Flush()

	fmt.Println("Buffered write complete → log_buffered.txt")
}

//
// 2. Buffered File Reading
// ------------------------
// This shows how bufio.Reader loads a large chunk of data into memory
// and serves lines from RAM (much faster than reading from disk one line at a time).
//

func bufferedReadExample() {
	f, err := os.Open("log_buffered.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	reader := bufio.NewReader(f)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		fmt.Print("Read line: ", line)
	}
}

//
// 3. Simulated Video Streaming Buffer
// ----------------------------------
// This mimics a video streaming system like YouTube:
// - Video segments are downloaded slowly (simulating internet)
// - Playback is smooth because the player reads from a buffer
// - If buffer empties → buffering... message appears
//

func videoStreamingBuffer() {
	// The "video buffer" in memory
	buffer := make([]string, 0)

	// Simulated video frames (10 frames)
	videoFrames := []string{
		"Frame 1", "Frame 2", "Frame 3", "Frame 4", "Frame 5",
		"Frame 6", "Frame 7", "Frame 8", "Frame 9", "Frame 10",
	}

	// Two goroutines:
	// 1) Downloader → slowly adds frames to buffer
	// 2) Player     → plays frames from buffer

	// Downloader: slow network download
	go func() {
		for _, frame := range videoFrames {
			time.Sleep(300 * time.Millisecond) // slow network
			buffer = append(buffer, frame)
			fmt.Println("[Downloader] Added to buffer →", frame)
		}
	}()

	// Player: consumes frames from buffer
	for played := 0; played < len(videoFrames); {
		if len(buffer) == 0 {
			fmt.Println("[Player] Buffer empty… buffering…")
			time.Sleep(200 * time.Millisecond)
			continue
		}

		// Play the first frame in buffer
		currentFrame := buffer[0]
		buffer = buffer[1:]
		played++

		fmt.Println("[Player] Playing:", currentFrame)
		time.Sleep(150 * time.Millisecond) // playback speed
	}
}
