package main

import (
	"fmt"
)

func main() {
	price := map[string]int{
		"x-ray":        13,
		"reception":    15,
		"male ward":    3,
		"female ward":  3,
		"labour rooom": 5,
	}

	price["reception"] = price["reception"] - 5 // to modify a value
	price["consultation"] = 15                  // to add a new parameter
	fmt.Println(price)                          // to print

	// use to check if such value really exist
	value, ok := price["consultation"]
	if ok {
		fmt.Println("value found", value)
	}
	fmt.Println("value not found")
}
