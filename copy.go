package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	source, _ := os.Open("input.txt")
	defer source.Close()

	destination, _ := os.Create("copy.txt")
	defer destination.Close()

	io.Copy(destination, source)

	fmt.Println("File copied successfully")
}
