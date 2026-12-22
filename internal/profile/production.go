package profile

// BuildTarget is the work in one game at 60 simulation ticks a second.
// Keep fractional improvements in hundredths of a tick.
var BuildTarget = Builder.Seconds * 60 * 100

func (p *Player) Work(rate int) bool {
	p.BuildWork += rate
	if p.BuildWork < BuildTarget {
		return false
	}
	p.BuildWork -= BuildTarget
	p.Built++
	return true
}

func (p Player) NextPayout() int {
	if p.Clicks < 2*ClicksPerSale {
		return 1
	}
	return 1 + p.Built
}

// Only store the extra earnings above the legacy one-token-per-sale saves.
// Adding a game must never reprice past sales.
func (p *Player) Marketing() int {
	payout := p.NextPayout()
	p.Clicks++
	if p.Clicks%ClicksPerSale != 0 {
		return 0
	}
	p.ExtraEarnings += payout - 1
	p.Agents.Income[p.Agents.Clock/60] += payout
	p.payDue()
	return payout
}
