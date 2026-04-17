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


// hex and bin - go reloaded
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	name := "Simply add 42 (hex) and 10 (bin) and you will see the result is 68."

	slice := strings.Fields(name)

	for i := 0; i < len(slice); i++ {
		if slice[i] == "(hex)" {
			number, err := strconv.ParseInt(slice[i-1], 16, 64)
			if err != nil {
				fmt.Println("error converting to base 16")
				return
			}
			slice[i-1] = strconv.FormatInt(number, 10)
			slice = append(slice[:i], slice[i+1:]...)
		}
		if slice[i] == "(bin)" {
			number1, err := strconv.ParseInt(slice[i-1], 2, 64)
			if err != nil {
				fmt.Println("error converting to base 2")
				return
			}
			slice[i-1] = strconv.FormatInt(number1, 10)
			slice = append(slice[:i], slice[i+1:]...)
		}

	}

	fmt.Println(strings.Join(slice, " "))
}


//// practice for ASCII Art
package main

import (
	"fmt"
)

func drawFace() {
	fmt.Println(`
	
	 _______
	| 0   0 |  
	|   ^   |
	|  <=>  |
	|_______|
	
	this is a beautiful face
	`)
}

func name() {
	fmt.Println(`
	___   ____
	   | |    | \ |
	   | |    |  \|
	___| |____|   |

	the above is my name
	`)
}

func house() {
	fmt.Println(`
	      _______________
	    / \              \
	   /   \              \
	  /_____\______________\
	   |   |               |
	   |   |       ___     |            
	   |   |      |   |    |
	   |___|______|   |____|
	   this is a house


	`)
}

func main() {
	var choice string
	for {

		fmt.Println("please enter the desired output")
		fmt.Scanln(&choice)
		if choice == "exit" {
			fmt.Println("goodbye dear")
			return
		}

		if choice == "1" {
			drawFace()
			fmt.Println("please what else can i do for you")

		} else if choice == "2" {
			house()
			fmt.Println("please what  else can i do for you")

		} else if choice == "3" {
			name()
			fmt.Println("please what else can i do for you")
		} else {
			fmt.Println("invalid input")
			fmt.Println("please choose between 1-3 for a real result")

		}
		continue
	}

}

