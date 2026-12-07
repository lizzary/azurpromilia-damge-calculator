package menghuajiuwei_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestSharedBondsConvertAndExpire(t *testing.T) {
	partner := &combat.Attachment{ID: "menghuajiuwei"}
	next := 1
	req := combat.Request{
		Team:    []combat.Build{{ID: "xiaoyu", Kibo: partner}, {ID: "maple", Kibo: partner}},
		Actions: []combat.Input{{Action: combat.Kibo}, {Action: combat.Switch, Slot: &next}, {Action: combat.Kibo}, {Action: combat.Kibo}},
	}
	r := catalog.New()
	result, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, b := range result.Buffs {
		if b.Target == combat.Team && b.Stat == "fireDamage" {
			got[b.ID] = b.Amount
		}
	}
	// Twelve shared layers produce one nine-layer conversion and three new layers.
	if math.Abs(got["缘"]-.15) > 1e-9 || got["缘聚"] != .10 {
		t.Fatalf("shared fire buffs = %v", got)
	}
	for i := 0; i < 32; i++ {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	result, err = r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range result.Buffs {
		if b.ID == "缘" || b.ID == "缘聚" {
			t.Fatalf("buff still active after 16 s: %+v", b)
		}
	}
}
