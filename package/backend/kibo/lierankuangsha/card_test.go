package lierankuangsha_test

import (
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestHeatAdvancesWhilePartnerIsOffField(t *testing.T) {
	team := []combat.Build{{ID: "maple"}, {ID: "ruby", Kibo: &combat.Attachment{ID: "lierankuangsha"}}}
	var actions []combat.Input
	for i := 0; i < 80; i++ {
		actions = append(actions, combat.Input{Action: combat.Light})
	}
	result, err := catalog.New().Simulate(combat.Request{Team: team, Actions: actions})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, e := range result.Events {
		if e.Kind == "buff" && (e.Name == "低热" || e.Name == "高热") {
			if e.Stat != "critRate" || e.Target == nil || *e.Target != combat.KiboTarget(1) {
				t.Fatalf("incorrect heat target or stat: %+v", e)
			}
			if (e.Name == "低热" && e.Value != .04) || (e.Name == "高热" && e.Value != .08) {
				t.Fatalf("incorrect heat bonus: %+v", e)
			}
			seen[e.Name] = e.TimeMS
		}
	}
	if seen["低热"] != 20000 || seen["高热"] != 40000 {
		t.Fatalf("heat transitions at %v ms", seen)
	}
	for _, b := range result.Buffs {
		if b.ID == "低热" {
			t.Fatal("low heat still present at 40 seconds")
		}
	}
}
