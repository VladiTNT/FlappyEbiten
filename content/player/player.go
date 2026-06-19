package player

import (
	"time"

	"github.com/VladiTNT/FlappyEbiten/global"
	"github.com/VladiTNT/FlappyEbiten/pkg/physics"
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	PlayerAnimationDelay         = 200 * time.Millisecond
	GravityForce         float64 = 0.2
	GravityMaxVelocity   float64 = 5
	PlayerJumpForce      float64 = 3.5
)

type Player struct {
	Context *global.Context
	Sprite  *ebitenplus.Animation
	Body    *physics.Body
}

func NewPlayer(ctx *global.Context) *Player {
	frames := ebitenplus.ParseSpriteSheet(ctx.Textures.BirdSpriteSheet, 4, 16, 16, 2)

	return &Player{
		Context: ctx,
		Sprite:  ebitenplus.NewAnimation(PlayerAnimationDelay, frames),
		Body:    physics.NewBody(ebitenplus.Rrect(40, 40, 16, 16)),
	}
}

func (p *Player) Update() {
	// Gravity
	physics.ApplyGravity(p.Body, GravityForce, GravityMaxVelocity)

	// Jump
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		p.Body.VelY = -PlayerJumpForce
	}

	// Physics update
	p.Body.Update()
}

func (p *Player) Draw(screen *ebiten.Image) {
	// Draw player sprite
	opPlayer := new(ebiten.DrawImageOptions)
	opPlayer.GeoM.Translate(p.Body.Hitbox.X, p.Body.Hitbox.Y)
	screen.DrawImage(p.Sprite.Play(), opPlayer)

	// Debug hitbox
	if p.Context.Debug {
		p.Body.DrawHitbox(screen)
	}
}
