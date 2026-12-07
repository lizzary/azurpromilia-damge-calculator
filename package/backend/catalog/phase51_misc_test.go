package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase51SurgingWavesExpectedStacksAndIndividualExpiry(t *testing.T) {
	moves := spiritProbe{
		combat.Skill:    func(c combat.Context) { c.Buff(c.Owner(), "测量暴击", "critRate", .5, combat.Permanent) },
		combat.Light:    func(c combat.Context) { c.Hit("普通命中", "water", 1) },
		combat.Ultimate: func(c combat.Context) { c.Overload("超限不叠层", "water", 1) },
		combat.Heavy:    func(combat.Context) {},
	}
	actions := []combat.Action{combat.Skill, combat.Light, combat.Light, combat.Light, combat.Light, combat.Ultimate}
	for range 14 {
		actions = append(actions, combat.Heavy)
	}
	result := simulateSpirit(t, "surgingwaves", moves, actions...)
	// 四次独立的 50% 暴击期望两层；四次全暴击的 1/16 情况被三层上限截去一层。
	checkSpiritEvents(t, result, "buff", "碧水激浪", []int{2000, 3000, 4000, 5000, 17000, 18000, 19000},
		[]float64{.025, .05, .075, .05 * (2 - 1./16), .075, .05, .025})
	for _, b := range result.Buffs {
		if b.ID == "碧水激浪" {
			t.Fatal("last hit should expire at 20000 ms")
		}
	}
}

func TestPhase51DemolitionKingNeedsActualStanceBreak(t *testing.T) {
	r := catalog.New()
	moves := spiritProbe{
		combat.Light: func(c combat.Context) {
			c.Buff(c.Owner(), "测试破韧值", "breakPower", 100000, combat.Permanent)
			c.Hit("重创架势", "earth", 1)
		},
	}
	team := []combat.Build{
		addSpiritProbe(r, "carrier", "破坏", "demolitionking", moves),
		addSpiritProbe(r, "ally", "破坏", "", moves),
	}
	for _, tc := range []struct {
		mode string
		slot int
		want bool
	}{
		{"finite", 0, true},
		{"finite", 1, false},
		{"infinite", 0, false},
		{"broken", 0, false},
	} {
		result, err := r.Simulate(combat.Request{
			Team: team, Actions: []combat.Input{{Action: combat.Switch, Slot: &tc.slot}, {Action: combat.Light}},
			Target: combat.TargetOptions{Level: 1, ToughnessMode: tc.mode},
		})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, b := range result.Buffs {
			if b.ID == "破坏大王" {
				found = true
				if b.Target != combat.Team || b.Stat != "attackPct" || b.Amount != .15 || b.EndMS != 25000 {
					t.Errorf("unexpected stance break buff: %+v", b)
				}
			}
		}
		if found != tc.want {
			t.Errorf("%s target, attacker %d: 破坏大王 active = %t, want %t", tc.mode, tc.slot, found, tc.want)
		}
	}
}

func TestPhase51OnslaughtDuelGraceRequiresContinuousDeficit(t *testing.T) {
	moves := spiritProbe{
		combat.Light:    func(c combat.Context) { c.AddMarks("water", 1) },
		combat.Skill:    func(c combat.Context) { c.AddMarks("wind", 2) },
		combat.Heavy:    func(c combat.Context) { c.ConsumeMarks("water", 1) },
		combat.Ultimate: func(combat.Context) {},
	}
	actions := []combat.Action{combat.Light, combat.Skill, combat.Heavy, combat.Light, combat.Heavy}
	for range 8 {
		actions = append(actions, combat.Ultimate)
	}
	result := simulateSpirit(t, "onslaughtduel", moves, actions...)
	checkSpiritEvents(t, result, "buff", "猛攻对决", []int{2000, 3000, 4000, 5000}, []float64{.15, .15, .15, .15})
	checkSpiritEvents(t, result, "buffExpired", "猛攻对决", []int{13000}, []float64{0})
}

// Two identical action sets let us vary the turn order while keeping only the first member equipped.
func simulateSpiritSwitches(t *testing.T, spirit string, moves spiritProbe, inputs []combat.Input) combat.Result {
	t.Helper()
	r := catalog.New()
	role := r.Accessories[combat.Spirits][spirit].Definition.Role
	req := combat.Request{Actions: inputs}
	for _, id := range []string{"carrier", "ally"} {
		r.Characters[id] = combat.Character{
			Definition: combat.Definition{ID: id, Role: role, Levels: map[int]combat.Stats{90: {Attack: 100}}},
			New:        func(combat.Build) combat.Card { return moves },
		}
		req.Team = append(req.Team, combat.Build{ID: id})
	}
	req.Team[0].Spirit = &combat.Attachment{ID: spirit}
	result, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestPhase51ForestBallBuffsBothSidesOfHandoff(t *testing.T) {
	zero, one := 0, 1
	moves := spiritProbe{combat.Light: func(combat.Context) {}, combat.Enter: func(combat.Context) {}, combat.Exit: func(combat.Context) {}}
	inputs := []combat.Input{{Action: combat.Switch, Slot: &one}, {Action: combat.Light},
		{Action: combat.Switch, Slot: &zero}, {Action: combat.Switch, Slot: &one}}
	result := simulateSpiritSwitches(t, "forestball", moves, inputs)
	checkSpiritEvents(t, result, "buff", "林间舞会", []int{2000, 2000, 2000, 2000}, []float64{.1, .1, .1, .1})
	counts := map[string]int{}
	for _, b := range result.Buffs {
		if b.Target != combat.Team || b.EndMS != 26000 {
			t.Fatalf("unexpected handoff target or duration: %+v", b)
		}
		counts[b.Stat]++
	}
	if len(counts) != 2 || counts["damage"] != 1 || counts["damageReduction"] != 1 {
		t.Fatalf("unexpected final handoff stats: %+v", counts)
	}
}

func TestPhase51NightOwlCountsAcquisitionsOnFieldAndSpendsOnce(t *testing.T) {
	zero, one := 0, 1
	moves := spiritProbe{
		combat.Light:    func(c combat.Context) { c.AddMarks("wind", 2); c.ConsumeMarks("wind", 2) },
		combat.Ultimate: func(combat.Context) {},
	}
	inputs := []combat.Input{{Action: combat.Switch, Slot: &one}, {Action: combat.Light},
		{Action: combat.Switch, Slot: &zero}, {Action: combat.Light}, {Action: combat.Ultimate}, {Action: combat.Ultimate}}
	for range 6 {
		inputs = append(inputs, combat.Input{Action: combat.Light})
	}
	inputs = append(inputs, combat.Input{Action: combat.Ultimate})
	result := simulateSpiritSwitches(t, "nightowl", moves, inputs)
	checkSpiritEvents(t, result, "buff", "夜栖鸮语", []int{3000, 11000}, []float64{.03, .15})
}

func TestPhase51CleanupDistinguishesElementActionAndTarget(t *testing.T) {
	moves := spiritProbe{
		combat.Skill: func(c combat.Context) {
			c.AddMarks("dark", 2)
			c.ConsumeMarks("dark", 1)
			c.AddMarks("water", 1)
			c.AddMarks("thunder", 1)
		},
		combat.Light:    func(c combat.Context) { c.ConsumeMarks("water", 1) },
		combat.Heavy:    func(c combat.Context) { c.ConsumeMarks("dark", 1) },
		combat.Ultimate: func(c combat.Context) { c.ConsumeMarks("thunder", 1) },
	}
	result := simulateSpirit(t, "cleanup", moves, combat.Skill, combat.Light, combat.Heavy, combat.Ultimate)
	checkSpiritEvents(t, result, "buff", "彻底清理！", []int{3000, 4000}, []float64{.09, .12})
	var count int
	for _, b := range result.Buffs {
		if b.ID != "彻底清理！" {
			continue
		}
		ok := b.Stat == "breakEfficiency" && b.Target == 0 && b.EndMS == 27000 && math.Abs(b.Amount-.09) < 1e-8 ||
			b.Stat == "critRate" && b.Target == combat.Team && b.EndMS == 28000 && math.Abs(b.Amount-.12) < 1e-8
		if !ok {
			t.Fatal(b)
		}
		count++
	}
	if count != 2 {
		t.Fatalf("expected two concurrent cleanup buffs, saw %d", count)
	}
}
