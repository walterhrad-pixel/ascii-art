package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Invalid input")
		return
	}

	input := os.Args[1]
	fmt.Println(input)
}
