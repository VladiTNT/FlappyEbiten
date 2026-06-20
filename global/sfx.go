package global

import "github.com/VladiTNT/ebitenplus"

type SoundEffects struct {
	Jump  ebitenplus.RawAudio
	Score ebitenplus.RawAudio
	Death ebitenplus.RawAudio
}

func NewSoundEffects(al *ebitenplus.AssetLoader) *SoundEffects {
	return &SoundEffects{
		Jump:  al.LoadRawAudio("audio/jump.wav", ebitenplus.WAV),
		Score: al.LoadRawAudio("audio/score.wav", ebitenplus.WAV),
		Death: al.LoadRawAudio("audio/death.wav", ebitenplus.WAV),
	}
}
