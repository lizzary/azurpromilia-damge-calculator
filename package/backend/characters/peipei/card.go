package peipei

import (
	"fmt"

	"azurpromilia/combat"
)

const focus = "阴阳聚气"
const talent = "侠气纵横"

var Character = combat.Character{Definition: definition, New: func(combat.Build) combat.Card { return &card{} }}

type card struct {
	chargedStep int
	stacks      int
}

func (p *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "switch" || e.Kind == "buffExpired" && e.Name == focus && e.Slot == c.Owner() {
		p.chargedStep = 0
	}
}

func boosted(c combat.Context) bool { return c.Marks("earth") >= 2 || c.Marks("light") >= 2 }

func (p *card) Plan(c combat.Context, action combat.Action, step int) combat.Move {
	m := combat.Move{DurationMS: combat.Missing}
	switch action {
	case combat.Light:
		stage := (step - 1) % len(lightPercent)
		m.Name = fmt.Sprintf("佩式拳掌·第%d段", stage+1)
		m.Apply = func(c combat.Context) {
			p.chargedStep = 0
			c.Hit(m.Name, "earth", c.Ratio("light")*lightPercent[stage]/lightTotalPercent)
			c.GainEnergy(lightEnergy[stage])
		}
	case combat.Heavy:
		if c.HasBuff(c.Owner(), focus) {
			return p.charged()
		}
		m.Name = "佩式拳掌·重击"
		m.Apply = func(c combat.Context) {
			p.chargedStep = 0
			c.Hit(m.Name, "earth", c.Ratio("heavy"))
			c.GainEnergy(heavyEnergy)
		}
	case combat.Skill, combat.Ultimate:
		isSkill := action == combat.Skill
		m.Name = "佩佩元气弹"
		if isSkill {
			m.Name = "聚阴纳阳"
			m.CooldownMS = skillCD
		}
		m.Apply = func(c combat.Context) {
			p.chargedStep = 0
			key := string(action)
			earth := c.Ratio(key)
			if !isSkill && boosted(c) {
				earth *= 1 + c.Ratio("ultimateBonus")
			}
			c.Hit(m.Name, "earth", earth)
			c.Hit(m.Name+"·光", "light", c.Ratio(key+"Light"))
			if isSkill {
				c.GainEnergy(skillEnergy)
			}
			c.AddMarks("earth", 1)
			c.Buff(c.Owner(), focus, "", 0, focusMS)
		}
	case combat.Enter:
		m.Name = "侠佩掌"
		m.CooldownMS = enterCD
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "earth", c.Ratio("enter"))
			c.GainEnergy(enterEnergy)
			c.AddMarks("earth", 1)
		}
	}
	return m
}

func (p *card) charged() combat.Move {
	stage := p.chargedStep
	name := fmt.Sprintf("佩式拳掌·强化重击%d", stage+1)
	return combat.Move{Name: name, DurationMS: combat.Missing, PreserveCombo: true, Apply: func(c combat.Context) {
		earth := c.Ratio("chargedEarth") * chargedEarthPercent[stage] / chargedEarthTotalPercent
		if boosted(c) {
			earth *= 1 + c.Ratio("chargedBonus")
		}
		c.Hit(name, "earth", earth)
		c.Hit(name+"·光", "light", c.Ratio("chargedLight")*chargedLightPercent[stage]/chargedLightTotalPercent)
		c.GainEnergy(chargedEnergy[stage])
		if !c.HasBuff(c.Owner(), talent) {
			p.stacks = 0
		}
		p.stacks = min(maxStacks, p.stacks+1)
		c.Buff(c.Owner(), talent, "penetrationPct", penetration*float64(p.stacks), focusMS)
		p.chargedStep = (stage + 1) % len(chargedEarthPercent)
	}}
}
