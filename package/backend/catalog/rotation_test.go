package catalog_test

import (
	"math"
	"reflect"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

// The complete rotation from 后端开发需求.md, shared by the bare and equipped parties.
func threeCharacterRotation() combat.Request {
	maple, lily, xiaoyu := 1, 2, 0
	return combat.Request{Team: []combat.Build{{ID: "xiaoyu"}, {ID: "maple"}, {ID: "lily"}}, Actions: []combat.Input{
		{Action: combat.Switch, Slot: &maple}, {Action: combat.Heavy}, {Action: combat.Kibo},
		{Action: combat.Skill}, {Action: combat.Skill}, {Action: combat.Ultimate},
		{Action: combat.Switch, Slot: &lily}, {Action: combat.Kibo}, {Action: combat.Skill}, {Action: combat.Ultimate},
		{Action: combat.Switch, Slot: &xiaoyu}, {Action: combat.Kibo}, {Action: combat.Ultimate}, {Action: combat.Skill},
		{Action: combat.Light}, {Action: combat.Light}, {Action: combat.Light},
	}}
}

func TestThreeCharacterRotation(t *testing.T) {
	const xiaoyu, maple = 0, 1
	req := threeCharacterRotation()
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

func TestThreeCharacterRotationWithSpirits(t *testing.T) {
	r := catalog.New()
	req := threeCharacterRotation()
	bare, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	for slot, id := range []string{"flowerdance", "futurestar", "farmingtime"} {
		req.Team[slot].Spirit = &combat.Attachment{ID: id, Level: 100}
	}
	got, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.DurationMS != bare.DurationMS || got.TotalDamage <= bare.TotalDamage {
		t.Fatalf("with spirits: %d ms, %.2f damage; baseline: %d ms, %.2f damage",
			got.DurationMS, got.TotalDamage, bare.DurationMS, bare.TotalDamage)
	}
	// The shield snapshots level-90 Lily with a level-100 Farming Time.
	type effect struct {
		target int
		stat   string
		amount float64
	}
	want := []effect{
		{0, "strengthPct", .20}, {0, "overloadCrit", 3 * .065},
		{combat.Team, "attackPct", 2 * .054},
		{combat.Team, "shield", (3222 + 2628) * 1.21 * .065},
	}
	for _, w := range want {
		found := false
		for _, b := range got.Buffs {
			if b.Target == w.target && b.Stat == w.stat && math.Abs(b.Amount-w.amount) < 1e-8 {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing %+v among %+v", w, got.Buffs)
		}
	}
	replay, err := r.Simulate(req)
	if err != nil || !reflect.DeepEqual(replay, got) {
		t.Fatalf("equipped rotation changed on replay: %v", err)
	}
	t.Logf("equipped rotation: %d ms, %.2f expected damage, %.2f DPS", got.DurationMS, got.TotalDamage, got.DPS)
}

func TestMismatchedSpiritRoleKeepsStats(t *testing.T) {
	r := catalog.New()
	req := combat.Request{Team: []combat.Build{{ID: "xiaoyu"}}, Actions: []combat.Input{{Action: combat.Skill}}}
	bare, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	req.Team[0].Spirit = &combat.Attachment{ID: "futurestar", Level: 100}
	got, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range got.Buffs {
		if b.ID == "未来之星" {
			t.Fatalf("inactive profession bonus triggered: %+v", b)
		}
	}
	baseAttack := r.Characters["xiaoyu"].Definition.Levels[90].Attack
	want := bare.TotalDamage * (baseAttack + 477) / baseAttack
	if math.Abs(got.TotalDamage-want) > 1e-8 {
		t.Fatalf("damage %.4f, want %.4f with the spirit's base attack", got.TotalDamage, want)
	}
}
