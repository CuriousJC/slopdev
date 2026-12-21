package ui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/curiousjc/slopdev/internal/research"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const EngineerGap = 550

// Keep the working agents in view and reserve a lower row for later roles.
func (v BoardView) Fit(owned research.Purchases) BoardView {
	v.staffed = owned.Owned("marketing")
	v.employees = owned.Owned("engineer") || owned.Owned("marketer") || owned.Owned("designer")
	v.X = max(-v.travel(), min(v.travel(), v.X))
	for _, id := range research.Roles {
		if id != "marketing" && owned.Owned(id) {
			v.Y = max(v.Y, TileY-605)
			break
		}
	}
	return v
}

func (v BoardView) Workers(page *Page, p profile.Player, w func(string) string) {
	pos := v.Engineer()
	if p.Research.Owned("marketing") {
		m := v.Marketer()
		page.Add("role.marketing", w("role.marketing"), m.X, m.Y, TileSize, TileSize, false, "")
		page.Buttons[len(page.Buttons)-1].Kind = "worker"
	}
	page.Add("builder", w("builder"), pos.X, pos.Y, TileSize, TileSize, false, w("builderTip"))
	page.Buttons[len(page.Buttons)-1].Kind = "worker"
	for _, id := range research.Roles {
		if id == "marketing" || !p.Research.Owned(id) {
			continue
		}
		at := v.Support(id)
		width := 256
		if id == "engineer" || id == "marketer" {
			width = 202
		}
		page.Add("role."+id, w("role."+id), at.X, at.Y, width, 144, false, "")
		page.Buttons[len(page.Buttons)-1].Kind = "worker"
	}
}

func (v BoardView) Support(id string) image.Point {
	artist := v.Marketer().Add(image.Pt(v.span()/4, 340))
	switch id {
	case "engineer":
		return v.Engineer().Add(image.Pt(280, 0))
	case "marketer":
		return v.Marketer().Add(image.Pt(280, 0))
	case "designer":
		return artist.Add(image.Pt(320, 0))
	case "machine":
		return v.Marketing().Add(image.Pt(0, 340))
	}
	return artist
}

func (r Renderer) workers(dst *ebiten.Image, page Page, p profile.Player, focus int, board BoardView, spin float64, reduced bool, w func(string) string) {
	for _, b := range page.Buttons {
		id := strings.TrimPrefix(b.ID, "role.")
		if job, ok := profile.JobFor(id); ok && id != "marketing" && p.Agents.Count(id) > 0 {
			from := board.Support(id)
			for i, to := range []image.Point{board.Engineer(), board.Marketer()} {
				if (i == 0 && job.Build == 0) || (i == 1 && (job.Marketing == 0 || p.Agents.Marketers == 0)) {
					continue
				}
				if id == "artist" || id == "designer" {
					// Route around the progress tracks.
					bend := board.Support("artist").Add(image.Pt(0, -190))
					if from != bend {
						wire(dst, float32(from.X), float32(from.Y), float32(bend.X), float32(bend.Y), .38, 20)
					}
					from = bend
				}
				wire(dst, float32(from.X), float32(from.Y), float32(to.X), float32(to.Y), .38, 20)
			}
		}
		if b.ID == "role.marketing" && p.Agents.Marketers > 0 {
			from := b.Rect.Min.Add(b.Rect.Max).Div(2)
			to := board.Marketing()
			sx, sy := float32(from.X), float32(from.Y)
			x, y := float32(to.X), float32(to.Y)
			wire(dst, sx, sy, x, y, .65, 20)
			if !reduced && !p.Agents.Paused() {
				r.delivery(dst, sx-163, sy, x+163, y, .9, 20+22*float64(p.Agents.Progress)/profile.MarketingBeat)
			}
		}
	}
	warning := func(pos image.Point, width int) {
		red := color.RGBA{207, 26, 53, 255}
		if !reduced && int(spin)%90 < 45 {
			red.R = 255
		}
		pill(dst, image.Rect(-width/2, -27, width/2, 27).Add(pos), red)
		r.print(dst, Label{w("out"), pos.X, pos.Y, 36, width - 20, false}, white)
	}
	for i, b := range page.Buttons {
		if b.Kind != "worker" {
			continue
		}
		pos := b.Rect.Min.Add(b.Rect.Max).Div(2)
		x, y := float32(pos.X), float32(pos.Y)
		if b.ID != "builder" && b.ID != "role.marketing" {
			if i == focus {
				vector.FillCircle(dst, x, y-20, 55, white, true)
			}
			id := strings.TrimPrefix(b.ID, "role.")
			r.icon(dst, id, x, y-20, 96)
			count := p.Agents.Count(id)
			half := b.Rect.Dx() / 2
			pill(dst, image.Rect(-half, 23, half, 68).Add(pos), navy)
			r.print(dst, Label{fmt.Sprintf("%s  ×%d", b.Label, count), pos.X, pos.Y + 46, 27, 2*half - 12, false}, white)
			if count > 0 {
				if p.Agents.Paused() {
					warning(pos, 2*half)
				} else {
					job, _ := profile.JobFor(id)
					pill(dst, image.Rect(30, -67, half, -29).Add(pos), navy)
					r.print(dst, Label{fmt.Sprintf("+%d%%", count*max(job.Build, job.Marketing)), pos.X + (30+half)/2, pos.Y - 48, 24, half - 34, false}, mint)
				}
			}
			continue
		}
		if i == focus {
			vector.FillCircle(dst, x, y+4, 176, white, true)
		}
		caption := fmt.Sprintf(w("nextGame"), p.Built+2)
		progress, target, ink := p.BuildWork, profile.BuildTarget, gold
		if b.ID == "role.marketing" {
			r.icon(dst, "marketing-agent", x, y, TileSize)
			progress, target, ink = p.Agents.Progress, profile.MarketingBeat, mint
			seconds := p.Agents.BeatSeconds()
			caption = fmt.Sprintf(w("nextBeat"), p.Agents.Marketers, seconds)
		} else {
			r.icon(dst, "builder", x, y, TileSize)
		}
		if p.Agents.Paused() {
			warning(pos, 340)
		}
		r.nodeLabel(dst, x, y, 1, b.Label)
		pill(dst, image.Rect(-180, 206, 180, 256).Add(pos), navy)
		track := image.Rect(-171, 216, 171, 246).Add(pos)
		pill(dst, track, panel)
		fill := track.Dx() * progress / target
		if fill > 0 {
			clip := dst.SubImage(image.Rect(track.Min.X, track.Min.Y, track.Min.X+fill, track.Max.Y)).(*ebiten.Image)
			pill(clip, track, ink)
		}
		r.print(dst, Label{caption, pos.X, pos.Y + 184, 28, 380, false}, white)
	}
}
