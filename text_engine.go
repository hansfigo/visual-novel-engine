package main

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func wrapText(fontFace text.Face, inputText string, maxWidth int) []string {
	words := strings.Fields(inputText)
	var lines []string
	var currentLine []string

	for _, word := range words {
		testLine := strings.Join(append(currentLine, word), " ")
		advance, _ := text.Measure(testLine, fontFace, 0)
		width := int(advance)

		if width > maxWidth && len(currentLine) > 0 {
			lines = append(lines, strings.Join(currentLine, " "))
			currentLine = []string{word}
		} else {
			currentLine = append(currentLine, word)
		}
	}

	if len(currentLine) > 0 {
		lines = append(lines, strings.Join(currentLine, " "))
	}
	return lines
}
