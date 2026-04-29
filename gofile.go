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
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func drawFace() {
	fmt.Println(`
    _________
   |  0   0  |
   |    ^    |
   |   <==>  |
   |_________|

   this face looks like Ogbange
	`)
}

func drawHouse() {
	fmt.Println(`
     ______________________
    /\                     \
   /  \                     \
  /____\_____________________\
   |    |                    |
   |	|         ___        |
   |    |        |   |       |
   |____|________|___|_______|

   this is a house
	`)
}

func drawName() {
	fmt.Println(`
	_
   | |
   | |          ___________   __          __   ___________ 
   | |         | |       | |  \ \        / /  | __________|
   | |         | |       | |   \ \      / /   | |_________
   | |         | |       | |    \ \    / /    | |_________|
   | |________ | |       | |     \ \  / /     | |_________
   |__________||_|_______|_|      \_\/_/      |___________|
	
	
	`)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {

		fmt.Println("hello, please enter your choice")

		fmt.Println(">   enter 1--- for face")
		fmt.Println(">   enter 2--- for house")
		fmt.Println(">   enter 3--- for name")
		fmt.Println(">   enter 4--- to exit program")

		scanner.Scan()
		choice := scanner.Text()

		slice := strings.Fields(choice)

		for _, word := range slice {

			if word == "1" || word == "2" || word == "3" || word == "4" {
				choice = word
				break
			}
		}

		switch choice {
		case "1":
			drawFace()
			fmt.Println("what else can i do for you?")
		case "2":
			drawHouse()
			fmt.Println("what else can i do for you?")
		case "3":
			drawName()
			fmt.Println("what else can i do for you?")
		case "4":
			fmt.Println("goodbye")
			return
		default:
			fmt.Println("please enter a number between 1-3 for result and 4 for exit")
		}

		continue
	}

}

// mastering maps
package main

import(
	"fmt"
)
func main(){
	price:= map[string]int{
		"x-ray": 13,
		"reception": 15,
		"male ward": 3,
		"female ward":3,
		"labour rooom":5,
	}

	price["reception"]= price["reception"] - 5  // to modify a value
	price["consultation"]= 15   // to add a new parameter
	fmt.Println(price)  // to print

// use to check if such value really exist
	value, ok:= price["consultation"]
	if ok{
		fmt.Println("value found", value)
	}
		fmt.Println("value not found")
}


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

//Exercise 1: CLI String Analyzer

Write a program that:

Input: go run . "Hello123"

Output: Length: 8

Letters: 5 Digits: 3 First char: H Last char: 3

🔒 Rules (Important) Use os.Args Use a for range loop Detect: Letters (a-z, A-Z) Digits (0-9) Handle error: No argument provided


answer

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


// another method of the AsciiArt
package main

import(
	"fmt"
	"os"
	"strings"
)

func main(){

	
var banner string
	if len(os.Args) <2 {
		fmt.Println("invalid")
		return
	}else if len(os.Args)==2{
		banner = "standard"
	}else if len(os.Args)>=3{
		banner= os.Args[2]
	}else{
		fmt.Println("please enter a valid one")
	
}

result:= getAscii(os.Args[1], banner)
 for _, word:= range result{
	fmt.Println(word)
 }


}

func getAscii(input string, banner string)[]string{
	content, err:= os.ReadFile(banner)
	if err!=nil{
		fmt.Println("error reading file")
	}
	content1:= strings.ReplaceAll(string(content), "\r\n", "\n")
	content2:= strings.Split(content1, "\n")

	input = os.Args[1]
	cleanedInput:=strings.Split(input, "\n")
	var finalResult []string

	for _, word:= range cleanedInput {
		runes:= []rune(word)

		for i:=0; i<8; i++{
			line:=""

			for j:=0; j<len(runes); j++{
				start:= int(runes[j]- 32)*9 +1
				end:= start+8
				result:= content2[start:end]
				line+= result[i]
			}
			finalResult= append(finalResult, line)
		}
	}
return finalResult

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
	