package catalog_test

import (
	"math"
	"slices"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestCharacterToughnessByHit(t *testing.T) {
	registry := catalog.New()
	for _, tc := range []struct {
		id     string
		action combat.Action
		losses []float64
	}{
		{"xiaoyu", combat.Heavy, []float64{375 * 7 * .0892}},
		{"maple", combat.Heavy, []float64{
			375 * .1083, 0, 375 * .1083, 0, 375 * .1083, 0, 375 * .1083, 0, 375 * .1083, 0,
		}}, // 每击有一次附加真伤
		{"lily", combat.Light, []float64{375 * 3 * .0527}},
		{"peipei", combat.Skill, []float64{560 * 5 * .0757, 560 * 6 * .0757}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			got, err := registry.Simulate(combat.Request{
				Team: []combat.Build{{ID: tc.id, Level: 90}}, Target: combat.TargetOptions{Level: 90},
				Actions: []combat.Input{{Action: tc.action}},
			})
			if err != nil {
				t.Fatal(err)
			}
			var losses []float64
			for _, e := range got.Events {
				if e.Kind == "damage" {
					losses = append(losses, e.ToughnessLoss)
				}
			}
			if !slices.EqualFunc(losses, tc.losses, func(a, b float64) bool { return math.Abs(a-b) < 1e-8 }) {
				t.Errorf("toughness per damage event = %v, want %v", losses, tc.losses)
			}
		})
	}
}
