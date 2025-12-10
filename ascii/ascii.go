package ascii

import (
	"ascii-art/colors"
	"fmt"
	"os"
	"strings"
)

func PrintArt(input string, fontFile string, colorMap []string) {

	readinput, err := os.ReadFile(fontFile)
	// read ascii txt file and convert into bytes
	if err != nil {
		fmt.Println("Error reading file")
		return
	}
	asciitxtfile := strings.ReplaceAll(string(readinput), "\r\n", "\n")
	// handling the end of each line from linux or windows
	lines := strings.Split(asciitxtfile, "\n")
	// convert one single string into a slice of strings

	input = strings.ReplaceAll(input, "\\n", "\n")
	// handle \n to work as new line in result not letters
	argslines := strings.Split(input, "\n")
	// after handling we work in each line as separate string

	currentLetterIdx := 0

	for _, letter := range argslines {
		if letter == "" {
			fmt.Println()
			currentLetterIdx++
			continue
			// if line is empty we print new line and increase line
		}

		for i := 0; i < 8; i++ {
			tempIdx := currentLetterIdx

			for _, ch := range letter {
				startline := int(ch-32)*9 + 1 + i

				if startline >= 0 && startline < len(lines) {

					if tempIdx < len(colorMap) && colorMap[tempIdx] != "" {
						fmt.Print(colorMap[tempIdx])
						// start coloring the letter
						fmt.Print(lines[startline])
						// start printing the letter with color
						fmt.Print(colors.Reset())
						//reset the color
					} else {
						fmt.Print(lines[startline])
						// if any condition not exist print as default in terminal white
					}
				}
				tempIdx++
			}
			fmt.Println()
		}
		currentLetterIdx += len(letter) + 1
	}
}
