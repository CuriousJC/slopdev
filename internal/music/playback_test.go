//go:build review

package music

import (
	"math"
	"os"
	"testing"
)

func TestReviewPlayback(t *testing.T) {
	midi, err := os.ReadFile("../../assets/duello.mid")
	if err != nil {
		t.Fatal(err)
	}
	for _, valid := range []bool{true, false} {
		if !valid {
			midi = nil
		}
		var s Soundtrack
		s.Start(midi, 50)
		if s.theme == nil || s.theme.IsPlaying() || (s.intro != nil) != valid {
			t.Fatal("unexpected splash playback")
		}
		if valid && math.Abs(s.intro.Volume()-.035) > .00001 {
			t.Fatal("expected 0.035 intro gain at half volume")
		}
		s.FadeIntro(50, .5)
		if valid && (!s.intro.IsPlaying() || math.Abs(s.intro.Volume()-.0175) > .00001) {
			t.Fatal("intro did not follow the splash fade")
		}
		s.EndIntro()
		player := s.theme
		for _, level := range []int{50, 0, 50, 100} {
			s.PlayTheme(level)
			if !s.ThemePlaying() || s.theme != player || math.Abs(player.Volume()-.35*float64(level)/100) > .00001 {
				t.Fatalf("theme playback at level %d", level)
			}
		}
		if err := player.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
