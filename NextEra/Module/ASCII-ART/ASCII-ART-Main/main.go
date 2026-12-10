package main

import (
	"fmt"
	"os"
	"strings"
)

func getGlyph(r rune, lines []string) []string {
	var res []string

	block := int(r) - 32
	glyphStart := block*9 + 1

	for i := 0; i < 8; i++ {
		res = append(res, lines[glyphStart+i])
	}
	return res
}

func renderText(input string, lines []string) string {
	if input == "" {
		fmt.Println("Error: the input is empty")
		return ""
	}

	if input == "\\n" {
		fmt.Println("Error: the input is Wihte Space")
		return "\n"
	}

	parts := strings.Split(input, "\\n")

	var res string

	for _, part := range parts {
		if part == "" {
			res += "\n"
			continue
		}

		for row := 0; row < 8; row++ {
			current := ""

			for _, r := range part {
				if r < 32 || r > 126 {
					continue
				}
				glyph := getGlyph(r, lines)
				current += glyph[row]
			}
			res += current + "\n"
		}
	}
	return res
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Please insert the commands: go run . & \"the name of the text to print\"")
		return
	}

	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("there is an error while reading the glyph file, check th path please")
		return
	}

	text := string(data)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")

	input := os.Args[1]

	result := renderText(input, lines)

	fmt.Print(result)
}
