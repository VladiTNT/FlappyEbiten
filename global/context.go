package global

import (
	"github.com/VladiTNT/FlappyEbiten/res"
	"github.com/VladiTNT/ebitenplus"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Context struct {
	AudioContext *audio.Context
	AssetLoader  *ebitenplus.AssetLoader

	Textures     *Textures
	SoundEffects *SoundEffects
	MainFont     *text.GoTextFaceSource

	Debug     bool
	Highscore int

	ScreenWidth, ScreenHeight int
}

func NewContext() *Context {
	ctx := new(Context)

	ctx.AudioContext = audio.NewContext(48000)
	ctx.AssetLoader = ebitenplus.NewAssetLoader(res.Resources, func(err error) { panic(err) })

	ctx.Textures = NewTextures(ctx.AssetLoader)
	ctx.SoundEffects = NewSoundEffects(ctx.AssetLoader)
	ctx.MainFont = ctx.AssetLoader.LoadFont("fonts/PublicPixel-rv0pA.ttf")

	ctx.Debug = false
	ctx.Highscore = 0

	ctx.ScreenWidth = 320
	ctx.ScreenHeight = 240

	return ctx
}
