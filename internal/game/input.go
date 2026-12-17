package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Input struct {
	Point                                 image.Point
	Click, Accept, Back, Held, Pad, Debug bool
	Face, DX, DY, Tab                     int
}
type devices struct{ stick image.Point }

func (d *devices) poll() Input {
	key := inpututil.IsKeyJustPressed
	in := Input{
		Point:  image.Pt(ebiten.CursorPosition()),
		Click:  inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Held:   ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		Accept: key(ebiten.KeyEnter) || key(ebiten.KeySpace),
		Back:   key(ebiten.KeyEscape),
		Debug:  key(ebiten.KeyF3),
	}
	if key(ebiten.KeyArrowLeft) {
		in.DX = -1
	} else if key(ebiten.KeyArrowRight) {
		in.DX = 1
	}
	if key(ebiten.KeyArrowUp) {
		in.DY = -1
	} else if key(ebiten.KeyArrowDown) {
		in.DY = 1
	}
	if key(ebiten.KeyTab) {
		in.Tab = 1
		if ebiten.IsKeyPressed(ebiten.KeyShift) {
			in.Tab = -1
		}
	}
	_, wheel := ebiten.Wheel()
	if wheel != 0 {
		in.Tab = 1
		if wheel > 0 {
			in.Tab = -1
		}
	}
	var stick image.Point
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		press := func(b ebiten.StandardGamepadButton) bool { return inpututil.IsStandardGamepadButtonJustPressed(id, b) }
		axis := func(a ebiten.StandardGamepadAxis) int {
			v := ebiten.StandardGamepadAxisValue(id, a)
			if v > 0.6 {
				return 1
			}
			if v < -0.6 {
				return -1
			}
			return 0
		}
		stick = image.Pt(axis(ebiten.StandardGamepadAxisLeftStickHorizontal), axis(ebiten.StandardGamepadAxisLeftStickVertical))
		if stick != d.stick && stick != (image.Point{}) {
			in.DX, in.DY, in.Pad = stick.X, stick.Y, true
		}
		if press(ebiten.StandardGamepadButtonLeftLeft) {
			in.DX, in.Pad = -1, true
		}
		if press(ebiten.StandardGamepadButtonLeftRight) {
			in.DX, in.Pad = 1, true
		}
		if press(ebiten.StandardGamepadButtonLeftTop) {
			in.DY, in.Pad = -1, true
		}
		if press(ebiten.StandardGamepadButtonLeftBottom) {
			in.DY, in.Pad = 1, true
		}
		for i, b := range []ebiten.StandardGamepadButton{ebiten.StandardGamepadButtonRightBottom, ebiten.StandardGamepadButtonRightRight, ebiten.StandardGamepadButtonRightLeft, ebiten.StandardGamepadButtonRightTop} {
			if press(b) {
				in.Face = i + 1
				in.Pad = true
				in.Accept = i == 0
				in.Back = i == 1
				break
			}
		}
		break
	}
	d.stick = stick
	return in
}
