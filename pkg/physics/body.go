package physics

import (
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Body struct {
	Hitbox     ebitenplus.Rect
	VelX, VelY float64
}

func NewBody(hitbox ebitenplus.Rect) *Body {
	return &Body{
		Hitbox: hitbox,
		VelX:   0, VelY: 0,
	}
}

func (b *Body) Update() {
	// Add velocity to the body's position
	b.Hitbox.X += b.VelX
	b.Hitbox.Y += b.VelY
}

func (b *Body) DrawHitbox(screen *ebiten.Image) {
	x, y, w, h := float32(b.Hitbox.X), float32(b.Hitbox.Y), float32(b.Hitbox.W), float32(b.Hitbox.H)
	vector.StrokeRect(screen, x, y, w, h, 1, ebitenplus.RED, false)
}
