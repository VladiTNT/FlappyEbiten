package global

import (
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
)

type Textures struct {
	BirdSpriteSheet   *ebiten.Image
	Ground            *ebiten.Image
	Background        *ebiten.Image
	TopBar, BottomBar *ebiten.Image
}

func NewTextures(al *ebitenplus.AssetLoader) *Textures {
	bars := al.LoadSpriteSheet("img/bars.png", 2, 32, 180, 2)
	bottomBar := bars[0]
	topBar := bars[1]

	return &Textures{
		BirdSpriteSheet: al.LoadImage("img/bird.png"),
		Ground:          al.LoadImage("img/ground.png"),
		Background:      al.LoadImage("img/background.png"),
		TopBar:          topBar, BottomBar: bottomBar,
	}
}
