package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type temporaryHPItem struct{ public.Passive }

func (temporaryHPItem) Equip(c combat.Context, _ combat.Build) {
	c.Buff(c.Owner(), "temporary HP", "hp", 1000, 1750)
}

func TestFarmingTimeSnapshotsHealthOnCompletedHandoffs(t *testing.T) {
	r := catalog.New()
	r.Accessories[combat.Items]["hp"] = combat.Accessory{
		Definition: combat.Definition{ID: "hp", Levels: map[int]combat.Stats{15: {}}},
		New:        func(combat.Attachment) combat.Card { return temporaryHPItem{} },
	}
	xiaoyu, lily := 0, 1
	req := combat.Request{
		Team: []combat.Build{
			{ID: "xiaoyu", Level: 1, Spirit: &combat.Attachment{ID: "farmingtime", Level: 10}, Items: []combat.Attachment{{ID: "hp"}}},
			{ID: "lily", Level: 90, Spirit: &combat.Attachment{ID: "farmingtime", Level: 100}},
		},
		Actions: []combat.Input{
			{Action: combat.Switch, Slot: &lily}, // Initial selection does not cast a skill.
			{Action: combat.Light},
			{Action: combat.Switch, Slot: &xiaoyu}, // Lily exits at 500, Xiaoyu completes her entry at 1500.
			{Action: combat.Light},                 // Temporary max HP expires during this attack.
			{Action: combat.Switch, Slot: &lily},
			{Action: combat.Switch, Slot: &xiaoyu}, // Both handoff skills are on cooldown.
		},
	}
	result, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	var shields []combat.Event
	for _, e := range result.Events {
		if e.Kind == "buff" && e.Name == "耕种之时" {
			shields = append(shields, e)
		}
	}
	const lilyShield = (3222 + 2628) * 1.21 * .065
	const xiaoyuShield = ((254+524)*1.0494 + 1000) * .065
	if len(shields) != 2 {
		t.Fatalf("expected exactly two completed handoff skills to grant shields, got %+v", shields)
	}
	for i, want := range []struct {
		slot, time int
		action     combat.Action
		amount     float64
	}{{lily, 500, combat.Exit, lilyShield}, {xiaoyu, 1500, combat.Enter, xiaoyuShield}} {
		s := shields[i]
		if s.Slot != want.slot || s.Action != want.action || s.TimeMS != want.time ||
			s.Target == nil || *s.Target != combat.Team || math.Abs(s.Value-want.amount) > 1e-8 {
			t.Errorf("shield %d = %+v, want %+v on team", i, s, want)
		}
	}
	active := 0
	for _, b := range result.Buffs {
		if b.Stat == "shield" {
			active++
			if b.Target != combat.Team || math.Abs(b.Amount-xiaoyuShield) > 1e-8 {
				t.Errorf("active shield = %+v, want latest snapshot %f", b, xiaoyuShield)
			}
		}
	}
	if active != 1 {
		t.Fatalf("expected one shield after refresh, got %d", active)
	}
}
