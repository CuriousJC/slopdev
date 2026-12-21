package ui

import "github.com/hajimehoshi/ebiten/v2"

// Both token masters and all six yaw views share a centered 90% footprint.
const footprint = .9

func (r Renderer) icon(dst *ebiten.Image, id string, x, y, size float32) {
	if size > 0 {
		sprite(dst, r.Icons[id], float64(x), float64(y), float64(size)/footprint, 0)
	}
}

// A face-on hold keeps the balance readable. Both metals turn in lockstep.
func (r Renderer) spinCoin(dst *ebiten.Image, id string, x, y float32, t float64, reduced bool) {
	frame := 0
	if !reduced && t >= 144 {
		frame = int(t-144) / 6 % 6
	}
	sprite(dst, r.Spins[id][frame], float64(x), float64(y), 120/footprint, 0)
}
