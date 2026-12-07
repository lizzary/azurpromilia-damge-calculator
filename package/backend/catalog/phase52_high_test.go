package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase52ShieldsAndHealRecipients(t *testing.T) {
	r := catalog.New()
	first := addSpiritProbe(r, "first", "赋予", "climbingcub", spiritProbe{
		combat.Skill: func(c combat.Context) {
			c.Buff(1, "队友盾", "shield", 100, 5000)
			c.Buff(c.Owner(), "防御", "defense", 100, 5000)
			c.Buff(combat.Team, "全队盾", "shield", 100, 5000)
		},
	})
	second := addSpiritProbe(r, "second", "赋予", "painless", spiritProbe{
		combat.Skill: func(c combat.Context) {
			c.Buff(combat.Team, "全队盾", "shield", 100, 5000)
			c.Heal(0, "E单体治疗", 100)
		},
		combat.Ultimate: func(c combat.Context) {
			c.Heal(combat.Team, "Q全队治疗", 100)
			c.Heal(0, "Q单体治疗", 100)
		},
	})
	one := 1
	events := spiritEvents(t, r, []combat.Build{first, second}, []combat.Input{
		{Action: combat.Skill}, {Action: combat.Switch, Slot: &one}, {Action: combat.Skill}, {Action: combat.Ultimate},
	})
	assertSpiritBuffTimes(t, events, "攀高的幼崽", 1000)
	assertSpiritBuffTimes(t, events, "一点都不痛", 3000, 3000, 3000)
	recipients := [2]int{}
	for _, e := range events {
		if e.Name != "一点都不痛" {
			continue
		}
		if e.Target == nil || *e.Target < 0 || *e.Target >= len(recipients) || e.DurationMS != 20000 || e.Value != .10 {
			t.Fatal(e)
		}
		recipients[*e.Target]++
	}
	if recipients != [2]int{2, 1} {
		t.Fatal(recipients)
	}
}

func TestPhase52ActionWindowsAndMarkConsumption(t *testing.T) {
	noEffect := func(combat.Context) {}
	moves := spiritProbe{
		combat.Skill: noEffect, combat.Ultimate: noEffect, combat.Light: noEffect, combat.Heavy: noEffect,
	}
	actions := []combat.Action{combat.Ultimate, combat.Skill, combat.Ultimate}
	for range 13 {
		actions = append(actions, combat.Light)
	}
	actions = append(actions, combat.Ultimate) // Q lands exactly 15 s after E.
	result := simulateSpirit(t, "calmday", moves, actions...)
	assertSpiritBuffTimes(t, result.Events, "今日风平浪静·攻击", 2000)
	assertSpiritBuffTimes(t, result.Events, "今日风平浪静·伤害", 3000)
	result = simulateSpirit(t, "morefirepower", moves, combat.Ultimate, combat.Skill)
	checkSpiritEvents(t, result, "buff", "加大火力", []int{2000}, []float64{.06})

	result = simulateSpirit(t, "carefulbudget", moves, combat.Heavy, combat.Heavy, combat.Heavy, combat.Heavy, combat.Heavy,
		combat.Light, combat.Light, combat.Light, combat.Light, combat.Heavy)
	checkSpiritEvents(t, result, "buff", "精打细算", []int{1000, 2000, 3000, 4000, 5000, 10000},
		[]float64{.032, .064, .096, .128, .128, .032})

	moves[combat.Light] = func(c combat.Context) { c.AddMarks("wood", 2) }
	moves[combat.Heavy] = func(c combat.Context) { c.ConsumeMarks("wood", 2) }
	result = simulateSpirit(t, "waitfordinner", moves, combat.Heavy, combat.Light, combat.Heavy)
	checkSpiritEvents(t, result, "buff", "美味稍等片刻", []int{3000}, []float64{.045})
}

func TestPhase52DeploymentIgnoresPreselectionAndRespectsCooldown(t *testing.T) {
	moves := spiritProbe{combat.Light: func(combat.Context) {}}
	zero, one := 0, 1
	inputs := []combat.Input{
		{Action: combat.Switch, Slot: &one}, {Action: combat.Switch, Slot: &zero}, {Action: combat.Light},
		{Action: combat.Switch, Slot: &one}, {Action: combat.Switch, Slot: &zero}, {Action: combat.Switch, Slot: &one},
	}
	for range 11 {
		inputs = append(inputs, combat.Input{Action: combat.Light})
	}
	inputs = append(inputs, combat.Input{Action: combat.Switch, Slot: &zero})
	result := simulateSpiritSwitches(t, "tugofwar", moves, inputs)
	checkSpiritEvents(t, result, "buff", "拉锯！战！", []int{0, 12000}, []float64{.09, .09})
}

func TestPhase52WovenWarmthRequiresIncomingDamage(t *testing.T) {
	moves := spiritProbe{
		combat.Light: func(c combat.Context) { c.Hit("打木桩", "wind", 1) },
		combat.Skill: func(c combat.Context) { c.Record("damageTaken", "受击", 1) },
		combat.Heavy: func(c combat.Context) { c.Heal(c.Owner(), "自疗", 100) },
	}
	result := simulateSpirit(t, "wovenwarmth", moves, combat.Light, combat.Heavy, combat.Skill, combat.Heavy)
	checkSpiritEvents(t, result, "buff", "编织温暖", []int{3000, 3000}, []float64{.06, .05})
	checkSpiritEvents(t, result, "heal", "自疗", []int{2000, 4000}, []float64{100, 105})
}

func TestPhase52PartnerBonusesStayOnTheirPartner(t *testing.T) {
	r := catalog.New()
	r.Dummy.Defense = 0
	r.Accessories[combat.Kibos]["probe"] = combat.Accessory{
		Definition: combat.Definition{ID: "probe", Levels: map[int]combat.Stats{90: {Attack: 100}}},
		New: func(combat.Attachment) combat.Card {
			return spiritProbe{combat.Kibo: func(c combat.Context) { c.Hit("奇波火伤", "fire", 1) }}
		},
	}
	noEffect := func(combat.Context) {}
	first := addSpiritProbe(r, "first", "", "sleepbaby", spiritProbe{combat.Skill: noEffect})
	second := addSpiritProbe(r, "second", "", "starseed", spiritProbe{combat.Skill: noEffect})
	first.Kibo = &combat.Attachment{ID: "probe", Level: 90}
	second.Kibo = &combat.Attachment{ID: "probe", Level: 90}
	one := 1
	events := spiritEvents(t, r, []combat.Build{first, second}, []combat.Input{
		{Action: combat.Kibo}, {Action: combat.Switch, Slot: &one}, {Action: combat.Kibo}, {Action: combat.Kibo},
	})
	checkSpiritEvents(t, combat.Result{Events: events}, "damage", "奇波火伤", []int{0, 0, 0}, []float64{114, 100, 107})
	second.Kibo = nil
	events = spiritEvents(t, r, []combat.Build{second}, spiritActionList(combat.Kibo, combat.Skill))
	assertSpiritBuffTimes(t, events, "星之种", 1000)
}

func TestPhase52MarkAndHealingEnergy(t *testing.T) {
	r := catalog.New()
	first := addSpiritProbe(r, "carrier", "增幅", "starwill", spiritProbe{
		combat.Ultimate: func(combat.Context) {},
		combat.Light:    func(c combat.Context) { c.AddMarks("wood", 5) },
	})
	ch := r.Characters["carrier"]
	ch.Definition.Parameters = map[string]float64{"ultimateEnergy": 100}
	r.Characters["carrier"] = ch
	second := addSpiritProbe(r, "ally", "", "", spiritProbe{combat.Light: func(c combat.Context) { c.AddMarks("earth", 1) }})
	one := 1
	result, err := r.Simulate(combat.Request{Team: []combat.Build{first, second}, Actions: []combat.Input{
		{Action: combat.Ultimate}, {Action: combat.Light}, {Action: combat.Light}, {Action: combat.Switch, Slot: &one}, {Action: combat.Light},
	}})
	if err != nil {
		t.Fatal(err)
	}
	checkSpiritEvents(t, result, "energy", "星决蓄能", []int{2000}, []float64{1.6})

	// 艾妮丝 Q 的每两秒治疗均源于同一次施放。
	actions := []combat.Action{combat.Ultimate}
	for range 20 {
		actions = append(actions, combat.Heavy)
	}
	for _, id := range []string{"", "dulutraining"} {
		member := combat.Build{ID: "anais"}
		if id != "" {
			member.Spirit = &combat.Attachment{ID: id}
		}
		result, err = r.Simulate(combat.Request{Team: []combat.Build{member}, Actions: spiritActionList(actions...)})
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, e := range result.Events {
			if e.Kind == "energy" && e.Action == combat.Ultimate && math.Abs(e.Value-1.6) < 1e-8 {
				count++
				if e.TimeMS != 1000 {
					t.Fatal(e)
				}
			}
		}
		if (id == "" && count != 0) || (id != "" && count != 1) {
			t.Fatalf("spirit %q granted energy %d times", id, count)
		}
	}
}
