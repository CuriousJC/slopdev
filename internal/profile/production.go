package profile

// The starter engineer finishes a game in 45 seconds at 60 simulation ticks/s.
// Keep fractional improvements in hundredths of a tick.
const BuildTarget = 45 * 60 * 100

func (p *Player) Work() bool {
	p.BuildWork += p.BuildRate()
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
