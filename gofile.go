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


///// improved version of reading input


// mastering maps



//Exercise 3: Line Splitter

You are now simulating how a banner file works.

Input File (sample.txt): Hello World Go

🎯 Your Task

Write a program that:

Reads the file Splits it into lines Prints each line with its index

✅ Expected Output 0: Hello 1: World 2: Go

🔒 Requirements Use: strings.Split(string(data), "\n") Handle empty lines properly Use slice indexing

💡 Hint lines := strings.Split(string(data), "\n")

for i, line := range lines { fmt.Println(i, line) }

answer:=

package main
import(
	"fmt"
	"os"
	"strings"
)

func main(){
	if len(os.Args)!=2 {
		fmt.Println("length is  not enough")
		return
	}

	content, err:= os.ReadFile(os.Args[1])
	if err!=nil{
		fmt.Println("error reading file")
	}

	word:= strings.TrimSpace(string(content))
	split:=strings.Split(word, " ")

	for i, line:= range split {
		if line == " " || line== "\n"{
			continue
		}
	fmt.Println( i, string(line))

	}

}





// for Ascii
package main

import (
	"fmt"
	"strings"
	"os"
)
func LoadBanner(filename string) (map[rune][]string, error){
	content, err:= os.ReadFile(filename)
	if err!=nil{
		return nil, fmt.Errorf("error occured while reading file %q : %w", filename, err)

	}
	banner:= strings.ReplaceAll(string(content), "\r\n", "\n")
	bannerFile:= strings.Split(banner, "\n")


	maps:= make(map[rune][]string)

	for i:=0; i<95; i++{
		start:= i*9
		if start + 8 >= len(bannerFile){
			break
		}
		ch:= rune(32+i)

		maps[ch]= bannerFile[start+1:start+9]
	}
	return maps, nil
}


func RenderLine(Line string, charMap map[rune][]string) []string {
	row := make([]string, 8)

	for i := 0; i < 8; i++ {
		line := ""
		for _, char := range Line {
			line += charMap[char][i]
		}
		row[i] = line
	}
	return row
}

func RenderText(input string, charMap map[rune][]string) []string {
	if input == "" {
		return []string{}
	}
	cleaned := strings.ReplaceAll(input, `\n`, "\r\n")
	wordies := strings.ReplaceAll(cleaned, "\r\n", "\n")
	words := strings.Split(wordies, "\n")

	var result []string

	for _, word := range words {
		if word == "" {
			result = append(result, "")
			continue

		}
		rows := RenderLine(word, charMap)
		result = append(result, rows...)
	}
	return result

}

// func ValidateInput(input string) ([]string, error) {
// 	if input == "" {
// 		return nil, fmt.Errorf("input is empty and this not correct")
// 	}
// 	for i, word := range input {
// 		if word == '\n' {
// 			continue
// 		}

// 		if word < ' ' || word > '~' {
// 			return nil, fmt.Errorf("unsupported character %q; %d", word, i)
// 		}
// 	}
// 	return []string{input}, nil
// }

// //another method of different function signature

func ValidInput(input string) error {
	if input == "" {
		return nil
	}
	if input == " " {
		return nil
	}

	for i, word := range input {
		if word == '\n' {
			continue
		}

		if word < 32 || word > 126 {
			return fmt.Errorf("not acceptable%q :%d", word, i)
		}
	}
	return nil
}


func main(){
	if len(os.Args) !=2{
		return
	}

	if os.Args[1]==" "{
		return
	}

	input:=os.Args[1]

	input= strings.ReplaceAll(input, `\n`, "\n")

	 err := ValidInput(input)
	 if err!=nil{
		fmt.Println("error", err)
		return
	 }

	 charMap, err := LoadBanner("standard.txt")
	 if err !=nil{
		fmt.Println("error, return")
	 }

	 render:= RenderText(input, charMap) 

	 for _, line := range render{
		fmt.Print(line + "\n")
	 }

}
	