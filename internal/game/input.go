package game

import (
	"image"
	"math"
	"strings"

	"github.com/curiousjc/slopdev/internal/profile"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Input struct {
	Point                                 image.Point
	Click, Accept, Back, Held, Pad, Debug bool
	Button, DX, DY, Tab, Wheel            int // Button is one-based, zero means no press.
}

func controllerStyle(name, guid string) int {
	name = strings.ToLower(name)
	vendor := ""
	if len(guid) >= 12 {
		vendor = strings.ToLower(guid[8:12])
	}
	if vendor == "4c05" || strings.Contains(name, "playstation") || strings.Contains(name, "dualshock") || strings.Contains(name, "dualsense") || strings.Contains(name, "ps4") || strings.Contains(name, "ps5") {
		return 1
	}
	if vendor == "7e05" || strings.Contains(name, "nintendo") || strings.Contains(name, "joy-con") || strings.Contains(name, "switch pro") {
		return 2
	}
	return 0
}

type devices struct {
	style     int
	active    ebiten.GamepadID
	direction image.Point
	ticks     int
}

var buttons = [profile.ButtonCount]ebiten.StandardGamepadButton{
	profile.South:        ebiten.StandardGamepadButtonRightBottom,
	profile.East:         ebiten.StandardGamepadButtonRightRight,
	profile.West:         ebiten.StandardGamepadButtonRightLeft,
	profile.North:        ebiten.StandardGamepadButtonRightTop,
	profile.Menu:         ebiten.StandardGamepadButtonCenterRight,
	profile.LeftBumper:   ebiten.StandardGamepadButtonFrontTopLeft,
	profile.RightBumper:  ebiten.StandardGamepadButtonFrontTopRight,
	profile.LeftTrigger:  ebiten.StandardGamepadButtonFrontBottomLeft,
	profile.RightTrigger: ebiten.StandardGamepadButtonFrontBottomRight,
}

// Keep diagonal stick movement on one axis. Only navigation repeats.
func (d *devices) move(x, y float64) image.Point {
	var next image.Point
	// A held stick can wobble around a diagonal or the initial threshold.
	if x*float64(d.direction.X) > .4 && math.Abs(x)+.15 >= math.Abs(y) ||
		y*float64(d.direction.Y) > .4 && math.Abs(y)+.15 >= math.Abs(x) {
		next = d.direction
	} else if math.Max(math.Abs(x), math.Abs(y)) >= 0.6 {
		if math.Abs(x) > math.Abs(y) {
			next.X = int(math.Copysign(1, x))
		} else {
			next.Y = int(math.Copysign(1, y))
		}
	}
	if next != d.direction {
		d.direction, d.ticks = next, 0
		return next
	}
	d.ticks++
	if d.ticks >= 24 && d.ticks%6 == 0 {
		return next
	}
	return image.Point{}
}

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
	horizontal, wheel := ebiten.Wheel()
	if wheel == 0 {
		wheel = -horizontal
	}
	if wheel != 0 {
		in.Wheel = 1
		if wheel > 0 {
			in.Wheel = -1
		}
	}
	var x, y float64
	found := false
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		held := func(b ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, b) }
		switch {
		case held(ebiten.StandardGamepadButtonLeftLeft):
			x = -1
		case held(ebiten.StandardGamepadButtonLeftRight):
			x = 1
		case held(ebiten.StandardGamepadButtonLeftTop):
			y = -1
		case held(ebiten.StandardGamepadButtonLeftBottom):
			y = 1
		default:
			x = ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
			y = ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		}
		for i, b := range buttons {
			if inpututil.IsStandardGamepadButtonJustPressed(id, b) {
				in.Button = i + 1
				in.Pad = true
				break
			}
		}
		used := in.Button != 0 || math.Max(math.Abs(x), math.Abs(y)) > .4
		if !found || id == d.active || used {
			d.style = controllerStyle(ebiten.GamepadName(id), ebiten.GamepadSDLID(id))
			found = true
		}
		if used {
			d.active = id
			break
		}
	}
	if !found {
		d.style = 0
	}
	if step := d.move(x, y); step != (image.Point{}) && in.Button == 0 && !in.Held {
		in.DX, in.DY, in.Pad = step.X, step.Y, true
	}
	return in
}
