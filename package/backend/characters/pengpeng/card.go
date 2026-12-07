package pengpeng

import (
	"fmt"

	"azurpromilia/combat"
)

var Character = combat.Character{Definition: definition, New: func(combat.Build) combat.Card { return &card{} }}

const opening = "芃式截拳·一段接二段"

type card struct {
	// 第一次轻击输入自动执行两段。下一次从第三段开始，再逐次推进第四段的连按。
	nextLight                int
	canDerive, enhancedSkill bool
	stacks                   int
}

func (p *card) OnEvent(c combat.Context, e combat.Event) {
	switch {
	case e.Kind == "switch":
		p.nextLight, p.canDerive = 0, false
	case e.Kind == "start" && e.Slot == c.Owner() && e.Action == combat.Light && e.Name == opening:
		// 两段各用一次轻击的默认耗时，让中途到期的增益按命中时刻结算。
		c.After(lightDuration, func(c combat.Context) {
			c.Hit("芃式截拳·第一段", "fire", c.Ratio("light")*openingWeights[0]/lightTotal)
			c.GainEnergy(openingEnergy[0])
		})
	}
}

func (p *card) light() combat.Move {
	switch p.nextLight {
	case 0:
		return combat.Move{Name: opening, DurationMS: 2 * lightDuration, Apply: func(c combat.Context) {
			c.Hit("芃式截拳·第二段", "fire", c.Ratio("light")*openingWeights[1]/lightTotal)
			c.GainEnergy(openingEnergy[1])
			p.nextLight, p.canDerive = 1, false
		}}
	case 1:
		return combat.Move{Name: "芃式截拳·第三段", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit("芃式截拳·第三段", "fire", c.Ratio("light")*openingWeights[2]/lightTotal)
			c.GainEnergy(openingEnergy[2])
			p.nextLight, p.canDerive = 2, false
		}}
	}
	stage := p.nextLight - 2
	name := fmt.Sprintf("芃式截拳·第四段连拳%d", stage+1)
	return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
		c.Hit(name, "fire", c.Ratio("light")*flurryWeights[stage]/lightTotal)
		c.GainEnergy(float64(flurryHits[stage]) * flurryEnergyPerHit)
		if stage == 0 {
			if !c.HasBuff(combat.Team, "连珠拳！") {
				p.stacks = 0
			}
			p.stacks = min(maxFlurryStacks, p.stacks+1)
			c.Buff(combat.Team, "连珠拳！", "heavyDamage", flurryHeavyBonus*float64(p.stacks), buffMS)
		}
		p.canDerive = true
		p.nextLight++
		if stage == len(flurryWeights)-1 {
			p.nextLight = 0
		}
	}}
}

func boost(c combat.Context, name string, amount float64) {
	for _, stat := range []string{"fireDamage", "earthDamage"} {
		c.Buff(combat.Team, name, stat, amount, buffMS)
	}
}

func (p *card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	m := combat.Move{DurationMS: combat.Missing}
	switch action {
	case combat.Light:
		return p.light()
	case combat.Heavy:
		derived := p.canDerive
		m.Name = "芃式截拳·重击"
		if derived {
			m.Name = "芃式截拳·派生重击"
		}
		m.Apply = func(c combat.Context) {
			p.nextLight, p.canDerive = 0, false
			if derived {
				c.Hit(m.Name, "fire", c.Ratio("derivedHeavy"))
				c.GainEnergy(derivedHeavyEnergy)
				for slot := 0; slot < c.TeamSize(); slot++ {
					c.GainEnergyFor(slot, heavyTeamEnergy)
				}
				p.enhancedSkill = true
				c.ReduceSkillCooldown(c.Owner(), heavyCooldownReduction)
			} else {
				c.Hit(m.Name, "fire", c.Ratio("heavy"))
				c.GainEnergy(heavyEnergy)
			}
		}
	case combat.Skill:
		m.Name = "蛟龙戏珠"
		m.CooldownMS = skillCooldown
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			if p.enhancedSkill {
				c.AddMarks("earth", 2)
				boost(c, m.Name, enhancedSkillBonus)
				p.enhancedSkill = false
			} else {
				c.AddMarks("earth", 1)
			}
			p.nextLight, p.canDerive = 0, false
		}
	case combat.Ultimate:
		m.Name = "猛虎扑食"
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio("ultimate"))
			c.AddMarks("earth", 3)
			boost(c, m.Name, ultimateBonus)
			p.nextLight, p.canDerive = 0, false
		}
	case combat.Exit:
		m.Name = "来打我啊！"
		m.CooldownMS = handoffCooldown
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio("exit"))
			c.GainEnergy(exitEnergy)
			c.AddMarks("earth", 1)
		}
	}
	return m
}
