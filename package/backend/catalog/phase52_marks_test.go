package catalog_test

import (
	"testing"

	"azurpromilia/combat"
)

func TestPhase52HeavyCastAndHeavyConsumption(t *testing.T) {
	moves := spiritProbe{
		combat.Light: func(c combat.Context) { c.AddMarks("water", 2) },
		combat.Skill: func(c combat.Context) { c.ConsumeMarks("water", 1) },
		combat.Heavy: func(c combat.Context) { c.ConsumeMarks("water", 1) },
	}
	actions := []combat.Action{combat.Heavy, combat.Light, combat.Skill, combat.Heavy}
	got := simulateSpirit(t, "juicestone", moves, actions...)
	checkSpiritEvents(t, got, "buff", "汁石就是力量", []int{1000, 4000}, []float64{.12, .12})
	got = simulateSpirit(t, "edible", moves, actions...)
	checkSpiritEvents(t, got, "buff", "可以吃吗", []int{4000}, []float64{.15})
}

func TestPhase52KungfuChecksEarthMarksAfterSkill(t *testing.T) {
	moves := spiritProbe{
		combat.Skill:    func(c combat.Context) { c.AddMarks("earth", 1) },
		combat.Ultimate: func(combat.Context) {},
	}
	got := simulateSpirit(t, "kungfu", moves, combat.Skill, combat.Skill, combat.Ultimate)
	checkSpiritEvents(t, got, "buff", "功夫是这样的！", []int{2000}, []float64{.09})
}

func TestPhase52ThunderMarksControlBuffs(t *testing.T) {
	moves := spiritProbe{
		combat.Skill: func(c combat.Context) { c.AddMarks("thunder", 1) },
		combat.Heavy: func(c combat.Context) {
			c.Hit("命中", "thunder", 1)
			c.Hit("附加真伤", "true", .1)
		},
		combat.Ultimate: func(c combat.Context) { c.ConsumeMarks("thunder", 1) },
	}
	actions := []combat.Action{combat.Skill, combat.Heavy, combat.Skill}
	for range 6 {
		actions = append(actions, combat.Heavy)
	}
	actions = append(actions, combat.Ultimate, combat.Heavy)
	got := simulateSpirit(t, "flighttest", moves, actions...)
	checkSpiritEvents(t, got, "buff", "飞行试验", []int{4000, 5000, 6000, 7000, 8000, 9000}, []float64{.028, .056, .084, .112, .14, .14})
	got = simulateSpirit(t, "eveningmemory", moves, actions...)
	checkSpiritEvents(t, got, "buff", "星晚的追忆", []int{3000, 3000}, []float64{.135, .135})
	checkSpiritEvents(t, got, "buffExpired", "星晚的追忆", []int{10000}, []float64{0})
}

func TestPhase52HuntingStanceRequiresFireOrWindOverload(t *testing.T) {
	moves := spiritProbe{
		combat.Light: func(c combat.Context) { c.Hit("普通火伤", "fire", 1) },
		combat.Skill: func(c combat.Context) { c.Overload("水超限", "water", 1) },
		combat.Heavy: func(c combat.Context) { c.Overload("风超限", "wind", 1) },
	}
	got := simulateSpirit(t, "huntingstance", moves, combat.Light, combat.Skill, combat.Heavy)
	checkSpiritEvents(t, got, "buff", "狩猎姿态", []int{3000}, []float64{.15})
}
