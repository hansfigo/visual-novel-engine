package main

import (
	"fmt"
	"log"
	"os"

	"github.com/goccy/go-yaml"
	"github.com/hajimehoshi/bitmapfont/v4"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// logikanya
// split kalimat agar menjadi kata
// hitung panjang kata dan cek apakah masih muat di screen
// jika tidak muat maka enter
// jika muat maka lanjut

type GameWrapText struct {
	fontFace   text.Face
	scene      Scene
	textEngine TextEngine
	cmdIndex   int
}

func (g *GameWrapText) Update() error {
	g.textEngine.Update()

	if g.cmdIndex == 0 {
		g.NextCommand()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if g.textEngine.isFinished {
			g.NextCommand()
		} else {
			g.textEngine.Skip()
		}
	}
	return nil
}

func (g *GameWrapText) NextCommand() {
	if g.cmdIndex == len(g.scene.Commands) {
		g.cmdIndex = 0
	}
	cmd := g.scene.Commands[g.cmdIndex]

	g.cmdIndex++

	switch cmd.Type {
	case "TEXT":
		g.textEngine.SetText(cmd.Text)
	case "BGM":
		fmt.Println("BGM", cmd.Audio)
		g.NextCommand()
	case "BG":
		fmt.Println("BG", cmd.Image)
		g.NextCommand()
	case "SFX":
		fmt.Println("SFX", cmd.Audio)
		g.NextCommand()
	case "CLEAR":
		g.textEngine.Clear()
		g.NextCommand()
	}
}

func (g *GameWrapText) Draw(screen *ebiten.Image) {
	g.textEngine.Draw(screen)
}

func (g *GameWrapText) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 640, 480
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Day 1 Buat Visual Novel")

	fontFace := text.NewGoXFace(bitmapfont.Face)

	file, err := os.ReadFile("prologue.yaml")
	if err != nil {
		log.Fatal(err)
	}

	var scene Scene
	if err := yaml.Unmarshal(file, &scene); err != nil {
		log.Fatal(err)
	}

	textEngine := TextEngine{
		fontFace: fontFace,
	}

	g := &GameWrapText{
		scene:      scene,
		fontFace:   fontFace,
		textEngine: textEngine,
		cmdIndex:   0,
	}
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
