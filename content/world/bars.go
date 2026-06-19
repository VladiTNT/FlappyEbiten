package world

import (
	"math/rand"

	"github.com/VladiTNT/FlappyEbiten/global"
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	BarWidth  = 31
	BarHeight = 180

	BarSpeed = 1
	BarGap   = 55
)

type Pair struct {
	TopSprite    *ebiten.Image
	BottomSprite *ebiten.Image

	X float64
	// This Y value is the top of the gap between the bars.
	Y float64

	HasPoint bool
}

func NewPair(ctx *global.Context, x float64) *Pair {
	return &Pair{
		TopSprite:    ctx.Textures.TopBar,
		BottomSprite: ctx.Textures.BottomBar,

		X: x,
		Y: float64(rand.Intn(80) + 30),

		HasPoint: true,
	}
}

func (p *Pair) Update() {
	p.X -= BarSpeed
}

func (p *Pair) Draw(screen *ebiten.Image) {
	opTop := new(ebiten.DrawImageOptions)
	// Since Y is the top of the gap, to draw the sprite I subtract the BarHeight from it.
	opTop.GeoM.Translate(p.X, p.Y-BarHeight)
	screen.DrawImage(p.TopSprite, opTop)

	opBottom := new(ebiten.DrawImageOptions)
	// Since Y is the top of the gap, I add the BarGap to draw the bottom sprite.
	opBottom.GeoM.Translate(p.X, p.Y+BarGap)
	screen.DrawImage(p.BottomSprite, opBottom)
}

// This method returns the hitboxes which we can use for collision
func (p *Pair) Hitboxes() (ebitenplus.Rect, ebitenplus.Rect) {
	return ebitenplus.Rrect(p.X, p.Y-BarHeight-1, BarWidth, BarHeight),
		ebitenplus.Rrect(p.X, p.Y+BarGap, BarWidth, BarHeight)
}

func (p *Pair) DrawHitbox(screen *ebiten.Image) {
	box1, box2 := p.Hitboxes()
	x1, y1, w1, h1 := float32(box1.X), float32(box1.Y), float32(box1.W), float32(box1.H)
	x2, y2, w2, h2 := float32(box2.X), float32(box2.Y), float32(box2.W), float32(box2.H)

	vector.StrokeRect(screen, x1, y1, w1, h1, 1, ebitenplus.RED, false)
	vector.StrokeRect(screen, x2, y2, w2, h2, 1, ebitenplus.RED, false)
}
