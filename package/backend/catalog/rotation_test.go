package catalog_test

import (
	"math"
	"reflect"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

// Replay the complete rotation in 后端开发需求.md through the public registry.
func TestThreeCharacterRotation(t *testing.T) {
	maple, lily, xiaoyu := 1, 2, 0
	req := combat.Request{Team: []combat.Build{{ID: "xiaoyu"}, {ID: "maple"}, {ID: "lily"}}, Actions: []combat.Input{
		{Action: combat.Switch, Slot: &maple}, {Action: combat.Heavy}, {Action: combat.Kibo},
		{Action: combat.Skill}, {Action: combat.Skill}, {Action: combat.Ultimate},
		{Action: combat.Switch, Slot: &lily}, {Action: combat.Kibo}, {Action: combat.Skill}, {Action: combat.Ultimate},
		{Action: combat.Switch, Slot: &xiaoyu}, {Action: combat.Kibo}, {Action: combat.Ultimate}, {Action: combat.Skill},
		{Action: combat.Light}, {Action: combat.Light}, {Action: combat.Light},
	}}
	r := catalog.New()
	result, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	if result.Active != xiaoyu || result.DurationMS != 5000 || !result.Available[combat.Kibo].Ready || result.Available[combat.Skill].Ready || result.Available[combat.Ultimate].Ready {
		t.Fatal(result)
	}
	var initialAction, lastHit string
	ticks, kibos, consumedLight, consumedWind := 0, 0, 0, 0
	for _, e := range result.Events {
		switch {
		case e.Kind == "action" && initialAction == "":
			initialAction = e.Name
		case e.Kind == "action" && e.Action == combat.Kibo:
			kibos++
		case e.Kind == "damage" && e.Name == "肉垫冲击·法阵":
			ticks++
			if e.Slot != maple {
				t.Fatal(e)
			}
		case e.Kind == "damage" && e.Slot == xiaoyu && e.Element == "wind":
			lastHit = e.Name
		case e.Kind == "markConsumed" && e.Element == "light":
			consumedLight += int(e.Value)
		case e.Kind == "markConsumed" && e.Element == "wind":
			consumedWind += int(e.Value)
		}
	}
	if initialAction != "星喵舞步·重击" || lastHit != "强化特殊重击" || ticks != 3 || kibos != 3 || consumedLight != 4 || consumedWind != 4 {
		t.Fatalf("%s .. %s, ticks %d kibos %d consumed %d light %d wind", initialAction, lastHit, ticks, kibos, consumedLight, consumedWind)
	}
	total := 0.0
	for _, m := range result.Members {
		if m.Damage <= 0 {
			t.Fatal(m)
		}
		total += m.Damage
	}
	if math.Abs(total-result.TotalDamage) > 1e-8 || result.DPS != result.TotalDamage*1000/float64(result.DurationMS) {
		t.Fatal("damage totals differ")
	}
	again, err := r.Simulate(req)
	if err != nil || !reflect.DeepEqual(result, again) {
		t.Fatal("replaying the same build changed the result", err)
	}
	t.Logf("rotation: %d ms, %.2f expected damage, %.2f DPS", result.DurationMS, result.TotalDamage, result.DPS)
}
