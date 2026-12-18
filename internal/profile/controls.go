package profile

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Button positions stay independent of the labels printed on a controller.
const (
	South = iota
	East
	West
	North
	Menu
	LeftBumper
	RightBumper
	LeftTrigger
	RightTrigger
	ButtonCount
)

const (
	Select = iota
	Back
	Options
	Previous
	Next
	Delete
	Space
	ActionCount
)

type Bindings [ActionCount]int

func Defaults() Bindings {
	return Bindings{South, East, Menu, LeftBumper, RightBumper, West, North}
}

func (b *Bindings) Bind(action, button int) {
	if other := slices.Index(b[:], button); other >= 0 {
		b[other] = b[action]
	}
	b[action] = button
}

func (b Bindings) valid() bool {
	var used [ButtonCount]bool
	for _, button := range b {
		if button < 0 || button >= ButtonCount || used[button] {
			return false
		}
		used[button] = true
	}
	return true
}

// Keys are part of the save format. Keep them independent of translated labels.
var actions = [ActionCount]string{"select", "back", "options", "previous", "next", "delete", "space"}
var positions = [ButtonCount]string{"south", "east", "west", "north", "menu", "left-bumper", "right-bumper", "left-trigger", "right-trigger"}

func (b Bindings) MarshalJSON() ([]byte, error) {
	if !b.valid() {
		b = Defaults()
	}
	named := map[string]string{}
	for i, v := range b {
		named[actions[i]] = positions[v]
	}
	return json.Marshal(named)
}

func (b *Bindings) UnmarshalJSON(raw []byte) error {
	if len(raw) > 0 && raw[0] == '[' {
		// Original demo order. The former change-case shortcut now inserts a space.
		var old []int
		if err := json.Unmarshal(raw, &old); err != nil {
			return err
		}
		if len(old) == 7 {
			copy(b[:], old)
		}
		return nil
	}
	var named map[string]string
	if err := json.Unmarshal(raw, &named); err != nil {
		return err
	}
	*b = Defaults()
	for i, key := range actions {
		if name, ok := named[key]; ok {
			pos := slices.Index(positions[:], name)
			if pos < 0 {
				return fmt.Errorf("unknown controller button %q", name)
			}
			b.Bind(i, pos)
		}
	}
	return nil
}
