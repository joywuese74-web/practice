package main

func RenderLine(line string, charMap map[rune][]string) []string {
	result := make([]string, 8)

	for _, word := range line {
		rows := charMap[word]

		for i := 0; i < 8; i++ {
			result[i] += rows[i]
		}
	}
	return result
}
