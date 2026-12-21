package music

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestThemeLoop(t *testing.T) {
	pcm, size := themeLoop()
	if size != 64*sampleRate*frameBytes || len(pcm)-int(size) != sampleRate*frameBytes/10 {
		t.Fatal("unexpected phrase or blend length")
	}
	if !bytes.Equal(pcm[size:], pcm[:len(pcm)-int(size)]) {
		t.Fatal("blend must continue into the first bar")
	}
	for ch := range 2 {
		sample := func(i int64) float64 {
			return float64(int16(binary.LittleEndian.Uint16(pcm[i+int64(ch*2):]))) / 32768
		}
		var power float64
		for i := int64(0); i < size; i += frameBytes {
			x := sample(i)
			power += x * x
			if math.Abs(x) > targetPeak+.001 {
				t.Fatal("peak exceeds headroom")
			}
		}
		if power == 0 || math.Abs(sample(0)-sample(size-frameBytes)) > .01 {
			t.Fatal("silent channel or discontinuity at loop boundary")
		}
		t.Logf("channel %d RMS %.1f dBFS", ch, 10*math.Log10(power/float64(size/frameBytes)))
	}
}
