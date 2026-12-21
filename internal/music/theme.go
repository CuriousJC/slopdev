package music

import "math"

// "Piggy Bank Parade" — 32 bars at 120 BPM. Each melody row is a bar of
// swung eighths in MIDI pitches. Zero rests, -1 holds the previous pitch.
type themeBar struct {
	chord string
	tune  [8]int
}

var parade = [...]themeBar{
	{"C", [8]int{76, 79, 0, 81, 79, -1, 76, 72}},
	{"A7", [8]int{73, -1, 76, 0, 69, 0, 0, 0}},
	{"Dm", [8]int{74, 77, 0, 79, 77, -1, 74, 69}},
	{"G7", [8]int{71, -1, 74, 0, 67, 0, 0, 0}},
	{"Em", [8]int{71, 74, 76, -1, 79, 0, 76, 74}},
	{"A7", [8]int{73, 76, 81, -1, 0, 79, 76, 73}},
	{"Dm", [8]int{74, -1, 69, 0, 74, 76, 77, 0}},
	{"G7", [8]int{79, -1, -1, 0, 0, 67, 71, 74}},

	{"C", [8]int{76, 79, 0, 81, 79, -1, 76, 72}},
	{"A7", [8]int{73, -1, 76, 0, 81, 0, 79, 76}},
	{"Dm", [8]int{77, 81, 0, 83, 81, -1, 77, 74}},
	{"G7", [8]int{71, -1, 74, 0, 79, 0, 0, 0}},
	{"F", [8]int{81, -1, 79, 77, 0, 72, 74, 77}},
	{"Fm", [8]int{80, -1, 77, 0, 72, -1, 68, 0}},
	{"C", [8]int{67, 72, 76, 0, 79, -1, 76, 0}},
	{"C7", [8]int{72, -1, -1, 0, 0, 0, 70, 72}},

	{"F", [8]int{69, -1, -1, 0, 72, 0, 77, 0}},
	{"F", [8]int{0, 76, 77, 79, 81, -1, 0, 0}},
	{"C", [8]int{67, -1, -1, 0, 72, 0, 76, 0}},
	{"C", [8]int{0, 74, 76, 77, 79, -1, 0, 0}},
	{"D7", [8]int{78, -1, 81, 0, 78, 76, 74, 0}},
	{"D7", [8]int{0, 69, 74, 76, 78, -1, 81, 0}},
	{"G7", [8]int{83, -1, 81, 79, 77, -1, 74, 0}},
	{"G7", [8]int{71, 0, 67, 0, 0, 67, 71, 74}},

	{"C", [8]int{76, 79, 0, 81, 79, -1, 76, 72}},
	{"A7", [8]int{73, -1, 76, 0, 69, 0, 0, 0}},
	{"Dm", [8]int{74, 77, 0, 79, 77, -1, 74, 69}},
	{"G7", [8]int{71, -1, 74, 0, 79, 0, 77, 74}},
	{"F", [8]int{72, 77, 81, -1, 0, 79, 77, 72}},
	{"Fm", [8]int{68, 72, 77, -1, 80, 0, 77, 0}},
	{"C", [8]int{79, 76, 0, 74, 72, -1, -1, 0}},
	{"G7", [8]int{0, 0, 0, 0, 0, 67, 71, 74}},
}

// Bass root and alternate, then three short offbeat chord tones.
var voicings = map[string][5]int{
	"C": {36, 43, 60, 64, 69}, "C7": {36, 43, 58, 64, 67},
	"A7": {45, 40, 61, 64, 67}, "Dm": {38, 45, 60, 65, 69},
	"G7": {43, 38, 59, 62, 65}, "Em": {40, 47, 59, 64, 67},
	"F": {41, 36, 57, 60, 65}, "Fm": {41, 36, 56, 60, 65},
	"D7": {38, 45, 60, 66, 69},
}

type instrument int

const (
	whistle instrument = iota
	mallet
	bass
	strum
	kick
	brush
)

func themeLoop() ([]byte, int64) {
	const beat = sampleRate / 2
	const frames = len(parade) * 4 * beat
	left, right := make([]float64, frames), make([]float64, frames)
	type sound struct {
		voice         instrument
		pitch, length int
	}
	cache := make(map[sound][]float64)
	for i, bar := range parade {
		// The offbeat lands three fifths of the way through each beat.
		at := func(step int) int { return (4*i+step/2)*beat + step%2*beat*3/5 }
		play := func(v instrument, pitch, step, length int, gain, pan float64) {
			key := sound{v, pitch, length}
			if cache[key] == nil {
				cache[key] = tone(v, pitch, length)
			}
			start := at(step)
			for j, x := range cache[key] {
				k := (start + j) % frames
				left[k] += x * gain * (1 - pan)
				right[k] += x * gain * (1 + pan)
			}
		}
		ch := voicings[bar.chord]
		bridge := i >= 16 && i < 24
		for step, pitch := range bar.tune {
			if pitch <= 0 {
				continue
			}
			end := step + 1
			for end < len(bar.tune) && bar.tune[end] == -1 {
				end++
			}
			length := (at(end) - at(step)) * 4 / 5
			if bridge {
				play(mallet, pitch, step, length, .48, .18)
			} else {
				play(whistle, pitch, step, length, .32, -.08)
				if i >= 24 || (i >= 8 && step == 0) {
					play(mallet, pitch-12, step, length, .23, .28)
				}
			}
		}
		for b := range 4 {
			if i%8 == 7 && b >= 2 {
				break
			}
			if b%2 == 0 {
				play(bass, ch[b/2], 2*b, beat*3/4, .53, 0)
				if !bridge {
					play(kick, 0, 2*b, beat/3, .32, 0)
				}
			} else {
				play(brush, 0, 2*b, beat/4, .14, .22)
			}
			if !bridge || b%2 == 0 {
				for _, pitch := range ch[2:] {
					play(strum, pitch, 2*b+1, beat/4, .105, -.27)
				}
			}
		}
		if bar.tune[6] == 0 && bar.tune[7] == 0 {
			play(mallet, ch[3]+12, 6, beat/3, .30, .35)
			play(mallet, ch[4]+12, 7, beat/3, .33, .35)
		}
	}
	return encodeLoop(left, right)
}

func tone(v instrument, pitch, length int) []float64 {
	freq := 440 * math.Exp2(float64(pitch-69)/12)
	release := sampleRate / 18
	if v == mallet {
		release = sampleRate / 3
	}
	out := make([]float64, length+release)
	noise := newNoise(173)
	var prev float64
	for j := range out {
		t := float64(j) / sampleRate
		p := 2 * math.Pi * freq * t
		var x float64
		switch v {
		case whistle:
			// Scoop into each note and let longer notes wobble slightly.
			p -= .6 * (1 - math.Exp(-80*t))
			p += .12 * math.Sin(34*t) * min(1, 5*t)
			x = (math.Sin(p) + .19*math.Sin(2*p) + .1*math.Sin(3*p)) * math.Exp(-1.7*t) * min(1, 80*t)
		case mallet:
			x = math.Exp(-5*t) * (math.Sin(p) + .43*math.Sin(4.01*p)*math.Exp(-19*t))
		case bass:
			x = math.Exp(-3*t) * (math.Sin(p) + .48*math.Sin(2*p) + .18*math.Sin(3*p))
		case strum:
			x = math.Exp(-12*t) * (math.Sin(p) + .42*math.Sin(2*p) + .24*math.Sin(3*p))
		case kick:
			x = math.Sin(2*math.Pi*(55*t+2*(1-math.Exp(-45*t)))) * math.Exp(-18*t)
		case brush:
			n := noise.next()
			x = (n - prev) * math.Exp(-26*t)
			prev = n
		}
		out[j] = x * min(1, t*350) * min(1, float64(len(out)-1-j)/float64(release))
	}
	return out
}
