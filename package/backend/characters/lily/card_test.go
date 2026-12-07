package lily_test

import (
	"math"
	"testing"

	"azurpromilia/characters/lily"
	"azurpromilia/combat"
)

func simulate(t *testing.T, actions ...combat.Input) combat.Result {
	t.Helper()
	// Give the other slot the same base attack to isolate team buff effects on switching.
	ally := lily.Character
	ally.Definition.ID = "test-ally"
	r := combat.Registry{Characters: map[string]combat.Character{"lily": lily.Character, "test-ally": ally},
		Dummy: combat.Target{Level: 90, Defense: 950}}
	result, err := r.Simulate(combat.Request{Team: []combat.Build{
		{ID: "lily", Skills: map[string]int{"exit": 12}}, {ID: "test-ally"},
	}, Actions: actions})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func hits(result combat.Result) []combat.Event {
	var damage []combat.Event
	for _, e := range result.Events {
		if e.Kind == "damage" {
			damage = append(damage, e)
		}
	}
	return damage
}

func assertClose(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-8 {
		t.Fatalf("got %.10f, want %.10f", got, want)
	}
}

func TestWindBonusStartsAfterHitAndExpiresAtEndpoint(t *testing.T) {
	light := combat.Input{Action: combat.Light}
	actions := []combat.Input{{Action: combat.Skill}}
	for range 48 {
		actions = append(actions, light)
	}
	result := simulate(t, actions...)
	damage := hits(result)
	if len(damage) != 49 || len(result.Buffs) != 0 || result.Marks["wind"] != 1 {
		t.Fatalf("unexpected final state: %+v", result)
	}
	base := simulate(t, light).TotalDamage
	if damage[0].TimeMS != 500 || damage[48].TimeMS != 24500 {
		t.Fatalf("unexpected damage times: %+v", damage)
	}
	// Normal stages 1, 2, 3 hit for 15%, 25%, 45%. E grants its buff after hitting.
	assertClose(t, damage[0].Value, base*2/.15)
	assertClose(t, damage[1].Value, base*1.2)
	assertClose(t, damage[47].Value, base*.25/.15*1.2)
	assertClose(t, damage[48].Value, base*.45/.15)
}

func TestCooldownBoundaryAndBuffRefresh(t *testing.T) {
	skill := combat.Input{Action: combat.Skill}
	light := combat.Input{Action: combat.Light}
	actions := []combat.Input{skill}
	for range 35 {
		actions = append(actions, light)
	}
	left := simulate(t, actions...).Available[combat.Skill]
	if left.Ready || left.RemainingMS != 500 {
		t.Fatalf("one attack before cooldown: %+v", left)
	}
	actions = append(actions, light)
	if !simulate(t, actions...).Available[combat.Skill].Ready {
		t.Fatal("E unavailable at exact cooldown boundary")
	}
	result := simulate(t, append(actions, skill, light)...)
	if result.Marks["wind"] != 2 || len(result.Buffs) != 2 {
		t.Fatalf("refresh should extend both buffs: %+v", result.Buffs)
	}
	for _, b := range result.Buffs {
		if b.EndMS != 43000 {
			t.Errorf("unexpected refreshed expiry: %+v", b)
		}
	}
	damage := hits(result)
	assertClose(t, damage[len(damage)-1].Value, simulate(t, light).TotalDamage*1.2)
}

func TestUltimateAndGuardOnExit(t *testing.T) {
	one := 1
	result := simulate(t, combat.Input{Action: combat.Skill}, combat.Input{Action: combat.Ultimate},
		combat.Input{Action: combat.Switch, Slot: &one}, combat.Input{Action: combat.Light})
	if result.DurationMS != 1000 || result.Members[0].Energy >= 1 || result.Marks["wind"] != 4 {
		t.Fatalf("unexpected cast, energy or marks: %+v", result)
	}
	var guard *combat.BuffState
	for i := range result.Buffs {
		if result.Buffs[i].ID == "守护" {
			guard = &result.Buffs[i]
			break
		}
	}
	if guard == nil || guard.Target != combat.Team || guard.Stat != "damageReduction" || guard.Amount != .30 || guard.EndMS != 6500 {
		t.Fatalf("unexpected guard for Lv.12 exit: %+v", guard)
	}
	damage := hits(result)
	if len(damage) != 3 || damage[1].TimeMS != 500 || damage[2].Slot != one {
		t.Fatalf("unexpected damage events: %+v", damage)
	}
	assertClose(t, damage[1].Value, simulate(t, combat.Input{Action: combat.Ultimate}).TotalDamage*1.2)
	assertClose(t, damage[2].Value, simulate(t, combat.Input{Action: combat.Light}).TotalDamage*1.2)
}

func TestHitAndPassiveEnergy(t *testing.T) {
	one := 1
	actions := []combat.Input{{Action: combat.Ultimate}}
	for range 5 {
		actions = append(actions, combat.Input{Action: combat.Light})
	}
	actions = append(actions, combat.Input{Action: combat.Heavy}, combat.Input{Action: combat.Skill},
		combat.Input{Action: combat.Switch, Slot: &one}, combat.Input{Action: combat.Light})
	result := simulate(t, actions...)
	// Q grants three marks. Every action ends after 0.5 s; E grants the fourth
	// mark after its hit. Lily regenerates at the bench rate during her ally's light.
	front := (3.5*.417 + 3*.2099 + 4*.28 + 6*.2199 + 5*.28 + 5*.55 + 5*.49 + 5*.62) * 1.012
	back := .5 * .2084 * 1.016
	assertClose(t, result.Members[0].Energy, front+back)
}
