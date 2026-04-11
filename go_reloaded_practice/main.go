package main

import (
	"fmt"
	"os"
	//"strings"
)

func main(){
	if len(os.Args) != 2 {
		fmt.Println("No file found")
		return
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
	}

	praise := string(data)
	fmt.Println(praise)
}





// func main() {
// 	if len(os.Args) != 3 {
// 		fmt.Println("length of the argument is not 2")
// 		return
// 	}

// 	flower:= os.Args[1]
// 	fmt.Println(strings.ToUpper(flower))
// 	fmt.Println(string(flower[0]))

// }
