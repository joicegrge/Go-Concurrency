package main

import (
	"fmt"
	"sync"
	"time"
)

func processFile(fileName string) {
	fmt.Printf("Started processing %s\n", fileName)
	time.Sleep(2 * time.Second) // Simulate file processing.
	fmt.Printf("Completed processing %s\n", fileName)
}

func main() {
	files := []string{
		"file1.txt",
		"report.pdf",
		"data.csv",
		"image.png",
		"notes.docx",
		"presentation.pptx",
		"log.txt",
		"archive.zip",
		"results.json",
		"summary.xlsx",
	}

	var wg sync.WaitGroup

	for _, fileName := range files {
		wg.Add(1) // Add this goroutine to the group before starting it.
		go func(name string) {
			defer wg.Done() // Mark this goroutine complete when it returns.
			processFile(name)
		}(fileName) // Pass the file name explicitly to avoid variable capture.
	}

	wg.Wait() // Wait until every file-processing goroutine finishes.
	fmt.Printf("All files have been processed. Total files processed: %d\n", len(files))
}
