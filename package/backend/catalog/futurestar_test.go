package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

// Use two eligible owners and an attack that measures their current attack stat directly.
type futureStarTestCard struct{}

func (futureStarTestCard) Plan(_ combat.Context, a combat.Action, _ int) combat.Move {
	switch a {
	case combat.Skill:
		return combat.Move{DurationMS: 1000, Apply: func(combat.Context) {}}
	case combat.Light:
		return combat.Move{DurationMS: 1000, Apply: func(c combat.Context) { c.Hit("测量攻击力", "true", 1) }}
	}
	return combat.Move{}
}

func TestFutureStarSharedStacksAndExpiry(t *testing.T) {
	r := catalog.New()
	var req combat.Request
	for _, id := range []string{"first", "second"} {
		r.Characters[id] = combat.Character{
			Definition: combat.Definition{ID: id, Role: "增幅", Levels: map[int]combat.Stats{90: {Attack: 100}}},
			New:        func(combat.Build) combat.Card { return futureStarTestCard{} },
		}
		req.Team = append(req.Team, combat.Build{ID: id, Spirit: &combat.Attachment{ID: "futurestar", Level: 1}})
	}
	second := 1
	req.Actions = []combat.Input{
		{Action: combat.Skill}, {Action: combat.Switch, Slot: &second}, {Action: combat.Light},
		{Action: combat.Skill}, {Action: combat.Skill},
	}
	for range 15 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	req.Actions = append(req.Actions, combat.Input{Action: combat.Skill}, combat.Input{Action: combat.Light})
	result, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	// The first owner buffs the second. Both share a two-stack cap; the last cast
	// at 4 s refreshes both stacks until exactly 19 s, after which stacking restarts.
	want := map[int]float64{2000: 1.054, 5000: 1.108, 16000: 1.108, 18000: 1.108, 19000: 1, 21000: 1.054}
	for _, e := range result.Events {
		factor, ok := want[e.TimeMS]
		if !ok || e.Kind != "damage" {
			continue
		}
		if math.Abs(e.Value-(100+57)*factor) > 1e-8 {
			t.Errorf("hit at %d ms: got %v, want %v", e.TimeMS, e.Value, (100+57)*factor)
		}
		delete(want, e.TimeMS)
	}
	if len(want) != 0 {
		t.Fatalf("missing hits at %v", want)
	}
}
