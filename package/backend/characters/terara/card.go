package terara

import (
	"fmt"

	"azurpromilia/combat"
)

type card struct{}

func (card) Plan(c combat.Context, action combat.Action, step int) combat.Move {
	m := combat.Move{DurationMS: combat.Missing}
	switch action {
	case combat.Light:
		stage := (step - 1) % len(lightPercent)
		m.Name = fmt.Sprintf("狼行焰影·第%d段", stage+1)
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio("light")*lightPercent[stage]/334)
			c.GainEnergy(lightEnergy[stage])
			if stage == len(lightPercent)-1 {
				consume(c, "fire", 1)
				ignite(c)
			}
		}
	case combat.Heavy:
		if c.HasBuff(c.Owner(), "炽腾") {
			m.Name = "狼行焰影·派生重击"
			m.Healing = true
			m.Apply = func(c combat.Context) {
				c.RemoveBuff(c.Owner(), "炽腾")
				// 默认持续长按打满：十二次 20%，收招三次 20% 和一次 60%。
				c.Hit(m.Name, "fire", c.Ratio("chargedHeavy"))
				c.GainEnergy(chargedEnergy)
				c.Heal(c.Owner(), "狼行焰影·自疗", c.SourceStat("attack")*healPerHit*chargedHits)
				consume(c, "fire", 1)
			}
		} else {
			m.Name = "狼行焰影·重击"
			m.Apply = func(c combat.Context) {
				c.Hit(m.Name, "fire", c.Ratio("heavy"))
				c.GainEnergy(heavyEnergy)
			}
		}
	case combat.Skill, combat.Enter:
		key, energy := "skill", skillEnergy
		m.Name, m.CooldownMS = "跃空行枪", skillCooldownMS
		if action == combat.Enter {
			key, energy = "enter", enterEnergy
			m.Name, m.CooldownMS = "奔野之狼", enterCooldownMS
		}
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio(key))
			c.GainEnergy(energy)
			c.AddMarks("fire", 1)
			ignite(c)
		}
	case combat.Ultimate:
		m.Name = "灼焰烈舞"
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio("ultimate"))
			c.Hit(m.Name, "wind", c.Ratio("ultimateWind"))
			consume(c, "fire", 2)
			consume(c, "wind", 2)
			c.Buff(c.Owner(), m.Name, "strengthPct", ultimateStrength, buffMS)
			ignite(c)
		}
	}
	return m
}

func consume(c combat.Context, el string, limit int) {
	if n := c.ConsumeMarks(el, limit); n > 0 {
		c.Overload("印记超限", el, overloadPerMark*float64(n))
	}
}

func ignite(c combat.Context) {
	c.Buff(c.Owner(), "炽腾", "state", 1, buffMS)
	c.Buff(c.Owner(), "最强猎人", "defensePct", hunterDefense, buffMS)
	c.GainEnergy(hunterEnergy)
}
