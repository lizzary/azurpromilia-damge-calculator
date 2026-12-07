package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase7SpiritBreakEfficiencyByAttack(t *testing.T) {
	// A mismatching profession retains the same spirit panel for the control.
	for _, tc := range []struct {
		spirit      string
		multipliers [4]float64 // first light, second light, heavy, independent heavy attack
	}{
		{"homecoming", [4]float64{1, 1.034, 1, 1}},
		{"chargetime", [4]float64{1, 1, 1.18, 1.18}},
	} {
		t.Run(tc.spirit, func(t *testing.T) {
			measure := func(role string) []float64 {
				r := catalog.New()
				var losses []float64
				hit := func(c combat.Context, action combat.Action) {
					before := c.Stat(combat.Enemy, "toughness")
					c.HitAs(action, "测量削韧", "earth", 1)
					losses = append(losses, before-c.Stat(combat.Enemy, "toughness"))
				}
				wait := func(combat.Context) {}
				team := []combat.Build{
					addSpiritProbe(r, "first", "", "", spiritProbe{combat.Light: wait}),
					addSpiritProbe(r, "carrier", role, tc.spirit, spiritProbe{
						combat.Enter: wait,
						combat.Light: func(c combat.Context) { hit(c, combat.Light) },
						combat.Heavy: func(c combat.Context) { hit(c, combat.Heavy) },
						combat.Skill: func(c combat.Context) { hit(c, combat.Heavy) },
					}),
				}
				second := 1
				inputs := []combat.Input{{Action: combat.Light}, {Action: combat.Switch, Slot: &second}}
				inputs = append(inputs, spiritActionList(combat.Light, combat.Light, combat.Heavy, combat.Skill)...)
				_, err := r.Simulate(combat.Request{Team: team, Actions: inputs, Target: combat.TargetOptions{ToughnessMode: "finite"}})
				if err != nil {
					t.Fatal(err)
				}
				return losses
			}
			base, equipped := measure("爆发"), measure("破坏")
			if len(base) != 4 || len(equipped) != 4 {
				t.Fatalf("unexpected hit counts: %d, %d", len(base), len(equipped))
			}
			for i, mult := range tc.multipliers {
				if base[i] <= 0 || math.Abs(equipped[i]-base[i]*mult) > 1e-7 {
					t.Errorf("hit %d: toughness loss = %g, want %g × %g", i, equipped[i], base[i], mult)
				}
			}
		})
	}
}
