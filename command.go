package main

import (
 "fmt"
 "os"
)

func main() {
 fmt.Println("Command Line Arguments:")

 for i, arg := range os.Args {
  fmt.Println(i, arg)
 }
}
