// Package achieve observes local milestones without changing gameplay.
package achieve

const FirstToken = "first_token"

func Award(awards map[string]bool, id string) bool {
	if awards[id] {
		return false
	}
	awards[id] = true
	return true
}
