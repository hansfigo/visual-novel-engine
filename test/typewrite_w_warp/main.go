package main

import (
	"image/color"
	"log"
	"strings"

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

type GameWrapText struct {
	fullText        string
	frameCounter    int
	typeWriterCount int
	fontFace        text.Face
	listText        []string
}

func (g *GameWrapText) Update() error {
	g.listText = wrapText(g.fullText, 600, g.fontFace)

	if g.frameCounter%2 == 0 {
		if g.typeWriterCount < len(g.fullText) {
			g.typeWriterCount++
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		isTyping := g.typeWriterCount < len(g.fullText)
		if isTyping {
			// jika masih mengetik, buat jumlah jatah karakter tampil = jumlah fulltext, sehingga langsung muncul semua, skip.
			g.typeWriterCount = len(g.fullText)
		}
	}

	g.frameCounter++

	return nil
}

func (g *GameWrapText) Draw(screen *ebiten.Image) {

	textOp := &text.DrawOptions{}
	textOp.LineSpacing = 12
	textOp.ColorScale.ScaleWithColor(color.White)

	currentX := 10.0
	currentY := 10.0

	// 1. buat varialble untuk menampung text yg udah diprocess (local/non-global)
	// 2. looping array text yg akan dirender
	// 3. hitung endIndex, jumlah karakter yg ditampilkan di turn ini
	// 4. buat validasi, kalau jatahnya negatif, buat jadi 0 artinya jangan tampilkan apa apa
	// 5. kalau jatah turn ini, lebih besar dari pada jatah line aslinya, maka buat jatahnya sesuai panjang teks lineini, supaya muncul semua
	// 6. jika jatahnya lebih dari 0, maka render

	// typewriterCount = total huruf yg harusnya sudah dirender
	// processed = jumlah huruf yg sudah dirender diLINE sebelumnya
	// endIndex = jumlah huruf yg akan dirender diLINE ini, sisa dari typewriterCount - processed

	processed := 0

	for _, line := range g.listText {
		endIndex := g.typeWriterCount - processed

		if endIndex < 0 {
			endIndex = 0
		}

		if endIndex > len(line) {
			endIndex = len(line)
		}

		if endIndex > 0 {
			textOp.GeoM.Reset()
			textOp.GeoM.Translate(currentX, currentY)
			text.Draw(screen, line[:endIndex], g.fontFace, textOp)

			currentY += 12.0
		}

		processed += len(line + " ")
	}

}

func (g *GameWrapText) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 640, 480
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Day 2 Buat Visual Novel")
	fontFace := text.NewGoXFace(bitmapfont.Face)

	mainText := "Mengingat ini cerita yang sangat personal buat kamu, bagian mana dari Penderitaan di Tower itu yang paling ingin kamu sampaikan ke pembaca? Apakah rasa sepinya, atau rasa nggak berdayanya? Kita bisa sesuaikan elemen metanya dari sana. Metafiction sering banget membahas proses kreatif itu sendiri. Misalnya: cerita tentang seorang penulis yang sedang menulis novel, dan apa yang dia tulis mulai mempengaruhi realita di dalam bukunya. Ini menciptakan efek cermin (Mise-en-abyme) yang berlapis-lapis."

	g := &GameWrapText{
		fullText:        mainText,
		frameCounter:    0,
		typeWriterCount: 0,
		fontFace:        fontFace,
	}

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
