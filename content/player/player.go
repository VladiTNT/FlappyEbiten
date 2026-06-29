package player

import (
	"time"

	"github.com/VladiTNT/FlappyEbiten/global"
	"github.com/VladiTNT/FlappyEbiten/pkg/physics"
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	PlayerAnimationDelay = 200 * time.Millisecond
	GravityForce         = 0.2
	GravityMaxVelocity   = 5
	PlayerJumpForce      = 3.5
	PlayerHitboxOffset   = 4
)

type Player struct {
	Context *global.Context
	Sprite  *ebitenplus.Animation
	Body    *physics.Body
	Angle   float64

	JumpPlayer *audio.Player
}

func NewPlayer(ctx *global.Context) *Player {
	frames := ebitenplus.ParseSpriteSheet(ctx.Textures.BirdSpriteSheet, 4, 16, 16, 2)

	return &Player{
		Context: ctx,
		Sprite:  ebitenplus.NewAnimation(PlayerAnimationDelay, frames),
		Body:    physics.NewBody(ebitenplus.Rrect(40+PlayerHitboxOffset, 40+PlayerHitboxOffset, 8, 8)),
		Angle:   0,

		JumpPlayer: ctx.AudioContext.NewPlayerF32FromBytes(ctx.SoundEffects.Jump),
	}
}

func (p *Player) Update() {
	// Gravity
	physics.ApplyGravity(p.Body, GravityForce, GravityMaxVelocity)

	// Jump
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		p.Body.VelY = -PlayerJumpForce

		// Audio for jump
		p.JumpPlayer.Rewind()
		p.JumpPlayer.Play()
	}

	// Angle is determined by Y velocity
	p.Angle = p.Body.VelY / 6

	// Physics update
	p.Body.Update()
}

func (p *Player) Draw(screen *ebiten.Image) {
	opPlayer := new(ebiten.DrawImageOptions)

	// Proper rotation
	opPlayer.GeoM.Translate(-8, -8)
	opPlayer.GeoM.Rotate(p.Angle)
	opPlayer.GeoM.Translate(8, 8)

	// Move to actual position of the bird with the proper offset for the hitbox.
	opPlayer.GeoM.Translate(p.Body.Hitbox.X-PlayerHitboxOffset, p.Body.Hitbox.Y-PlayerHitboxOffset)

	screen.DrawImage(p.Sprite.Play(), opPlayer)
}
