package catalog_test

import (
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase42KataruReducesAllTypesOfSkillCooldown(t *testing.T) {
	// 卡塔露 Q 护盾触发星赐；作为对照，普通轻击两次耗时也为一秒。
	for _, tc := range []struct {
		id    string
		casts int
	}{
		{"nono", 1}, {"maple", 1}, {"morwyn", 2}, {"luruka", 2},
	} {
		t.Run(tc.id, func(t *testing.T) {
			first, second := 0, 1
			req := combat.Request{Team: []combat.Build{{ID: tc.id}, {ID: "kataru"}}}
			for range tc.casts {
				req.Actions = append(req.Actions, combat.Input{Action: combat.Skill})
			}
			req.Actions = append(req.Actions, combat.Input{Action: combat.Switch, Slot: &second})
			compare := func(casts ...combat.Action) int {
				input := req
				input.Actions = append([]combat.Input(nil), req.Actions...)
				for _, cast := range casts {
					input.Actions = append(input.Actions, combat.Input{Action: cast})
				}
				input.Actions = append(input.Actions, combat.Input{Action: combat.Switch, Slot: &first})
				r, err := catalog.New().Simulate(input)
				if err != nil {
					t.Fatal(err)
				}
				return r.Available[combat.Skill].RemainingMS
			}
			base := compare(combat.Light, combat.Light)
			reduced := compare(combat.Ultimate)
			if reduced <= 0 || base-reduced != 1000 {
				t.Fatalf("剩余冷却 %d ms，护盾触发后 %d ms", base, reduced)
			}
		})
	}
}
