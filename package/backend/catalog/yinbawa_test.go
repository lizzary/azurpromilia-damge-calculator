package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

// These characters spend all opening energy with Q. Light attacks only advance
// time, so any subsequent energy must come from the frog's performance.
type yinbawaTestCharacter struct{}

func (yinbawaTestCharacter) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	switch action {
	case combat.Ultimate:
		return combat.Move{Apply: func(combat.Context) {}}
	case combat.Light:
		return combat.Move{DurationMS: 500, Apply: func(combat.Context) {}}
	}
	return combat.Move{}
}

func TestYinbawaEnergyAfterSwitchAndRecast(t *testing.T) {
	r := catalog.New()
	frog := r.Accessories[combat.Kibos]["yinbawa"]
	frog.Definition.Levels = map[int]combat.Stats{90: {HP: 1000}}
	r.Accessories[combat.Kibos]["yinbawa"] = frog
	var req combat.Request
	for _, d := range []combat.Definition{
		{ID: "first", Element: "wind"}, {ID: "second", Element: "wood", SecondaryElement: "wind"},
		{ID: "third", Element: "light"},
	} {
		d.Levels = map[int]combat.Stats{90: {}}
		d.Parameters = map[string]float64{"ultimateEnergy": 100}
		r.Characters[d.ID] = combat.Character{Definition: d, New: func(combat.Build) combat.Card { return yinbawaTestCharacter{} }}
		req.Team = append(req.Team, combat.Build{ID: d.ID})
	}
	first, second, third := 0, 1, 2
	req.Team[third].Kibo = &combat.Attachment{ID: "yinbawa", Level: 90, SourceStage: 5, Skills: map[string]int{"active": 5}}
	req.Actions = []combat.Input{
		{Action: combat.Ultimate}, {Action: combat.Switch, Slot: &second}, {Action: combat.Ultimate},
		{Action: combat.Switch, Slot: &third}, {Action: combat.Ultimate}, {Action: combat.Kibo},
		{Action: combat.Light}, {Action: combat.Light}, {Action: combat.Light},
		{Action: combat.Kibo}, {Action: combat.Switch, Slot: &first},
	}
	// Casts at 0 and 1500 ms give one shared wind mark each. Only the 1000 ms
	// tick of the first performance survives. The second ends at 6500 ms.
	elapsed := 1500
	for _, point := range []struct{ timeMS, newTicks int }{
		{1500, 0}, {2000, 0}, {2500, 1}, {6000, 4}, {6500, 5}, {7500, 5},
	} {
		for elapsed < point.timeMS {
			req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
			elapsed += 500
		}
		got, err := r.Simulate(req)
		if err != nil {
			t.Fatal(err)
		}
		if got.DurationMS != point.timeMS || got.Marks["wind"] != 2 || got.Active != first {
			t.Fatalf("at %d ms: time %d, marks %v, active %d", point.timeMS, got.DurationMS, got.Marks, got.Active)
		}
		wantEnergy := 1.6*1.004 + float64(point.newTicks)*1.6*1.008
		ticks, finales := 0, 0
		for _, event := range got.Events {
			if event.Kind != "heal" {
				continue
			}
			if event.Slot != third || event.Target == nil || *event.Target != combat.Team {
				t.Fatal(event)
			}
			switch event.Name {
			case "风暴音域":
				ticks++
				if event.Value != 33 {
					t.Fatal(event)
				}
			case "风暴音域·终曲":
				finales++
				if event.TimeMS != 6500 || event.Value != 70 {
					t.Fatal(event)
				}
			}
		}
		if ticks != 1+point.newTicks || finales != point.newTicks/5 {
			t.Errorf("at %d ms: %d heals, %d finales", point.timeMS, ticks, finales)
		}
		if math.Abs(got.Members[first].Energy-wantEnergy) > 1e-9 || math.Abs(got.Members[second].Energy-wantEnergy) > 1e-9 || got.Members[third].Energy != 0 {
			t.Errorf("at %d ms: energy %v, want %.6f for both wind allies and zero for the caster", point.timeMS, got.Members, wantEnergy)
		}
		if len(got.Buffs) != 1 {
			t.Fatalf("at %d ms: buffs %+v", point.timeMS, got.Buffs)
		}
		b := got.Buffs[0]
		if b.ID != "演奏家" || b.Stat != "attackPct" || b.Amount != .16 || b.Target != third || b.EndMS != 16500 {
			t.Errorf("at %d ms: performer buff %+v", point.timeMS, b)
		}
	}
}
