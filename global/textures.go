package global

import (
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
)

type Textures struct {
	BirdSpriteSheet *ebiten.Image
	Ground          *ebiten.Image
	Background      *ebiten.Image
}

func NewTextures(al *ebitenplus.AssetLoader) *Textures {
	return &Textures{
		BirdSpriteSheet: al.LoadImage("img/bird.png"),
		Ground:          al.LoadImage("img/ground.png"),
		Background:      al.LoadImage("img/background.png"),
	}
}
