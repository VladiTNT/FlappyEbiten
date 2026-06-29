package world

import (
	"fmt"
	"slices"
	"time"

	"github.com/VladiTNT/FlappyEbiten/content/player"
	"github.com/VladiTNT/FlappyEbiten/global"
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/text/language"
)

const (
	GroundY  = 192
	CeilingY = -20
)

type State int

const (
	Menu State = iota
	Playing
	Dying
)

type World struct {
	Alive bool

	Ctx         *global.Context
	TextPrinter *ebitenplus.Printer

	CurrentState State
	TimeOfDeath  time.Time
	Score        int

	Player *player.Player
	Ground *Ground
	Bars   []*Pair

	DeathPlayer *audio.Player
	ScorePlayer *audio.Player
}

func NewWorld(ctx *global.Context) *World {
	return &World{
		Alive: true,

		Ctx:         ctx,
		TextPrinter: ebitenplus.NewPrinter(ctx.MainFont, text.DirectionLeftToRight, 8, language.English),

		CurrentState: Menu,
		TimeOfDeath:  time.Now(),
		Score:        0,

		Player: player.NewPlayer(ctx),
		Ground: NewGround(ctx),
		Bars:   []*Pair{NewPair(ctx, 320), NewPair(ctx, 320+160), NewPair(ctx, 320+320)},

		DeathPlayer: ctx.AudioContext.NewPlayerF32FromBytes(ctx.SoundEffects.Death),
		ScorePlayer: ctx.AudioContext.NewPlayerF32FromBytes(ctx.SoundEffects.Score),
	}
}

func (w *World) Update() error {
	// If the game has started
	if w.CurrentState == Playing {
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
	}

	// Collision logic and score
	for _, bar := range w.Bars {
		h1, h2 := bar.Hitboxes()
		if w.Player.Body.Hitbox.Overlaps(h1) || w.Player.Body.Hitbox.Overlaps(h2) {
			w.Death()
		}

		// Score
		if bar.X == w.Player.Body.Hitbox.X && bar.HasPoint {
			w.Score++
			bar.HasPoint = false

			// Score sound effect
			w.ScorePlayer.Rewind()
			w.ScorePlayer.Play()

			// Highscore
			if w.Score > w.Ctx.Highscore {
				w.Ctx.Highscore = w.Score
			}
		}
	}

	// Ground collision
	if w.Player.Body.Hitbox.MaxY() >= GroundY {
		w.Death()
	}

	// Ceiling collision
	if w.Player.Body.Hitbox.Y <= CeilingY {
		w.Death()
	}

	// Check if the player has died and wait for 5 seconds
	if w.CurrentState == Dying && time.Since(w.TimeOfDeath) >= 5*time.Second {
		w.Alive = false
	}

	// Exit menu screen and start playing
	if w.CurrentState == Menu {
		if inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			w.CurrentState = Playing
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

	// Menu thing
	if w.CurrentState == Menu {
		w.TextPrinter.Print(screen, "Press Up/Space to jump!", ebitenplus.Vvec(0, 232))
	}

	// Debug
	if w.Ctx.Debug {
		for _, bar := range w.Bars {
			bar.DrawHitbox(screen)
		}
		w.Player.Body.DrawHitbox(screen)
		vector.StrokeRect(screen, 0, GroundY, 320, 10, 1, ebitenplus.RED, false)
	}

	w.TextPrinter.Print(screen, fmt.Sprintf("Score: %d\nHighscore: %d", w.Score, w.Ctx.Highscore), ebitenplus.Vvec(0, 0))
}

func (w *World) Jump() ebitenplus.Scene {
	if !w.Alive {
		return NewWorld(w.Ctx)
	}

	return nil
}

func (w *World) Death() {
	if w.CurrentState != Dying {
		w.CurrentState = Dying

		// Play death sound
		w.DeathPlayer.Rewind()
		w.DeathPlayer.Play()

		w.TimeOfDeath = time.Now()
	}
}
