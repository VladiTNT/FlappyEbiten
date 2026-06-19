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
	Ground *Ground
	Bars   *Pair
}

func NewWorld(ctx *global.Context) *World {
	return &World{
		Ctx: ctx,

		Player: player.NewPlayer(ctx),
		Ground: NewGround(ctx),
		Bars:   NewPair(ctx),
	}
}

func (w *World) Update() error {
	w.Player.Update()
	w.Ground.Update()
	w.Bars.Update()

	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		w.Ctx.Debug = !w.Ctx.Debug
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	return nil
}

func (w *World) Draw(screen *ebiten.Image) {
	// Background
	opBackground := new(ebiten.DrawImageOptions)
	screen.DrawImage(w.Ctx.Textures.Background, opBackground)

	// Bars
	w.Bars.Draw(screen)
	if w.Ctx.Debug {
		w.Bars.DrawHitbox(screen)
	}

	// Player
	w.Player.Draw(screen)

	// Ground
	w.Ground.Draw(screen)
}

func (w *World) Jump() ebitenplus.Scene {
	return nil
}
