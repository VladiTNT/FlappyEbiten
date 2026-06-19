package world

import (
	"github.com/VladiTNT/FlappyEbiten/content/player"
	"github.com/VladiTNT/FlappyEbiten/global"
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type World struct {
	Ctx *global.Context

	Player *player.Player
}

func NewWorld(ctx *global.Context) *World {
	return &World{
		Ctx: ctx,

		Player: player.NewPlayer(ctx),
	}
}

func (w *World) Update() error {

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	return nil
}

func (w *World) Draw(screen *ebiten.Image) {
	// Background
	opBackground := new(ebiten.DrawImageOptions)
	screen.DrawImage(w.Ctx.Textures.Background, opBackground)

	// Player
	opPlayer := new(ebiten.DrawImageOptions)
	opPlayer.GeoM.Translate(40, 40)
	screen.DrawImage(w.Player.Sprite.Play(), opPlayer)

	// Ground
	opGround := new(ebiten.DrawImageOptions)
	screen.DrawImage(w.Ctx.Textures.Ground, opGround)
}

func (w *World) Jump() ebitenplus.Scene {
	return nil
}
