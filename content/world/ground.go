package world

import (
	"github.com/VladiTNT/FlappyEbiten/global"
	"github.com/hajimehoshi/ebiten/v2"
)

const GroundSpeed float64 = 1

type Ground struct {
	Context *global.Context
	X1, X2  float64
}

func NewGround(ctx *global.Context) *Ground {
	return &Ground{
		Context: ctx,
		X1:      0, X2: 320,
	}
}

func (g *Ground) Update() {
	g.X1 -= GroundSpeed
	g.X2 -= GroundSpeed

	if g.X1 <= -320 {
		g.X1 = 320
	}

	if g.X2 <= -320 {
		g.X2 = 320
	}
}

func (g *Ground) Draw(screen *ebiten.Image) {
	op1 := new(ebiten.DrawImageOptions)
	op1.GeoM.Translate(g.X1, 0)
	screen.DrawImage(g.Context.Textures.Ground, op1)

	op2 := new(ebiten.DrawImageOptions)
	op2.GeoM.Translate(g.X2, 0)
	screen.DrawImage(g.Context.Textures.Ground, op2)
}
