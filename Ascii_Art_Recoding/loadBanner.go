package main

import (
	"fmt"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	maps := make(map[rune][]string)

	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("error %q :%w", filename, err)
	}
	word := string(content)

	if word == "" {
		return nil, fmt.Errorf("error")
	}
	banner := strings.Split(word, "\n")

	if len(banner) < 855 {
		return nil, fmt.Errorf("error")
	}

	index := 1
	char := rune(32)

	for char <= 126 {
		if index+8 > len(banner) {
			return nil, fmt.Errorf("error")
		}
		maps[char] = banner[index : index+8]
		index = index + 9
		char++
	}
	return maps, nil
}
