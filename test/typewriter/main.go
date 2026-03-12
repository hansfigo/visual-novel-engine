// Logicnya adalah tiap {jumlah} frame, tampilkan {jumlah} karakter yg muncul dari fulltext
// ex : tiap 2 frame, tapilkan 10 karakter dari fulltext
// dan jumlah tiap karakter yg akan ditampilkan tiap frame akan bertambah hingga mencapai panjang fulltext

package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/bitmapfont/v4"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type GameTest struct {
	fullText        string
	frameCounter    int
	typeWriterCount int
	fontFace        text.Face
}

func (g *GameTest) Update() error {
	if g.frameCounter%2 == 0 {
		if g.typeWriterCount < len(g.fullText) {
			g.typeWriterCount++
		}
	}

	g.frameCounter++
	return nil
}

func (g *GameTest) Draw(screen *ebiten.Image) {
	textOp := &text.DrawOptions{}
	textOp.LineSpacing = 12
	textOp.ColorScale.ScaleWithColor(color.White)
	text.Draw(screen, g.fullText[:g.typeWriterCount], g.fontFace, textOp)
}

func (g *GameTest) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 640, 480
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Day 2 Buat Visual Novel")
	fontFace := text.NewGoXFace(bitmapfont.Face)

	g := &GameTest{
		fullText:        "Lorem ipsum dolor sit amet",
		frameCounter:    0,
		typeWriterCount: 0,
		fontFace:        fontFace,
	}

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
