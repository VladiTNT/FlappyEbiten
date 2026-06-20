package world

import (
	"fmt"
	"slices"

	"github.com/VladiTNT/FlappyEbiten/content/player"
	"github.com/VladiTNT/FlappyEbiten/global"
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type World struct {
	Ctx   *global.Context
	Score int

	Player *player.Player
	Ground *Ground
	Bars   []*Pair

	ScorePlayer *audio.Player
}

func NewWorld(ctx *global.Context) *World {
	return &World{
		Ctx:   ctx,
		Score: 0,

		Player: player.NewPlayer(ctx),
		Ground: NewGround(ctx),
		Bars:   []*Pair{NewPair(ctx, 320), NewPair(ctx, 320+160), NewPair(ctx, 320+320)},

		ScorePlayer: ctx.AudioContext.NewPlayerF32FromBytes(ctx.SoundEffects.Score),
	}
}

func (w *World) Update() error {
	w.Player.Update()
	w.Ground.Update()

	// Add and remove bars as they move left
	for i, bar := range w.Bars {
		if bar.X <= -48 {
			w.Bars = slices.Delete(w.Bars, i, i+1)
			w.Bars = append(w.Bars, NewPair(w.Ctx, 640-368+160))
			break
		}
	}

	// Bars
	for _, bar := range w.Bars {
		bar.Update()
	}

	// Collision logic and score
	for _, bar := range w.Bars {
		h1, h2 := bar.Hitboxes()
		if w.Player.Body.Hitbox.Overlaps(h1) || w.Player.Body.Hitbox.Overlaps(h2) {
			return ebiten.Termination
		}

		// Score
		if bar.X == w.Player.Body.Hitbox.X && bar.HasPoint {
			w.Score++
			bar.HasPoint = false

			// Score sound effect
			w.ScorePlayer.Rewind()
			w.ScorePlayer.Play()
		}
	}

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
	for _, bar := range w.Bars {
		bar.Draw(screen)
	}

	// Player
	w.Player.Draw(screen)

	// Ground
	w.Ground.Draw(screen)

	// Debug
	if w.Ctx.Debug {
		for _, bar := range w.Bars {
			bar.DrawHitbox(screen)
		}
		w.Player.Body.DrawHitbox(screen)
	}

	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Score: %d", w.Score), 0, 0)
}

func (w *World) Jump() ebitenplus.Scene {
	return nil
}
