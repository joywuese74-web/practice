package main

import (
	"strings"
)

func Split(text string) []string {
	word := strings.ReplaceAll(text, "\\n", "\n")
	return strings.Split(word, "\n")
}
