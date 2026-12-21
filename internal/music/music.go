package music

// MIDI playback adapted from DUELLO c9058460. See assets/DUELLO-LICENSE.txt.
import (
	"bytes"
	"log"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// Soundtrack owns both players. Only the splash changes the track.
// Menus, gameplay and mute changes leave the theme at its current position.
type Soundtrack struct {
	intro, theme *audio.Player
}

const (
	// Match DUELLO. The splash deliberately plays at one fifth of the theme gain.
	fullVolume = 0.35
	introTrim  = 0.20
)

func gain(level int) float64 {
	return fullVolume * float64(max(0, min(100, level))) / 100
}

func newLoop(pcm []byte, length int64) (*audio.Player, error) {
	return audio.CurrentContext().NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(pcm), length))
}

func newIntro(midi []byte) (*audio.Player, error) {
	score, err := parseSMF(midi)
	if err != nil {
		return nil, err
	}
	return newLoop(render(score))
}

// Start plays the intro immediately while preparing the theme. A failed
// track leaves the other track and sound effects available.
func (s *Soundtrack) Start(midi []byte, level int) {
	if audio.CurrentContext() == nil {
		audio.NewContext(sampleRate)
	}
	var err error
	s.intro, err = newIntro(midi)
	if err != nil {
		log.Printf("music: intro: %v", err)
	} else {
		s.FadeIntro(level, 1)
		s.intro.Play()
	}
	s.theme, err = newLoop(themeLoop())
	if err != nil {
		log.Printf("music: theme: %v", err)
	}
}

func (s *Soundtrack) FadeIntro(level int, remaining float64) {
	if s.intro != nil {
		s.intro.SetVolume(gain(level) * introTrim * remaining)
	}
}

func (s *Soundtrack) EndIntro() {
	if s.intro != nil {
		if err := s.intro.Close(); err != nil {
			log.Printf("music: closing intro: %v", err)
		}
		s.intro = nil
	}
}

func (s *Soundtrack) PlayTheme(level int) {
	if s.theme == nil {
		return
	}
	s.theme.SetVolume(gain(level))
	if !s.theme.IsPlaying() {
		s.theme.Play()
	}
}

func (s *Soundtrack) ThemePlaying() bool {
	return s.intro == nil && s.theme != nil && s.theme.IsPlaying()
}
