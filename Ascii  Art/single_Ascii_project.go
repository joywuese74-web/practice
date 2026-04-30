package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	var banner string
	if len(os.Args) < 2 {
		fmt.Println("invalid")
		return
	} else if len(os.Args) == 2 {
		banner = "standard"
	} else if len(os.Args) >= 3 {
		banner = os.Args[2]
	} else {
		fmt.Println("please enter a valid one")

	}

	result := getAscii(os.Args[1], banner)
	for _, word := range result {
		fmt.Println(word)
	}

}

func getAscii(input string, banner string) []string {
	content, err := os.ReadFile(banner)
	if err != nil {
		fmt.Println("error reading file")
	}
	content1 := strings.ReplaceAll(string(content), "\r\n", "\n")
	content2 := strings.Split(content1, "\n")

	input = os.Args[1]
	cleanedInput := strings.Split(input, "\n")
	var finalResult []string

	for _, word := range cleanedInput {
		runes := []rune(word)

		for i := 0; i < 8; i++ {
			line := ""

			for j := 0; j < len(runes); j++ {
				start := int(runes[j]-32)*9 + 1
				end := start + 8
				result := content2[start:end]
				line += result[i]
			}
			finalResult = append(finalResult, line)
		}
	}
	return finalResult

}

// method 2

// package main
// import(
// 	"fmt"
// 	"os"
// 	"strings"
// )

// func main(){
// 	if len(os.Args)!=2 {
// 		fmt.Println("length is  not enough")
// 		return
// 	}

// 	content, err:= os.ReadFile(os.Args[1])
// 	if err!=nil{
// 		fmt.Println("error reading file")
// 	}

// 	word:= strings.TrimSpace(string(content))
// 	split:=strings.Split(word, " ")

// 	for i, line:= range split {
// 		if line == " " || line== "\n"{
// 			continue
// 		}
// 	fmt.Println( i, string(line))

// 	}

// }

