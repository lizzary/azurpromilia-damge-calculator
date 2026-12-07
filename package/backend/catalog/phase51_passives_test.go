package catalog_test

import (
	"math"
	"slices"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

// Each probe move lasts one second, allowing exact boundary checks without a character's own buffs.
type spiritProbe map[combat.Action]func(combat.Context)

func (p spiritProbe) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	return combat.Move{DurationMS: 1000, Apply: p[action]}
}

func addSpiritProbe(r combat.Registry, id, role, spirit string, moves spiritProbe) combat.Build {
	r.Characters[id] = combat.Character{
		Definition: combat.Definition{ID: id, Role: role, Levels: map[int]combat.Stats{90: {Attack: 100, CritRate: .20, CritDamage: 1.5}}},
		New:        func(combat.Build) combat.Card { return moves },
	}
	member := combat.Build{ID: id}
	if spirit != "" {
		member.Spirit = &combat.Attachment{ID: spirit}
	}
	return member
}

func spiritActionList(actions ...combat.Action) []combat.Input {
	inputs := make([]combat.Input, len(actions))
	for i, a := range actions {
		inputs[i].Action = a
	}
	return inputs
}

func spiritEvents(t *testing.T, r combat.Registry, team []combat.Build, inputs []combat.Input) []combat.Event {
	t.Helper()
	result, err := r.Simulate(combat.Request{Team: team, Actions: inputs})
	if err != nil {
		t.Fatal(err)
	}
	return result.Events
}

func assertSpiritBuffTimes(t *testing.T, events []combat.Event, name string, times ...int) {
	t.Helper()
	var got []int
	for _, event := range events {
		if event.Kind == "buff" && event.Name == name {
			got = append(got, event.TimeMS)
		}
	}
	if !slices.Equal(got, times) {
		t.Errorf("%s applied at %v ms, want %v", name, got, times)
	}
}

func TestPhase51SharedMarkGains(t *testing.T) {
	r := catalog.New()
	noEffect := func(combat.Context) {}
	first := addSpiritProbe(r, "first", "赋予", "rebirth", spiritProbe{combat.Heavy: noEffect, combat.Light: noEffect})
	second := addSpiritProbe(r, "second", "", "fullswing", spiritProbe{
		combat.Skill: func(c combat.Context) { c.AddMarks("wood", 1) },
		combat.Heavy: func(c combat.Context) { c.AddMarks("water", 1) },
	})
	third := addSpiritProbe(r, "third", "", "", spiritProbe{combat.Skill: func(c combat.Context) { c.AddMarks("wind", 2) }})
	slot0, slot1, slot2 := 0, 1, 2
	inputs := []combat.Input{
		{Action: combat.Heavy}, // no prior qualifying mark
		{Action: combat.Switch, Slot: &slot1}, {Action: combat.Skill}, {Action: combat.Skill}, {Action: combat.Heavy},
		{Action: combat.Switch, Slot: &slot2}, {Action: combat.Skill},
		{Action: combat.Switch, Slot: &slot0}, {Action: combat.Heavy},
	}
	inputs = append(inputs, spiritActionList(combat.Light, combat.Light, combat.Light, combat.Light, combat.Heavy)...)
	events := spiritEvents(t, r, []combat.Build{first, second, third}, inputs)
	assertSpiritBuffTimes(t, events, "新生", 6000) // the heavy at 11 s lands exactly at expiry
	assertSpiritBuffTimes(t, events, "热火朝天·wood", 2000, 3000)
	assertSpiritBuffTimes(t, events, "热火朝天·water", 4000)
	assertSpiritBuffTimes(t, events, "热火朝天·wind", 5000)
}

func TestPhase51ConsumedMarksAndEntrance(t *testing.T) {
	r := catalog.New()
	addAndSpend := func(el string, n int) func(combat.Context) {
		return func(c combat.Context) { c.AddMarks(el, n); c.ConsumeMarks(el, n) }
	}
	first := addSpiritProbe(r, "first", "", "impatience", spiritProbe{
		combat.Light: addAndSpend("fire", 1), combat.Heavy: addAndSpend("water", 3),
	})
	second := addSpiritProbe(r, "second", "破坏", "chargetime", spiritProbe{
		combat.Enter: func(combat.Context) {}, combat.Light: addAndSpend("fire", 1),
		combat.Skill: addAndSpend("wood", 1), combat.Heavy: addAndSpend("water", 1),
	})
	slot1 := 1
	inputs := spiritActionList(combat.Light, combat.Heavy, combat.Heavy, combat.Light)
	inputs = append(inputs, combat.Input{Action: combat.Switch, Slot: &slot1})
	inputs = append(inputs, spiritActionList(combat.Light, combat.Skill, combat.Heavy)...)
	events := spiritEvents(t, r, []combat.Build{first, second}, inputs)
	assertSpiritBuffTimes(t, events, "迫不及待", 2000, 3000, 4000)
	assertSpiritBuffTimes(t, events, "充能时间·破势", 5000)
	assertSpiritBuffTimes(t, events, "充能时间·重击", 7000, 8000)
}

func TestPhase51MoonRitualNormalCrit(t *testing.T) {
	r := catalog.New()
	r.Dummy.Defense = 0
	strike := func(c combat.Context) { c.Hit("测量", "fire", 1) }
	member := addSpiritProbe(r, "first", "猛攻", "moonritual", spiritProbe{
		combat.Skill: func(c combat.Context) { c.AddMarks("fire", 1); c.ConsumeMarks("fire", 1) },
		combat.Light: strike, combat.Heavy: strike,
	})
	inputs := spiritActionList(combat.Skill, combat.Light, combat.Light, combat.Light, combat.Light, combat.Light, combat.Light, combat.Heavy)
	inputs = append(inputs, spiritActionList(combat.Heavy, combat.Heavy, combat.Heavy, combat.Heavy, combat.Light)...)
	events := spiritEvents(t, r, []combat.Build{member}, inputs)
	// 1级灵子 +78 攻、+7.5% 暴伤。首个普攻只吃火印暴击，第六次吃满五层。
	check := map[int]float64{
		2000: 178 * (1 + .30*.575), 7000: 178 * (1 + .30*(.575+.30)),
		8000: 178 * (1 + .20*.575), 13000: 178 * (1 + .30*.575),
	}
	for _, e := range events {
		want, ok := check[e.TimeMS]
		if ok && e.Kind == "damage" {
			if math.Abs(e.Value-want) > 1e-8 {
				t.Errorf("hit at %d ms = %f, want %f", e.TimeMS, e.Value, want)
			}
			delete(check, e.TimeMS)
		}
	}
	if len(check) > 0 {
		t.Fatalf("missing hits: %v", check)
	}
}

func TestPhase51CombatStartPassives(t *testing.T) {
	r := catalog.New()
	first := addSpiritProbe(r, "first", "", "catchsparkle", spiritProbe{
		combat.Skill: func(c combat.Context) { c.Record("damageTaken", "受击", 10) }, combat.Light: func(combat.Context) {},
	})
	second := addSpiritProbe(r, "second", "", "accumulation", spiritProbe{})
	events := spiritEvents(t, r, []combat.Build{first, second}, spiritActionList(combat.Skill, combat.Skill, combat.Light, combat.Light, combat.Light, combat.Light))
	assertSpiritBuffTimes(t, events, "捕捉「闪亮」", 0, 4000)
	assertSpiritBuffTimes(t, events, "积累", 1000, 2000, 3000, 4000, 5000)
	for _, e := range events {
		if e.Name == "积累" && (e.Target == nil || *e.Target != 1 || math.Abs(e.Value-.032*float64(e.TimeMS/1000)) > 1e-9) {
			t.Fatal(e)
		}
	}
}

func TestPhase51ArrowEdgeConsumesFourDistinctActions(t *testing.T) {
	r := catalog.New()
	noEffect := func(combat.Context) {}
	member := addSpiritProbe(r, "first", "", "arrowedge", spiritProbe{
		combat.Light: noEffect, combat.Heavy: noEffect, combat.Skill: noEffect, combat.Ultimate: noEffect,
	})
	inputs := spiritActionList(combat.Heavy, combat.Skill, combat.Ultimate, combat.Skill, combat.Kibo, combat.Light,
		combat.Light, combat.Skill, combat.Heavy, combat.Ultimate)
	events := spiritEvents(t, r, []combat.Build{member}, inputs)
	assertSpiritBuffTimes(t, events, "利箭锋芒", 5000, 9000)
}
