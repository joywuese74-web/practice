//Exercise 1: CLI String Analyzer

// Write a program that:

// Input: go run . "Hello123"

// Output: Length: 8

// Letters: 5 Digits: 3 First char: H Last char: 3

// 🔒 Rules (Important) Use os.Args Use a for range loop Detect: Letters (a-z, A-Z) Digits (0-9) Handle error: No argument provided



package main

import (
	"fmt"
	"os"
	//"os"
	//"strings"
	"unicode"
)

func main(){

	if len(os.Args)!=2{
		fmt.Println("the number of agument must be 2")
	}
	
	input:= os.Args[1]
	

	slice:= []rune(input)
	//fmt.Println(slice)

	count:=0
	numbers:=0

	for _, char:= range slice{
		if unicode.IsDigit(char){
			count++
		}

		if unicode.IsLetter(char){
			numbers++
		}
	}
	fmt.Println("the length of the input is :", len(slice))
	fmt.Println("the first char is :", string(slice[0] ))
	fmt.Println("the last char is :", string(slice[len(slice)-1] ))
	fmt.Println("the number of digits:", count)
	fmt.Println("the number of letters:", numbers)
	

}

// for AsciiArt
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("please let the length be 2")
		return
	}
	input := os.Args[1]

	content, err := os.ReadFile("standard")
	if err != nil {
		fmt.Println("error reading the file")
	}
	bannerFiles := strings.Split(string(content), "\n")

	cleaned_input := strings.Split(input, "\\n")

	var result []string

	for _, singleWords := range cleaned_input {
		for i := 0; i < 8; i++ {
			for _, char := range singleWords {
				start := (int(char)-' ')*9 + 1
				result = bannerFiles[start : start+8]
				fmt.Print(result[i])
			}
			fmt.Println()
		}
	}

}


