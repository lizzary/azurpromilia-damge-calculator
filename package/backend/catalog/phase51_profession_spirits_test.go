package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func simulateSpirit(t *testing.T, spirit string, moves spiritProbe, actions ...combat.Action) combat.Result {
	t.Helper()
	r := catalog.New()
	card := r.Accessories[combat.Spirits][spirit]
	r.Characters["carrier"] = combat.Character{
		Definition: combat.Definition{ID: "carrier", Role: card.Definition.Role,
			Levels: map[int]combat.Stats{90: {Attack: 100, CritDamage: 1.5}}},
		New: func(combat.Build) combat.Card { return moves },
	}
	req := combat.Request{Team: []combat.Build{{ID: "carrier", Spirit: &combat.Attachment{ID: spirit}}}}
	for _, action := range actions {
		req.Actions = append(req.Actions, combat.Input{Action: action})
	}
	result, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func checkSpiritEvents(t *testing.T, result combat.Result, kind, name string, times []int, values []float64) {
	t.Helper()
	seen := 0
	for _, e := range result.Events {
		if e.Kind != kind || e.Name != name {
			continue
		}
		if seen >= len(times) || e.TimeMS != times[seen] || math.Abs(e.Value-values[seen]) > 1e-8 {
			t.Fatalf("unexpected %s event #%d: %+v", name, seen, e)
		}
		seen++
	}
	if seen != len(times) {
		t.Fatalf("saw %d %s events, expected %d", seen, name, len(times))
	}
}

func TestPhase51TrainingQualifiesDamageBeforeApplyingBonuses(t *testing.T) {
	moves := spiritProbe{
		combat.Skill: func(c combat.Context) { c.Overload("地超限", "earth", 1) },
		combat.Light: func(c combat.Context) { c.Hit("光击", "light", 1) },
		combat.Heavy: func(c combat.Context) { c.Hit("风重击", "wind", 1) },
	}
	result := simulateSpirit(t, "training", moves, combat.Light, combat.Skill, combat.Light, combat.Heavy,
		combat.Heavy, combat.Heavy, combat.Heavy, combat.Heavy)
	const base = (100 + 78) * 950.0 / (950 + 1092) // 90 级木桩，测试携带者的暴击率为零。
	checkSpiritEvents(t, result, "damage", "光击", []int{1000, 3000}, []float64{base, base * 1.25})
	checkSpiritEvents(t, result, "damage", "风重击", []int{4000, 5000, 6000, 7000, 8000},
		[]float64{base * 1.2, base * 1.2, base * 1.2, base * 1.2, base})
}

func TestPhase51SpiritCallNeedsCompletedExit(t *testing.T) {
	r := catalog.New()
	zero, one := 0, 1
	req := combat.Request{
		Team: []combat.Build{{ID: "anais", Spirit: &combat.Attachment{ID: "spiritcall"}}, {ID: "xiaoyu"}},
		Actions: []combat.Input{{Action: combat.Switch, Slot: &one}, {Action: combat.Light},
			{Action: combat.Switch, Slot: &zero}, {Action: combat.Switch, Slot: &one},
			{Action: combat.Switch, Slot: &zero}, {Action: combat.Switch, Slot: &one}},
	}
	result, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	baseHP := r.Characters["anais"].Definition.Levels[90].HP
	checkSpiritEvents(t, result, "heal", "唤灵", []int{500}, []float64{(baseHP + 443) * 1.045 * .13})
	checkSpiritEvents(t, result, "buff", "唤灵", []int{500}, []float64{.13})
}

func TestPhase51KitchenSecretCapAndExpiry(t *testing.T) {
	moves := spiritProbe{combat.Skill: func(combat.Context) {}, combat.Heavy: func(combat.Context) {}}
	actions := []combat.Action{combat.Skill, combat.Skill, combat.Skill, combat.Skill}
	for range 19 {
		actions = append(actions, combat.Heavy)
	}
	result := simulateSpirit(t, "kitchensecret", moves, append(actions, combat.Skill)...)
	checkSpiritEvents(t, result, "buff", "厨房的秘密", []int{1000, 2000, 3000, 4000, 24000},
		[]float64{.075, .15, .225, .225, .075})
}

func TestPhase51NightLongingChecksSameColorAndOnlyBuffsHeavy(t *testing.T) {
	moves := spiritProbe{
		combat.Skill:    func(c combat.Context) { c.AddMarks("water", 1); c.AddMarks("light", 1) },
		combat.Heavy:    func(c combat.Context) { c.Hit("重击", "wind", 1) },
		combat.Light:    func(c combat.Context) { c.Hit("普攻", "wind", 1) },
		combat.Ultimate: func(c combat.Context) { c.ConsumeMarks("water", 1); c.ConsumeMarks("light", 1) },
	}
	result := simulateSpirit(t, "nightlonging", moves, combat.Skill, combat.Heavy, combat.Skill,
		combat.Heavy, combat.Light, combat.Ultimate, combat.Heavy)
	const base = (100 + 78) * 1.036 * 950 / (950 + 1092)
	const waterDebuff = (950 + 1092) / (950 + 1092*.995)
	// 单水+单光没有灵子加成。双水+双光时只有重击获得 20% 增伤与 10% 暴击率。
	checkSpiritEvents(t, result, "damage", "重击", []int{2000, 4000, 7000},
		[]float64{base * 1.004, base * 1.208 * 1.05, base * 1.004 * waterDebuff})
	checkSpiritEvents(t, result, "damage", "普攻", []int{5000}, []float64{base * 1.008})
}

func TestPhase51BlueSkyRequiresTwoLiveStacksAndConsumedWind(t *testing.T) {
	moves := spiritProbe{
		combat.Light: func(c combat.Context) { c.AddMarks("wind", 1) },
		combat.Skill: func(c combat.Context) { c.ConsumeMarks("wind", 1) },
		combat.Heavy: func(combat.Context) {},
	}
	result := simulateSpirit(t, "bluesky", moves, combat.Light, combat.Skill, combat.Light, combat.Skill,
		combat.Light, combat.Light, combat.Heavy, combat.Heavy, combat.Skill)
	checkSpiritEvents(t, result, "buff", "威势", []int{1000, 3000, 5000, 6000}, []float64{.1, .2, .1, .2})
	checkSpiritEvents(t, result, "buff", "碧空之下", []int{4000}, []float64{.1})
}

func TestPhase51DreamPledgeCooldownCapAndExpiry(t *testing.T) {
	moves := spiritProbe{
		combat.Light: func(c combat.Context) { c.Hit("暗击", "dark", 1); c.Overload("暗超限", "dark", 1) },
		combat.Heavy: func(c combat.Context) { c.Hit("水击", "water", 1) },
	}
	var actions []combat.Action
	for range 16 {
		actions = append(actions, combat.Light)
	}
	for range 19 {
		actions = append(actions, combat.Heavy)
	}
	result := simulateSpirit(t, "dreampledge", moves, append(actions, combat.Light)...)
	checkSpiritEvents(t, result, "buff", "一梦千约", []int{1000, 4000, 7000, 10000, 13000, 16000, 36000},
		[]float64{.044, .088, .132, .176, .22, .22, .044})
}
