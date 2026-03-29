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

	// Split banner into lines
	lines := strings.Split(string(data), "\n")

	char := rune(input[0]) // First character

	index := (int(char) - 32) * 9

	fmt.Println("Character:", string(char))
	fmt.Println("Starting index:", index)

	for i := 0; i < 8; i++ {
		fmt.Println(lines[index+i])
	}
}
