package music

import (
	"encoding/binary"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// NewClick shares the score's audio context and reuses one short stereo voice.
func NewClick() func(int) {
	const frames = sampleRate / 16
	pcm := make([]byte, frames*4)
	for i := range frames {
		t := float64(i) / sampleRate
		v := uint16(int16(8000 * math.Sin(2*math.Pi*740*t) * math.Exp(-95*t)))
		binary.LittleEndian.PutUint16(pcm[4*i:], v)
		binary.LittleEndian.PutUint16(pcm[4*i+2:], v)
	}
	player := audio.CurrentContext().NewPlayerFromBytes(pcm)
	return func(level int) {
		player.SetVolume(float64(level) / 100)
		if err := player.Rewind(); err == nil {
			player.Play()
		}
	}
}
