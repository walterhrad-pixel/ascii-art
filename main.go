package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// Validate input
	if len(os.Args) < 2 {
		fmt.Println("Invalid input")
		return
	}

	input := os.Args[1]
	
	// Reading the banner file
	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	// Split banner into lines
	lines := strings.Split(string(data), "\n")

	// Split input by \n
	words := strings.Split(input, "\\n")

	for _, word := range words {

		// If empty line - print newline
		if word == "" {
			fmt.Println()
			continue
		}
		// Print the asci art
		for i := 0; i < 8; i++ {
			for _, char := range word { // Loop over each row (height of each character)
				index := (int(char) - 32) * 9 + 1
				fmt.Print(lines[index+i])
			}
			fmt.Println()
		}
	}
}
