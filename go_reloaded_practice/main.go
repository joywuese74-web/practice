package main

import (
	"fmt"
	"os"
	"strings"
	//"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("error")
	}
	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("error reading the file")
	}

	apple := string(content)
	group := strings.Fields(apple)

	group[len(group)-1] = strings.ToUpper(group[len(group)-1])
	fmt.Println(strings.Join(group, " "))

	//fmt.Println(strings.ToUpper(group[0]) + " " + strings.ToLower(strings.Join(group[1:], " ")))
	//fmt.Println(strings.ToLower(group[])

	//word := strings.ToUpper(string(apple[:5])) + strings.ToLower(apple[1:])

	//fmt.Println(apple)
	//fmt.Println(word)
}

// func main(){
// 	if len(os.Args) != 2 {
// 		fmt.Println("No file found")
// 		return
// 	}

// 	data, err := os.ReadFile(os.Args[1])
// 	if err != nil {
// 		fmt.Println(err)
// 	}

// 	praise := string(data)
// 	fmt.Println(praise)
// }

// func main() {
// 	if len(os.Args) != 3 {
// 		fmt.Println("length of the argument is not 2")
// 		return
// 	}

// 	flower:= os.Args[1]
// 	fmt.Println(strings.ToUpper(flower))
// 	fmt.Println(string(flower[0]))

// }
