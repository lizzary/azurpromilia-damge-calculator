package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

// Estimates were calculated from the published Lv.1 ratios and equipped Lv.90
// panels before running the simulator. The individual terms are in 开发维护文档.
func TestPhase41EquippedMetsaAbbyLuruka(t *testing.T) {
	for _, tc := range []struct {
		id, kibo string
		actions  []combat.Action
		expected float64
		duration int
	}{
		{"metsa", "sencailingdie", []combat.Action{combat.Kibo, combat.Heavy, combat.Skill, combat.Ultimate}, 5757.48, 3000},
		{"abby", "yinbawa", []combat.Action{combat.Kibo, combat.Skill, combat.Heavy, combat.Light, combat.Light, combat.Light, combat.Heavy, combat.Ultimate, combat.Heavy}, 12274.01, 6500},
		{"luruka", "yinbawa", []combat.Action{combat.Kibo, combat.Skill, combat.Skill, combat.Heavy, combat.Ultimate, combat.Light, combat.Light, combat.Light, combat.Light}, 5079.99, 5750},
	} {
		t.Run(tc.id, func(t *testing.T) {
			req := combat.Request{Team: []combat.Build{{ID: tc.id, Level: 90, Spirit: &combat.Attachment{ID: "farmingtime", Level: 1}, Kibo: &combat.Attachment{ID: tc.kibo, Level: 1}}}}
			for _, a := range tc.actions {
				req.Actions = append(req.Actions, combat.Input{Action: a})
			}
			r, err := registryWithTargetDefense(950).Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			if r.DurationMS != tc.duration {
				t.Fatalf("duration = %d, want %d", r.DurationMS, tc.duration)
			}
			deviation := math.Abs(r.TotalDamage/tc.expected - 1)
			t.Logf("手算 %.2f，模拟 %.2f，偏差 %.4f%%", tc.expected, r.TotalDamage, 100*deviation)
			if deviation > .0001 {
				t.Errorf("伤害偏差超过 0.01%%")
			}
		})
	}
}

func TestAbbyEntryAndPursuit(t *testing.T) {
	other, abby := 1, 0
	r, err := catalog.New().Simulate(combat.Request{Team: []combat.Build{{ID: "abby"}, {ID: "metsa"}}, Actions: []combat.Input{
		{Action: combat.Skill}, {Action: combat.Switch, Slot: &other}, {Action: combat.Switch, Slot: &abby},
		{Action: combat.Kibo}, {Action: combat.Heavy},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if r.DurationMS != 3000 || r.Marks["water"] != 0 {
		t.Fatal(r.DurationMS, r.Marks)
	}
	for _, b := range r.Buffs {
		if b.ID == "趁胜追击" && math.Abs(b.Amount-.20) < 1e-9 {
			return
		}
	}
	t.Fatal("入场技穿插奇波后应派生第三型并消耗两枚水印")
}

func TestLurukaOffFieldSummons(t *testing.T) {
	other := 1
	req := combat.Request{Team: []combat.Build{{ID: "luruka"}, {ID: "metsa"}}, Actions: []combat.Input{
		{Action: combat.Skill}, {Action: combat.Skill}, {Action: combat.Ultimate}, {Action: combat.Switch, Slot: &other},
	}}
	for range 24 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	r, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	var wisdom, heals, bites, tears, icicles int
	for _, e := range r.Events {
		if e.Slot != 0 {
			continue
		}
		switch {
		case e.Kind == "damage" && e.Name == "智慧之灵":
			wisdom++
		case e.Kind == "heal" && e.Name == "活力之灵":
			heals++
		case e.Kind == "damage" && e.Name == "勇气之灵·啃咬":
			bites++
		case e.Kind == "damage" && e.Name == "勇气之灵·撕裂":
			tears++
		case e.Kind == "damage" && e.Name == "勇气之灵·冰锥":
			icicles++
		}
	}
	if wisdom != 16 || heals != 6 || bites != 2 || tears != 2 || icicles != 2 {
		t.Fatal(wisdom, heals, bites, tears, icicles)
	}
}
