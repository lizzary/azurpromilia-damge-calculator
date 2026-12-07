package shalle

import (
	"fmt"

	"azurpromilia/combat"
)

type card struct {
	nextLight      int
	empoweredUntil int // 勇毅可由普攻授予，投枪加伤窗口只由 E/Q 开启。
}

func (s *card) OnEvent(_ combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		s.nextLight = 1
	}
}

func (s *card) Plan(c combat.Context, action combat.Action, _ int) combat.Move {
	switch action {
	case combat.Light:
		stage := max(1, s.nextLight)
		name := fmt.Sprintf("流水贯石·第%d段", stage)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit(name, "water", c.Ratio("light")*lightRatios[stage-1]/lightTotal)
			c.GainEnergy(lightEnergy[stage-1])
			if stage == 6 {
				c.Buff(c.Owner(), "勇毅", "", 0, courageMS)
				c.AddMarks("water", 1)
			}
			s.nextLight = stage%len(lightRatios) + 1
		}}
	case combat.Heavy:
		if c.HasBuff(c.Owner(), "勇毅") {
			return s.javelin()
		}
		return combat.Move{Name: "流水贯石·重击", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			s.nextLight = 1
			c.Hit("流水贯石·重击", "light", c.Ratio("heavy")+c.Ratio("heavyRush"))
			c.GainEnergy(heavyEnergy)
		}}
	case combat.Skill, combat.Ultimate:
		name, cd := "旋光", skillCooldownMS
		if action == combat.Ultimate {
			name, cd = "恒世之枪", 0
		}
		return combat.Move{Name: name, DurationMS: combat.Missing, CooldownMS: cd, Apply: func(c combat.Context) {
			s.nextLight = 1
			c.Hit(name, "light", c.Ratio(string(action)))
			if action == combat.Skill {
				c.GainEnergy(skillEnergy)
				c.Buff(c.Owner(), "天马骑士", "attackPct", attackBonus, attackBuffMS)
			} else {
				c.AddMarks("light", 1)
			}
			c.Buff(c.Owner(), "勇毅", "", 0, courageMS)
			s.empoweredUntil = c.Now() + courageMS
		}}
	case combat.Enter:
		return combat.Move{Name: "踏波", CooldownMS: enterCooldownMS, Apply: func(c combat.Context) {
			s.nextLight = 5
			c.Hit("踏波", "light", c.Ratio("enter"))
			c.GainEnergy(enterEnergy)
		}}
	}
	return combat.Move{}
}

func (s *card) javelin() combat.Move {
	// 重击输入默认蓄满。动作类型在起手锁定，印记与加伤窗口在命中时检查。
	return combat.Move{Name: "流水贯石·投枪", DurationMS: combat.Missing, Apply: func(c combat.Context) {
		ratio := c.Ratio("javelin")
		if c.Now() < s.empoweredUntil && (c.Marks("water") >= javelinRequiredMarks || c.Marks("light") >= javelinRequiredMarks) {
			ratio *= 1 + c.Ratio("javelinBoost")
		}
		c.Hit("流水贯石·投枪", "light", ratio)
		c.GainEnergy(javelinEnergy)
		c.RemoveBuff(c.Owner(), "勇毅")
		s.nextLight = 5
	}}
}
