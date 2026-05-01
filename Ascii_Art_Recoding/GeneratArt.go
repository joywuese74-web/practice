package main

import (
	"os"
	"strings"
	"fmt"
)
func GenerateArt(input string, banner map[rune][]string) string {
	if input==""{
		return ""
	}

	_, err:= ValidateInput(input)
	if err!=nil{
		fmt.Println(err)
	}

	parts:= Split(input)

	 var result strings.Builder

	for i, char:= range parts{
		if char==""{
			if i<len(parts)-1{
				result.WriteString("\n")
			}
		}else{
			rows:= RenderLine(char, banner)
			for _, row := range rows{
				result.WriteString(row + "\n")
			}
		}
	}
	return result.String()
}