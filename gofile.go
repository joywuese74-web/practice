package main

import (
	"fmt"
	//"strings"
	//"bufio"
	"os"
)

func main(){
	file, err := os.OpenFile("input.txt", os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		fmt.Println("Error opening file")
		return
	}

	defer file.Close()

	newText := "many people are there looking for who to help them but our help comes from the Lord"
	_, err = file.WriteString(newText)
	if err != nil {
		fmt.Println("Error writing to file")
	}

	content, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error reading file")
		return
	}

	err = os.WriteFile(os.Args[1], content, 0644)
	if err != nil {
		fmt.Println("Error writing output file")
	}
}