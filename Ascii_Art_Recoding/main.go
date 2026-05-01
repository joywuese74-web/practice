package main

import (
	"fmt"
	"os"
)

func main() {
	input := os.Args[1]

	charMap, err := LoadBanner("standard")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(GenerateArt(input, charMap))

}
