package main

import (
	"image/color"
	"log"
	"strings"

	"github.com/hajimehoshi/bitmapfont/v4"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// logikanya
// split kalimat agar menjadi kata
// hitung panjang kata dan cek apakah masih muat di screen
// jika tidak muat maka enter
// jika muat maka lanjut

func wrapText(txt string, maxWidth int, face text.Face) []string {
	// ["ciel", "cakep", "banget", "astaga"]
	words := strings.Fields(txt)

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
	// Karena kita scale 2x, maka limit widthnya dibagi 2 (600 / 2 = 300)
	g.listText = wrapText(g.fullText, 300, g.fontFace)
	return nil
}

func (g *GameWrapText) Draw(screen *ebiten.Image) {
	textOp := &text.DrawOptions{}
	textOp.LineSpacing = 12
	textOp.ColorScale.ScaleWithColor(color.White)

	currentX := 10.0
	currentY := 10.0

	for _, line := range g.listText {
		textOp.GeoM.Reset()
		textOp.GeoM.Scale(2, 2) // Perbesar font 2x
		textOp.GeoM.Translate(currentX, currentY)
		text.Draw(screen, line, g.fontFace, textOp)
		currentY += 24.0 // Spacing juga dikali 2 (12 * 2)
	}
}

func (g *GameWrapText) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 640, 480
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Day 2 Buat Visual Novel")
	fontFace := text.NewGoXFace(bitmapfont.Face)

	mainText := `“Pengetahuan….apakah itu anugerah atau kutukan?”\n
Pertanyaan itu setiap malam datang tak diundang. Ia mendobrak masuk ke dalam kepalaku, bising seperti suara tukang di minggu pagi yang mengusik ketenanganku.\n
Awalnya aku mengira pengetahuan itu lentera.\n
Bayangkan tersesat di hutan gelap dimana cahaya bulan tak bisa menembus daun yang lebat, tanah tertutup akar-akar tebal melilit seperti ular. Saat orang lain meraba raba dalam ketakutan tanpa tahu arah. Aku menggenggam cahaya. Aku bisa melihat ranting tajam, aku tahu mana jurang tersembunyi. Kepalaku tetap dingin, aku punya kendali. Cahaya ini membuatku merasa pencipta hutan ini.

Namun aku lupa…
Semakin terang cahayanya, semakin jelas pandanganku, tapi ia semakin menyakiti tanganku dengan panasnya, memaksa untuk melihat sesuatu yang seharusnya tetap bersembunyi, bayangan hitam pekat yang mengawasiku di balik pepohonan. Bagaimana mungkin logika sesederhana itu bisa luput dari pikiranku ? Aku pun sadar, bahwa aku tak berdaya di hutan terkutuk ini.

Lihatlah langit itu. Membentang luas membelah dunia. Menjulang tinggi tak terjangkau tangan.

Dulu saat pesawat dengan suara gemuruhnya melintas menembus awan, aku melihat suatu keajaiban. Sebuah besi raksasa yang berani melawan hukum alam, melambangkan kemegahan karya manusia. Sungguh pemandangan menawan bagi siapapun yang mendongak ke arahnya.

Tapi sekarang ? pengetahuan merebut semua kekagumanku.

Setiap aku menatap ke langit, aku tak melihat keajaiban lagi. Kini yang tampak hanya ribuan baut melayang yang bisa lepas kapan saja dan ratusan nyawa yang sedang bertaruh di ketinggian puluhan ribu kaki. Ia berhasil menaklukkan langit, tapi begitu rapuh. Bahkan seekor burung kecil bisa menjatuhkannya ke bumi.

Ternyata, pengetahuan tak memberikanku anugerah, ia hanya melipat gandakan rasa takutku.`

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
