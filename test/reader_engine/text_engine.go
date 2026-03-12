package main

import (
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func wrapText(txt string, maxWidth int, face text.Face) []string {
	words := strings.Fields(txt) // ["ciel", "cantik", "sekali"]

	lines := []string{}
	currentLine := ""

	for _, word := range words {
		testLine := currentLine + " " + word
		w, _ := text.Measure(testLine, face, 0)

		if int(w) <= maxWidth {
			currentLine = testLine
		} else {
			lines = append(lines, currentLine)
			currentLine = word
		}
	}

	lines = append(lines, currentLine)
	return lines
}

type TextEngine struct {
	visibleChars int
	fullText     string
	listText     []string
	isFinished   bool
	fontFace     text.Face
	totalChars   int
	checkpoint   int
}

func (t *TextEngine) SetText(text string) {
	t.checkpoint = len(t.fullText)
	t.fullText += text
	t.totalChars = len(t.fullText)
	if len(t.listText) == 0 {
		t.listText = wrapText(text, 600, t.fontFace)
	} else {
		t.listText = append(t.listText, wrapText(text, 600, t.fontFace)...)
	}
	t.visibleChars = t.checkpoint
	t.isFinished = false
}

func (t *TextEngine) Update() {
	if t.isFinished {
		return
	}

	if t.visibleChars < t.totalChars {
		t.visibleChars++
	} else {
		t.isFinished = true
	}
}

func (t *TextEngine) Skip() {
	t.isFinished = true
	t.visibleChars = t.totalChars
}

func (t *TextEngine) Clear() {
	t.visibleChars = 0
	t.fullText = ""
	t.listText = []string{}
	t.isFinished = false
	t.totalChars = 0
	t.checkpoint = 0
}

func (t *TextEngine) Draw(screen *ebiten.Image) {
	textOp := &text.DrawOptions{}
	textOp.LineSpacing = 12
	textOp.ColorScale.ScaleWithColor(color.White)

	currentX := 10.0
	currentY := 10.0

	charsDrawn := 0

	for _, line := range t.listText {
		endIndex := t.visibleChars - charsDrawn

		if endIndex < 0 {
			endIndex = 0
		}

		if endIndex > len(line) {
			endIndex = len(line)
		}

		if endIndex > 0 {
			textOp.GeoM.Reset()
			textOp.GeoM.Translate(currentX, currentY)
			text.Draw(screen, line[:endIndex], t.fontFace, textOp)
			currentY += 12.0
		}

		charsDrawn += len(line)
	}
}
