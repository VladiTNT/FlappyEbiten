package player

import (
	"time"

	"github.com/VladiTNT/FlappyEbiten/global"
	"github.com/VladiTNT/ebitenplus"
)

const PlayerAnimationDelay = 200 * time.Millisecond

type Player struct {
	Sprite *ebitenplus.Animation
}

func NewPlayer(ctx *global.Context) *Player {
	frames := ebitenplus.ParseSpriteSheet(ctx.Textures.BirdSpriteSheet, 4, 16, 16, 2)

	return &Player{
		Sprite: ebitenplus.NewAnimation(PlayerAnimationDelay, frames),
	}
}
