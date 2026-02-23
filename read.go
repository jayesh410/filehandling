package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("input.txt")

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("File Content:")
	fmt.Println(string(data))
}
