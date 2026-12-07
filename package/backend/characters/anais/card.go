package anais

import (
	"fmt"

	"azurpromilia/combat"
)

type card struct {
	charged   bool
	healUntil int
}

func (a *card) OnEvent(_ combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		a.charged = false
	}
}

func (a *card) heal(c combat.Context, name string, ratio float64) {
	// 木桩不造成失血，记录每名队员的理论治疗量；低于 50% 生命的星赐条件不成立。
	c.Heal(combat.Team, name, c.Stat(c.Owner(), "hp")*ratio)
	if a.healUntil != 0 && c.Now() <= a.healUntil {
		for slot := 0; slot < c.TeamSize(); slot++ {
			c.GainEnergyFor(slot, 1)
		}
	}
}

func (a *card) Plan(_ combat.Context, action combat.Action, step int) combat.Move {
	switch action {
	case combat.Light:
		stage := (step - 1) % len(lightRatios)
		name := fmt.Sprintf("慈爱的惩戒·第%d段", stage+1)
		return combat.Move{Name: name, Healing: stage == 2, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit(name, "light", c.Ratio("light")*lightRatios[stage]/139)
			c.GainEnergy(lightEnergy[stage])
			a.charged = stage == 2
			if a.charged {
				a.heal(c, name, normalHeal)
			}
		}}
	case combat.Heavy:
		charged := a.charged
		name, key, energy := "慈爱的惩戒·重击", "heavy", heavyEnergy
		if charged {
			name, key, energy = "慈爱的惩戒·重击第二型", "charged", chargedEnergy
		}
		return combat.Move{Name: name, Healing: charged, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			a.charged = false
			c.Hit(name, "light", c.Ratio(key))
			c.GainEnergy(energy)
			if charged {
				a.heal(c, name, normalHeal)
			}
		}}
	case combat.Skill:
		return combat.Move{Name: "不许捣乱哦", Healing: true, DurationMS: combat.Missing, CooldownMS: skillCooldownMS, Apply: func(c combat.Context) {
			a.charged = false
			c.Hit("不许捣乱哦", "light", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			a.heal(c, "不许捣乱哦", skillHeal)
			c.AddMarks("light", 1)
			c.Buff(combat.Team, "不许捣乱哦", "attackPct", skillAttack, buffMS)
		}}
	case combat.Ultimate:
		return combat.Move{Name: "治疗时间到", Healing: true, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			a.charged = false
			c.Hit("治疗时间到", "light", c.Ratio("ultimate"))
			for _, element := range []string{"light", "earth"} {
				if c.ConsumeMarks(element, 1) > 0 {
					c.Overload("治疗时间到·超限", element, overloadRatio)
					c.Buff(combat.Team, "治疗时间到", "heavyDamage", heavyBuff, buffMS)
					break
				}
			}
			a.healUntil = c.Now() + healingMS
			end := a.healUntil
			for delay := healIntervalMS; delay <= healingMS; delay += healIntervalMS {
				c.After(delay, func(c combat.Context) {
					if a.healUntil == end {
						a.heal(c, "治疗时间到", tickHeal)
					}
				})
			}
		}}
	case combat.Exit:
		return combat.Move{Name: "后勤保障", CooldownMS: exitCooldownMS, Apply: func(c combat.Context) {
			c.Buff(c.Active(), "后勤保障", "attackPct", c.Ratio("exit"), buffMS)
		}}
	}
	return combat.Move{}
}
