package main

import (
	"image/color"
	_ "image/jpeg"
	"log"
	"os"
	"strings"

	"github.com/hajimehoshi/bitmapfont/v4"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	pages           []Page
	pageIndex       int // Halaman (Layar) saat ini
	lineIndex       int // Baris ke berapa di halaman ini
	fontFace        text.Face
	counter         int
	isPaused        bool
	bgImage         *ebiten.Image
	pauseSelection  int // 0: Lanjut, 1: Keluar
	typewriterCount int // Jumlah karakter yang muncul saat ini (efek ngetik)
}

func (g *Game) Update() error {
	if g.isPaused {
		if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
			g.pauseSelection--
			if g.pauseSelection < 0 {
				g.pauseSelection = 1
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
			g.pauseSelection++
			if g.pauseSelection > 1 {
				g.pauseSelection = 0 // Mentok bawah pindah ke atas
			}
		}

		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			if g.pauseSelection == 0 {
				g.isPaused = false
			} else {
				os.Exit(0)
			}
		}
		return nil
	}

	rawText := g.pages[g.pageIndex].Lines[g.lineIndex]
	cleanText := strings.Join(strings.Fields(rawText), " ")
	maxLen := len(cleanText)

	if g.counter%2 == 0 {
		if g.typewriterCount < maxLen {
			g.typewriterCount++
		}
	}

	// Logic Game: Ganti teks jika tekan spasi
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {

		// Jika teks belum selesai diketik, selesaikan dulu (Skip effect)
		if g.typewriterCount < maxLen {
			g.typewriterCount = maxLen
		} else {
			// Jika sudah selesai, baru lanjut ke baris/halaman berikutnya
			currentPage := g.pages[g.pageIndex]

			// Jika belum di baris terakhir halaman ini, lanjut baris (stacking)
			if g.lineIndex < len(currentPage.Lines)-1 {
				g.lineIndex++
				g.typewriterCount = 0 // Reset untuk baris baru
			} else {
				// Jika sudah baris terakhir, ganti halaman (clear screen)
				g.pageIndex++
				g.lineIndex = 0       // Reset baris
				g.typewriterCount = 0 // Reset typewriter

				// Loop balik ke awal jika habis
				if g.pageIndex >= len(g.pages) {
					g.pageIndex = 0
				}
			}
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.isPaused = !g.isPaused
	}

	g.counter++
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	//LOAD bg
	if g.bgImage != nil {
		op := &ebiten.DrawImageOptions{}
		imgW, imgH := g.bgImage.Bounds().Dx(), g.bgImage.Bounds().Dy()
		screenW, screenH := screen.Bounds().Dx(), screen.Bounds().Dy()
		op.GeoM.Scale(float64(screenW)/float64(imgW), float64(screenH)/float64(imgH))
		screen.DrawImage(g.bgImage, op)
	} else {
		screen.Fill(color.Black)
	}

	currentYPauseMenu := 10.0

	if g.isPaused {
		vector.FillRect(screen, 0, 0, float32(screen.Bounds().Dx()), float32(screen.Bounds().Dy()), color.RGBA{0, 0, 0, 64}, false)

		options := []string{"Continue", "Exit"}

		for i, textStr := range options {
			textOp := &text.DrawOptions{}
			textOp.GeoM.Translate(10, currentYPauseMenu)
			currentYPauseMenu += 16

			if i == g.pauseSelection {
				textOp.ColorScale.ScaleWithColor(color.White)
			} else {
				textOp.ColorScale.ScaleWithColor(color.RGBA{200, 200, 200, 255})
			}

			text.Draw(screen, textStr, g.fontFace, textOp)
		}
		return
	}

	textOp := &text.DrawOptions{}
	textOp.LineSpacing = 12
	textOp.ColorScale.ScaleWithColor(color.White)

	currentY := 10.0
	bounds := screen.Bounds()
	maxWidth := bounds.Dx() - 20

	currentPage := g.pages[g.pageIndex]

	for i := 0; i <= g.lineIndex; i++ {
		rawText := currentPage.Lines[i]
		wrappedLines := wrapText(g.fontFace, rawText, maxWidth)

		visibleChars := -1

		if i == g.lineIndex {
			visibleChars = g.typewriterCount
		}

		charsProcessed := 0
		for j, line := range wrappedLines {
			lineTextToDraw := line

			if visibleChars >= 0 {
				lineLen := len(line)
				if charsProcessed+lineLen <= visibleChars {
					lineTextToDraw = line
				} else if charsProcessed < visibleChars {
					end := visibleChars - charsProcessed
					lineTextToDraw = line[:end]
				} else {
					lineTextToDraw = ""
				}
				charsProcessed += lineLen
				if j < len(wrappedLines)-1 {
					charsProcessed++
				}
			}

			if i == g.lineIndex && j == len(wrappedLines)-1 {
				cleanText := strings.Join(strings.Fields(rawText), " ")
				if g.typewriterCount >= len(cleanText) {
					if g.counter%60 < 30 {
						lineTextToDraw += " ▼"
					}
				}
			}

			if lineTextToDraw != "" {
				textOp.GeoM.Reset()
				textOp.GeoM.Translate(10, currentY)
				text.Draw(screen, lineTextToDraw, g.fontFace, textOp)
			}

			_, h := text.Measure(line, g.fontFace, textOp.LineSpacing)
			currentY += h
		}
		currentY += 6
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Day 2 Buat Visual Novel")

	audioContext := audio.NewContext(44100)

	f, err := os.Open("bgm_0.mp3")
	if err != nil {
		log.Fatal(err)
	}

	d, err := mp3.DecodeWithSampleRate(44100, f)
	if err != nil {
		log.Fatal(err)
	}

	loop := audio.NewInfiniteLoop(d, d.Length())

	player, err := audioContext.NewPlayer(loop)
	if err != nil {
		log.Fatal(err)
	}
	player.Play()

	bgImage, _, err := ebitenutil.NewImageFromFile("ima_31c.jpg")
	if err != nil {
		log.Println("Gagal load background:", err)
		bgImage = nil
	}

	fontFace := text.NewGoXFace(bitmapfont.Face)

	pages, err := loadStory("story.json")
	if err != nil {
		log.Fatal("Gagal load story:", err)
	}

	g := &Game{
		pages:     pages,
		fontFace:  fontFace,
		pageIndex: 0,
		lineIndex: 0,
		bgImage:   bgImage,
	}

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
