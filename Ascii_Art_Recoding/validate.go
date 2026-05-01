package main

import (
	"fmt"
)

func ValidateInput(input string) (rune, error) {
	for _, char := range input {
		if char != '\n' && (char < ' ' || char > '~') {
			return char, fmt.Errorf("error")
		}
	}
	return 0, nil
}
