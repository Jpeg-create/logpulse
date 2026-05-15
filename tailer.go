package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

// Tail watches a file and sends new lines into a channel
// as soon as they are written
func Tail(filename string, lines chan<- string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	// Move to the end of the file — we only want NEW lines
	file.Seek(0, 2)

	reader := bufio.NewReader(file)

	fmt.Println("Watching", filename, "for new lines...")

	for {
		line, err := reader.ReadString('\n')

		if err != nil {
			// No new line yet — wait 500ms and try again
			time.Sleep(500 * time.Millisecond)
			continue
		}

		// Send the new line into the channel
		lines <- line
	}
}