package music

// MIDI playback adapted from DUELLO c9058460. See assets/DUELLO-LICENSE.txt.
import (
	"bytes"
	"github.com/hajimehoshi/ebiten/v2/audio"
)

func Start(midi []byte, volume int) (*audio.Player, error) {
	score, err := parseSMF(midi)
	if err != nil {
		return nil, err
	}
	pcm, length := render(score)
	ctx := audio.NewContext(sampleRate)
	p, err := ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(pcm), length))
	if err != nil {
		return nil, err
	}
	p.SetVolume(float64(volume) * 0.002)
	p.Play()
	return p, nil
}
