package research

// Provisional percentage points of the starter engineer's base work per tick.
var BuildBonus = map[string]int{
	"cache": 10, "architecture": 10, "harness": 15, "parallel": 25, "servers": 20,
	"cletus": 5, "bistro": 10, "mun": 15, "prompt": 10, "consultants": 15,
	"datacenter": 30, "silicon": 25, "space": 40, "dyson": 100, "automation": 50,
}

func (p Purchases) BuildRate() int {
	rate := 100
	for id := range p {
		rate += BuildBonus[id]
	}
	return rate
}

// Research reveals the corresponding role. Marketing includes one agent.
var Roles = []string{"marketing", "artist", "engineer", "designer", "marketer", "machine"}
