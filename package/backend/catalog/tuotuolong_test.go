package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestTuotuolongAttackBonusBySkillLevel(t *testing.T) {
	r := catalog.New()
	for i, want := range []float64{.138, .162, .198, .234, .258} {
		level := i + 1
		got, err := r.Simulate(combat.Request{
			Team: []combat.Build{{ID: "maple", Kibo: &combat.Attachment{
				ID: "tuotuolong", Level: 1, Skills: map[string]int{"active": level},
			}}},
			Actions: []combat.Input{{Action: combat.Kibo}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Buffs) != 2 || got.TotalDamage != 0 || got.DurationMS != 0 || got.Marks["light"] != 1 {
			t.Fatalf("Lv%d cast: %+v", level, got)
		}
		passive, b := got.Buffs[0], got.Buffs[1]
		if passive.Target != combat.Team || passive.Stat != "lightOverloadDamage" || passive.Amount != .22 || passive.EndMS != combat.Permanent {
			t.Errorf("折光表皮: %+v", passive)
		}
		if b.Target != combat.Team || b.Stat != "attackPct" || math.Abs(b.Amount-want) > 1e-9 || b.EndMS != 8000 {
			t.Errorf("Lv%d buff: %+v, want %.3f for 8000 ms", level, b, want)
		}
	}
}

func TestTuotuolongRefreshAndMarkOwner(t *testing.T) {
	lily, maple := 1, 0
	req := combat.Request{
		Team: []combat.Build{{ID: "maple"}, {ID: "lily", Kibo: &combat.Attachment{ID: "tuotuolong", Level: 1}}},
		Actions: []combat.Input{
			{Action: combat.Switch, Slot: &lily}, {Action: combat.Kibo},
			{Action: combat.Light}, {Action: combat.Kibo}, {Action: combat.Switch, Slot: &maple},
		},
	}
	// Lily's exit is instant. Maple's hits reach the marks at 5 s and the refreshed expiry at 8.5 s.
	for range 16 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	got, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	var procs, expiries int
	for _, e := range got.Events {
		switch {
		case e.Kind == "overload" && e.Name == "光印记":
			procs++
			if e.TimeMS != 5000 || e.Slot != lily || e.Value <= 0 {
				t.Errorf("light mark triggered by Maple should use Lily's stats and slot at 5000 ms: %+v", e)
			}
		case e.Kind == "buffExpired" && e.Name == "震地回响":
			expiries++
			if e.TimeMS != 8500 {
				t.Errorf("refreshed attack buff expired at %d ms", e.TimeMS)
			}
		}
	}
	if got.DurationMS != 8500 || got.Marks["light"] != 2 || procs != 2 || expiries != 1 {
		t.Errorf("duration %d, marks %d, procs %d, expiry events %d", got.DurationMS, got.Marks["light"], procs, expiries)
	}
}
