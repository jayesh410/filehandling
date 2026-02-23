package main

import (
	"fmt"
	"os"
)

func main() {
	content := []byte("This content replaced old data")

	err := os.WriteFile("input.txt", content, 0644)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Content replaced successfully")
}
