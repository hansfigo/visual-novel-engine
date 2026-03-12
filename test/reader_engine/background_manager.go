package main

import "github.com/hajimehoshi/ebiten/v2"

type BackgroundManager struct {
	currentImage *ebiten.Image
}

func (b *BackgroundManager) SetImage(image *ebiten.Image) {
	b.currentImage = image
}

func (b *BackgroundManager) Draw(screen *ebiten.Image) {
	if b.currentImage != nil {
		screen.DrawImage(b.currentImage, nil)
	}
}
