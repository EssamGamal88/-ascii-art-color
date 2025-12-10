package main

import (
	"ascii-art/ascii"
	"ascii-art/colors"
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("Usage: go run . [OPTIONS] [STRING/FILE]")
		return
	}

	text := args[len(args)-1]
	if data, err := os.ReadFile(text); err == nil {
		text = string(data)
	}

	colorMap := make([]string, len(text))

	for i := 0; i < len(args)-1; i++ {

		if strings.HasPrefix(args[i], "--color=") {
			colorName := strings.TrimPrefix(args[i], "--color=")
			code := colors.GetColor(colorName)

			var sub string

			if len(args) == 2 {
				sub = text
			} else if i+1 < len(args)-1 {
				sub = args[i+1]
				i++
			}

			if sub != "" {
				applyColor(text, sub, code, colorMap)
			}
		}
	}

	ascii.PrintArt(text, "standard.txt", colorMap)
}

func applyColor(text, sub, code string, colorMap []string) {
	for i := 0; i < len(text); i++ {
		if strings.HasPrefix(text[i:], sub) {
			for j := 0; j < len(sub); j++ {
				if i+j < len(colorMap) {
					colorMap[i+j] = code
				}
			}
		}
	}
}
