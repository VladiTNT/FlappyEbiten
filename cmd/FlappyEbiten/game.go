package main

import (
	"github.com/VladiTNT/FlappyEbiten/content/world"
	"github.com/VladiTNT/FlappyEbiten/global"
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct {
	Context      *global.Context
	CurrentScene ebitenplus.Scene
}

func NewGame() *Game {
	g := new(Game)

	g.Context = global.NewContext()
	g.CurrentScene = world.NewWorld(g.Context)

	return g
}

func (g *Game) Update() error {
	err := g.CurrentScene.Update()

	if scene := g.CurrentScene.Jump(); scene != nil {
		g.CurrentScene = scene
	}

	return err
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.CurrentScene.Draw(screen)
}

func (g *Game) Layout(w, h int) (int, int) {
	return g.Context.ScreenWidth, g.Context.ScreenHeight
}
