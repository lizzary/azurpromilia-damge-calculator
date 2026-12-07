package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase52ProfessionSpiritTriggers(t *testing.T) {
	moves := spiritProbe{
		combat.Light:    func(c combat.Context) { c.Hit("风普攻", "wind", 1) },
		combat.Heavy:    func(c combat.Context) { c.Hit("雷重击", "thunder", 1) },
		combat.Skill:    func(c combat.Context) { c.Overload("冰超限", "ice", 1) },
		combat.Ultimate: func(c combat.Context) { c.Overload("风超限", "wind", 1) },
	}
	for _, tc := range []struct {
		id, name, stat          string
		target, start, duration int
		value                   float64
	}{
		{"windwish", "风语之愿", "strengthPct", 0, 2000, 6000, .03},
		{"companionship", "陪伴", "heavyDamage", 0, 3000, 15000, .125},
		{"spearoath", "此身为枪", "heavyDamage", 0, 2000, 4000, .086},
		{"homecoming", "归来", "normalBreakEfficiency", 0, 1000, 4000, .034},
		{"whogoesthere", "来者何人", "strengthPct", combat.Team, 3000, 12000, .06},
		{"peachletter", "桃芳春笺", "windDamage", 0, 4000, 12000, .10},
		{"maidrest", "女仆的疗养日", "heavyDamage", 0, 2000, 5000, .12},
		{"prankprelude", "恶作剧前奏", "fireDamage", 0, 1000, 5000, .032},
	} {
		t.Run(tc.id, func(t *testing.T) {
			r := simulateSpirit(t, tc.id, moves, combat.Light, combat.Heavy, combat.Skill, combat.Ultimate)
			checkSpiritEvents(t, r, "buff", tc.name, []int{tc.start}, []float64{tc.value})
			want := combat.BuffState{Target: tc.target, ID: tc.name, Stat: tc.stat, Amount: tc.value, EndMS: tc.start + tc.duration}
			if len(r.Buffs) != 1 || r.Buffs[0] != want {
				t.Fatalf("buffs = %+v, want %+v", r.Buffs, want)
			}
		})
	}
}

func TestPhase52PrankPreludeCountsNormalHitsAndExpires(t *testing.T) {
	moves := spiritProbe{
		combat.Light: func(c combat.Context) {
			c.Hit("火普攻", "fire", 1)
			c.Hit("火普攻", "fire", 1)
			c.Hit("附带真伤", "true", 1)
		},
		combat.Heavy: func(combat.Context) {},
	}
	r := simulateSpirit(t, "prankprelude", moves, combat.Light, combat.Light, combat.Light,
		combat.Heavy, combat.Heavy, combat.Heavy, combat.Heavy, combat.Light)
	checkSpiritEvents(t, r, "buff", "恶作剧前奏",
		[]int{1000, 1000, 2000, 2000, 3000, 3000, 8000, 8000},
		[]float64{.032, .064, .096, .128, .16, .16, .032, .064})
}

func TestPhase52PaperWishesTracksFourIndependentTimers(t *testing.T) {
	idle := func(combat.Context) {}
	moves := spiritProbe{combat.Light: idle, combat.Heavy: idle, combat.Skill: idle, combat.Ultimate: idle}
	actions := []combat.Action{combat.Light, combat.Heavy, combat.Skill, combat.Ultimate}
	for range 17 {
		actions = append(actions, combat.Heavy)
	}
	r := simulateSpirit(t, "paperwishes", moves, actions...)
	checkSpiritEvents(t, r, "buffExpired", "扇底风·普攻", []int{21000}, []float64{0})
	want := map[string]int{"扇底风·重击": 41000, "扇底风·星鸣": 23000, "扇底风·星决": 24000}
	if len(r.Buffs) != len(want) {
		t.Fatal(r.Buffs)
	}
	for _, b := range r.Buffs {
		if b.Amount != .05 || b.Stat != "windDamage" || b.Target != 0 || b.EndMS != want[b.ID] {
			t.Fatal(b)
		}
	}
}

func TestPhase52DessertTimeBlockWindowAndRunawayFlightActiveCarrier(t *testing.T) {
	moves := spiritProbe{
		combat.Light:    func(c combat.Context) { c.AddMarks("wind", 1) },
		combat.Heavy:    func(c combat.Context) { c.Record("block", "格挡成功", 1) },
		combat.Skill:    func(c combat.Context) { c.AddMarks("fire", 1) },
		combat.Ultimate: func(combat.Context) {},
	}
	r := simulateSpirit(t, "desserttime", moves, combat.Light, combat.Heavy, combat.Skill, combat.Light, combat.Light,
		combat.Heavy, combat.Ultimate, combat.Ultimate, combat.Ultimate, combat.Ultimate, combat.Light)
	checkSpiritEvents(t, r, "buff", "甜点时光", []int{4000}, []float64{.10})
	zero, one := 0, 1
	r = simulateSpiritSwitches(t, "runawayflight", moves, []combat.Input{{Action: combat.Light},
		{Action: combat.Switch, Slot: &one}, {Action: combat.Skill}, {Action: combat.Switch, Slot: &zero}, {Action: combat.Skill}})
	checkSpiritEvents(t, r, "buff", "失控飞行", []int{3000}, []float64{.07})
}

func TestPhase52HerbHarvestAndSecretWatchTargetTheHealedMember(t *testing.T) {
	r := catalog.New()
	moves := spiritProbe{combat.Skill: func(combat.Context) {}, combat.Light: func(c combat.Context) { c.Heal(1, "单人治疗", 100) },
		combat.Ultimate: func(c combat.Context) { c.Heal(combat.Team, "全队治疗", 100) }}
	carrier := addSpiritProbe(r, "healer", "赋予", "herbharvest", moves)
	ally := addSpiritProbe(r, "ally", "", "", moves)
	// 角色本体面板与灵子面板合算后，两名受治者的生命上限不同。
	for i, id := range []string{carrier.ID, ally.ID} {
		r.Characters[id].Definition.Levels[90] = combat.Stats{HP: float64(i+1) * 1000}
	}
	result, err := r.Simulate(combat.Request{Team: []combat.Build{carrier, ally}, Actions: spiritActionList(combat.Ultimate, combat.Skill)})
	if err != nil {
		t.Fatal(err)
	}
	checkSpiritEvents(t, result, "buff", "药草大丰收", []int{2000}, []float64{.12})
	want := []float64{(1000 + 335) * 1.0338 * .06, 2000 * .06}
	healed := 0
	for _, e := range result.Events {
		if e.Kind == "heal" && e.Name == "药草大丰收" {
			if e.Target == nil || *e.Target != healed || healed >= len(want) || math.Abs(e.Value-want[healed]) > 1e-7 {
				t.Fatal(e)
			}
			healed++
		}
	}
	if healed != 2 {
		t.Fatalf("healed %d members", healed)
	}
	carrier.Spirit.ID = "secretwatch"
	result, err = r.Simulate(combat.Request{Team: []combat.Build{carrier, ally}, Actions: spiritActionList(combat.Light, combat.Ultimate, combat.Light)})
	if err != nil {
		t.Fatal(err)
	}
	wantEnds := map[int]int{0: 10000, 1: 11000}
	if len(result.Buffs) != 2 {
		t.Fatal(result.Buffs)
	}
	for _, b := range result.Buffs {
		if b.ID != "暗中观察" || b.Stat != "attackPct" || b.Amount != .09 || b.EndMS != wantEnds[b.Target] {
			t.Fatal(b)
		}
	}
}
