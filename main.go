package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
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

	lines := strings.Split(string(data), "\n")

	fmt.Println("Total lines in file:", len(lines))
	fmt.Println("Input:", input)
}
