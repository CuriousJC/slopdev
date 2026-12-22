package profile

import "testing"

func TestLegacyBuildCredit(t *testing.T) {
	store := Store{Root: t.TempDir()}
	p, _, err := store.Player(1, "en")
	if err != nil {
		t.Fatal(err)
	}
	p.Clicks, p.Built = 60, 3
	// Pre-vibe profiles recorded gold payments, with no VibesSpent field.
	p.Research = map[string]int{"marketing": 1, "engineer": 3}
	if err := store.SavePlayer(1, p); err != nil {
		t.Fatal(err)
	}
	p, _, err = store.Player(1, "en")
	if err != nil || p.Vibes() != 3 || p.Balance() != 6 || !p.Research.Owned("engineer") {
		t.Fatal("legacy balances", err)
	}
	p.VibesSpent = 4
	if err := store.SavePlayer(1, p); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Player(1, "en"); err == nil {
		t.Fatal("accepted negative vibe balance")
	}
}

func TestArtistSupport(t *testing.T) {
	p := Player{Clicks: 60}
	if p.Hire("artist") || !p.BuyResearch("marketing") || !p.BuyResearch("artist") || p.BuildRate() != 100 || !p.Hire("artist") {
		t.Fatal("artist unlock and hire")
	}
	for range 545 {
		p.Advance()
	}
	if p.Clicks != 60 || p.BuildWork != 545*110 || p.Agents.Bill() != 3 {
		t.Fatal("hybrid production")
	}
	p.Advance()
	if p.Clicks != 61 || p.Agents.Fraction != 60 || !p.Hire("artist") || p.Agents.Spent != 6 || p.BuildRate() != 120 || p.MarketingRate() != 120 || p.Hire("artist") {
		t.Fatal("fractional progress, stacking or affordability")
	}
}

func TestGraceAndRecovery(t *testing.T) {
	p := Player{}
	for range Minute {
		p.Advance()
	}
	if p.Agents.BillTicks != 0 || p.Built != 1 || p.Agents.Paused() {
		t.Fatal("opening protection")
	}
	for range 6 {
		p.Marketing()
	}
	for range Minute {
		p.Advance()
	}
	if !p.Agents.Paused() || p.Balance() != -8 || p.Agents.Gross() != 0 {
		t.Fatal("first bill or expired income")
	}
	work := p.BuildWork
	for range Minute {
		p.Advance()
	}
	if p.BuildWork != work || p.Agents.Spent != 0 {
		t.Fatal("unfunded work")
	}
	for range 9 {
		p.Marketing()
	}
	if p.Agents.Paused() || p.Agents.Spent != 1 || p.Balance() != 0 || p.Agents.Gross() != 9 {
		t.Fatal("manual recovery")
	}
	p.Advance()
	if p.BuildWork == work {
		t.Fatal("restart")
	}
}

func TestFirstAgentMinute(t *testing.T) {
	p := Player{Clicks: 33}
	if !p.BuyResearch("marketing") || p.Balance() != 0 || p.Agents.Count("marketing") != 1 {
		t.Fatal("first hire")
	}
	for range Minute {
		p.Advance()
	}
	// Two sales, with the second paying for two games. The shared bill costs two.
	if p.Clicks != 39 || p.Agents.Gross() != 3 || p.Balance() != 1 || p.Agents.Paused() {
		t.Fatal("first minute")
	}
}

func TestPaidMarketing(t *testing.T) {
	p := Player{Clicks: 51}
	if p.Hire("marketing") {
		t.Fatal("missing research")
	}
	if !p.BuyResearch("marketing") || p.BuyResearch("marketing") {
		t.Fatal("research")
	}
	if !p.Hire("marketing") || !p.Hire("marketing") || p.Hire("marketing") || p.Balance() != 0 {
		t.Fatal("repeat pricing")
	}
	for range Minute {
		p.Advance()
	}
	// Three marketers produce four single and two double payouts.
	if p.Agents.Gross() != 8 || p.Balance() != 4 || p.Agents.Spent != 10 {
		t.Fatalf("minute totals %d %d %d", p.Agents.Gross(), p.Balance(), p.Agents.Spent)
	}
}
