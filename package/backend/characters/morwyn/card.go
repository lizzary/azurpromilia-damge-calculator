package morwyn

import (
	"fmt"

	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

type card struct {
	charges   public.Charges
	follow    combat.Action // E 与星携技的追击倍率各自随对应技能升级。
	nextLight int
}

func (*card) Equip(c combat.Context, _ combat.Build) {
	c.Buff(c.Owner(), "哈库茵之耀", "finalOverloadDamage", finalOverload, combat.Permanent)
}

func (m *card) resetChain() {
	m.nextLight, m.follow = 1, ""
}

func (m *card) OnEvent(_ combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		m.resetChain()
	}
}

func consume(c combat.Context, element string, limit int) {
	if n := c.ConsumeMarks(element, limit); n > 0 {
		c.Overload("印记超限", element, float64(n)*overloadPerMark)
	}
}

func (m *card) Plan(c combat.Context, action combat.Action, _ int) combat.Move {
	switch action {
	case combat.Light:
		if m.follow != "" {
			return m.followUp()
		}
		stage := max(1, m.nextLight)
		name := fmt.Sprintf("哈库茵剑舞·第%d段", stage)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit(name, "thunder", c.Ratio("light")*lightThunder[stage-1]/lightThunderTotal)
			c.Hit(name, "wind", c.Ratio("lightWind")*lightWind[stage-1]/lightWindTotal)
			c.GainEnergy(lightEnergy[stage-1])
			if stage == 4 && c.HasBuff(c.Owner(), "璀璨") {
				consume(c, "thunder", 1)
			}
			if stage == 5 {
				c.AddMarks("thunder", 1)
			}
			m.nextLight = stage%len(lightThunder) + 1
		}}
	case combat.Heavy:
		return combat.Move{Name: "哈库茵剑舞·重击", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			m.resetChain()
			c.Hit("哈库茵剑舞·重击", "thunder", c.Ratio("heavy"))
			energy := heavyEnergy
			if c.Marks("thunder") > 0 {
				energy += heavyMarkedEnergy
			}
			c.GainEnergy(energy)
		}}
	case combat.Skill:
		if wait := m.charges.ReadyIn(c.SkillClock()); wait > 0 {
			return combat.Move{CooldownMS: wait}
		}
		return combat.Move{Name: "涌雷动之跃", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			m.charges.Spend(c.SkillClock(), skillCooldownMS)
			m.follow = combat.Skill
			c.Hit("涌雷动之跃", "thunder", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
		}}
	case combat.Ultimate:
		return combat.Move{Name: "绽华章之舞", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			m.resetChain()
			c.Hit("绽华章之舞", "thunder", c.Ratio("ultimate"))
			consume(c, "thunder", ultimateMarks)
			consume(c, "wind", ultimateMarks)
			m.charges.Reset()
		}}
	case combat.Enter:
		return combat.Move{Name: "凝飓风之旋", CooldownMS: enterCooldownMS, Apply: func(c combat.Context) {
			m.follow = combat.Enter
			c.Hit("凝飓风之旋", "thunder", c.Ratio("enter"))
			c.GainEnergy(enterEnergy)
		}}
	}
	return combat.Move{}
}

func (m *card) followUp() combat.Move {
	from := m.follow
	key, name := "skillFollow", "涌雷动之跃·追击"
	if from == combat.Enter {
		key, name = "enterFollow", "凝飓风之旋·追击"
	}
	// 追击由轻击键派生，使用所属技能的伤害分类和默认一秒动作时间。
	return combat.Move{Name: name, DurationMS: combat.Missing, DamageAction: from, Apply: func(c combat.Context) {
		m.follow, m.nextLight = "", 4
		c.Hit(name, "thunder", c.Ratio(key))
		c.GainEnergy(followEnergy)
		c.Buff(c.Owner(), "璀璨", "", 0, brillianceMS)
		consume(c, "thunder", 1)
	}}
}
