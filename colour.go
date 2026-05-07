package main

import (
	"fmt"
	"strings"
)

const (
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	White  = "\033[37m"

	Reset = "\033[0m"
)

func color(color string, text string) string {

	texts := strings.Fields(text)
	result := ""
	for i := 0; i < len(texts); i++ {
		if texts[i] == "God" {
			result += Purple + texts[i] + Reset + " "
		} else {
			result += color + texts[i] + Reset  +" "
		}

	}
	return result

}

func main() {
	fmt.Println(color(Blue, "i am of God"))
}
