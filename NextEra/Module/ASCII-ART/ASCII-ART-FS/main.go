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
	if len(os.Args) != 3 {
		fmt.Println("the arguments must be 3")
		return
	}

	input := os.Args[1]
	banner := os.Args[2]

	var bannerFile string

	switch banner {
	case "standard":
		bannerFile = "standard.txt"
	case "shadow":
		bannerFile = "shadow.txt"
	case "thinkertoy":
		bannerFile = "thinkertoy.txt"
	default:
		fmt.Println("you must choose one of (standerd, shadow, thinkertoy) only")
		return
	}

	data, err := os.ReadFile(bannerFile)
	if err != nil {
		fmt.Println("please check the file path and name")
		return
	}

	text := string(data)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")

	result := renderText(input, lines)

	fmt.Print(result)
}
