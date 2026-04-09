package main

import (
	"fmt"
	"os"
)

func main() {

	file, err := os.OpenFile("input.txt", os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		fmt.Println("error opening the file")
	}
	defer file.Close()

	_, err = file.WriteString("Jesus  is the king!")
	if err != nil {
		fmt.Println("error writing string")
	}
	content, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("error reading file")
	}

	err = os.WriteFile("output.txt", content, 0644)
	if err != nil {
		fmt.Println("error writing into the file")
	}
	fmt.Println("successfully writen in the output.txt")

}
