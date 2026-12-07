package metsa

import (
	"fmt"
	"math"

	"azurpromilia/combat"
)

var Character = combat.Character{Definition: definition, New: func(combat.Build) combat.Card { return &card{} }}

type card struct{ seedStacks int }

func (m *card) Plan(_ combat.Context, action combat.Action, step int) combat.Move {
	switch action {
	case combat.Light:
		stage := (step-1)%lightSteps + 1
		name := fmt.Sprintf("轻语·第%d段", stage)
		return combat.Move{Name: name, Healing: stage == 3, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			// 原表的普攻接触次数不完整，按公示总倍率均分为四段。
			c.Hit(name, "wood", c.Ratio("light")/lightSteps)
			c.GainEnergy(combat.Value(lightEnergy, confirmedLightEnergy[stage-1]))
			if stage == 3 {
				m.pickup(c, 1, 0)
			}
			if stage == 4 {
				thorns(c)
			}
		}}
	case combat.Heavy:
		return combat.Move{Name: "轻语·重击", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit("轻语·重击", "wood", c.Ratio("heavy"))
			c.GainEnergy(heavyEnergy)
			thorns(c)
		}}
	case combat.Skill:
		return combat.Move{Name: "浮茵", DurationMS: combat.Missing, CooldownMS: skillCooldownMS, Apply: func(c combat.Context) {
			c.Hit("浮茵", "wood", c.Ratio("skill"))
			c.GainEnergy(combat.Value(skillHitEnergy, 0))
			c.AddMarks("wind", 1)
			m.pickup(c, 0, 4)
		}}
	case combat.Ultimate:
		return combat.Move{Name: "森之祈愿", Healing: true, DurationMS: combat.Missing, Apply: m.ultimate}
	case combat.Exit:
		return combat.Move{Name: "林隙留影", Healing: true, CooldownMS: exitCooldownMS, Apply: func(c combat.Context) {
			c.Heal(combat.Team, "林隙留影", 4*c.Ratio("exit")*c.Stat(c.Owner(), "hp"))
		}}
	}
	return combat.Move{}
}

func thorns(c combat.Context) {
	c.Buff(combat.Enemy, "荆棘", "defensePct", -c.Ratio("thorns"), buffMS)
}

func woodAndWind(c combat.Context, name string, value float64) {
	for _, element := range []string{"wood", "wind"} {
		c.Buff(combat.Team, name, element+"Damage", value, buffMS)
	}
}

func (m *card) pickup(c combat.Context, butterfly, timber int) {
	// 无拾取操作，默认在命中处立即拾完；木桩不造成失血，治疗事件表示每名成员的理论治疗量。
	if butterfly > 0 {
		c.Heal(combat.Team, "蝶生之种", butterflyHealRatio*float64(butterfly)*c.Stat(c.Owner(), "hp"))
	}
	if timber > 0 {
		for slot := 0; slot < c.TeamSize(); slot++ {
			c.GainEnergyFor(slot, float64(timber))
		}
	}
	if !c.HasBuff(combat.Team, "育树之风") {
		m.seedStacks = 0
	}
	m.seedStacks = min(maxSeedStacks, m.seedStacks+butterfly+timber)
	perStack := min(seedBonusCap, seedDamage+bonusPerHPStep*math.Floor(c.BaseStat(c.Owner(), "hp")/seedHPStep))
	woodAndWind(c, "育树之风", float64(m.seedStacks)*perStack)
}

func (m *card) ultimate(c combat.Context) {
	c.Hit("森之祈愿", "wood", c.Ratio("ultimate"))
	c.Heal(combat.Team, "森之祈愿", 5*c.Ratio("ultimateHeal")*c.Stat(c.Owner(), "hp"))
	// 先检查轴上已有的印记。两种都有或均无时优先主属性；本次新增印记也可支付。
	element := "wood"
	if c.Marks("wood") == 0 && c.Marks("wind") > 0 {
		element = "wind"
	}
	c.AddMarks("wood", 1)
	c.AddMarks("wind", 1)
	c.ConsumeMarks(element, 1)
	c.Overload("森之祈愿·超限", element, overloadPerMark)
	bonus := min(prayerBonusCap, prayerDamage+bonusPerHPStep*math.Floor(c.BaseStat(c.Owner(), "hp")/prayerHPStep))
	woodAndWind(c, "森之祈愿", bonus)
	m.pickup(c, 3, 3)
}
