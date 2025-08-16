package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("not enough arguments")
		os.Exit(1)
	}
	periodStr := os.Args[1]
	csvFilePath := os.Args[2]

	fmt.Println(periodStr, csvFilePath)
}
