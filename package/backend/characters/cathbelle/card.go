package cathbelle

import (
	"fmt"

	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

var Character = combat.Character{Definition: definition, New: func(combat.Build) combat.Card { return &card{} }}

type card struct{ nextHeavy int }

func (p *card) OnEvent(c combat.Context, e combat.Event) {
	switch e.Kind {
	case "switch":
		p.nextHeavy = 0
	case "stanceBroken":
		if c.HasBuff(combat.Enemy, "逐客令·破架窗口") {
			c.RemoveBuff(combat.Enemy, "逐客令·破架窗口")
			c.Buff(combat.Team, "逐客令·破架", "attackPct", c.Ratio("breakAttack"), breakAttackMS)
		}
	}
}

func (p *card) Plan(_ combat.Context, action combat.Action, step int) combat.Move {
	m := combat.Move{DurationMS: combat.Missing}
	switch action {
	case combat.Light:
		stage := (step - 1) % len(lightWeights)
		m.Name = fmt.Sprintf("女仆的清扫·第%d段", stage+1)
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "thunder", c.Ratio("light")*lightWeights[stage]/lightTotal)
			c.GainEnergy(lightEnergy[stage])
			p.nextHeavy = [...]int{1, 2, 2, 3, 3}[stage]
		}
	case combat.Heavy:
		// 没有提前松开输入，派生重击按蓄满处理。
		form := max(p.nextHeavy, 1)
		key := [...]string{"heavy", "heavyTwo", "heavyThree"}[form-1]
		m.Name = [...]string{"女仆的清扫·重击", "女仆的清扫·重击第二型", "女仆的清扫·重击第三型"}[form-1]
		m.Apply = func(c combat.Context) {
			p.nextHeavy = 0
			c.Hit(m.Name, "thunder", c.Ratio(key))
			// 三型的蓄力与终结按可确认的接触计回能。
			c.GainEnergy(heavyEnergy[form-1])
			if form > 1 {
				extraBreak := heavyTwoMarkBreak
				if form == 3 {
					extraBreak = heavyThreeMarkBreak
				}
				consume(c, form-1, extraBreak)
				c.Buff(combat.Team, "怪力", "breakEfficiency", mightBonus, mightMS)
				if form == 2 {
					c.Buff(c.Owner(), "怪力·韧性", "tenacity", 1, mightMS)
				}
				c.ReduceSkillCooldown(c.Owner(), heavyCooldownReduction)
			}
		}
	case combat.Skill:
		m.Name = "女仆的问候礼"
		m.CooldownMS = skillCooldown
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "thunder", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			c.AddMarks("thunder", 1)
			c.AddMarks("dark", 1)
			p.nextHeavy = 2
		}
	case combat.Ultimate:
		m.Name = "女仆的逐客令"
		m.Apply = func(c combat.Context) {
			// 该次命中本身也可以打空架势槽，先在本帧打开触发窗口。
			c.Buff(combat.Enemy, "逐客令·破架窗口", "", 0, breakWindowMS)
			c.Hit(m.Name, "thunder", c.Ratio("ultimate"))
			consume(c, 2, ultimateMarkBreak)
			p.nextHeavy = 3
		}
	case combat.Enter:
		m.Name = "女仆的心得"
		m.CooldownMS = handoffCooldown
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "thunder", c.Ratio("enter"))
			p.nextHeavy = 2
		}
	}
	return m
}

func consume(c combat.Context, limit int, extraBreak float64) {
	// 选择可消耗更多的一色，相同则优先主属性雷。
	el := "thunder"
	if min(c.Marks("dark"), limit) > min(c.Marks(el), limit) {
		el = "dark"
	}
	n := c.ConsumeMarks(el, limit)
	for range n {
		public.Pursuit(c, 1)
		c.OverloadWithBreak("印记超限", el, overloadRatio, extraBreak)
	}
}
