package ruby

import (
	"fmt"

	"azurpromilia/combat"
)

const heat = "红温"
const unlimited = "无限弹药"

var Character = combat.Character{Definition: definition, New: func(combat.Build) combat.Card { return &card{} }}

type card struct {
	ammo, heatStacks, markReady int
	normalStep, enhancedStep    int
	heavyUntil                  int
}

func (r *card) branch() {
	r.normalStep, r.enhancedStep, r.heavyUntil = 0, 1, 0
}

func (r *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		r.normalStep, r.enhancedStep, r.heavyUntil = 0, 0, 0
	}
}

func (r *card) addHeat(c combat.Context, count int) {
	if !c.HasBuff(c.Owner(), heat) {
		r.heatStacks = 0
	}
	r.heatStacks = min(maxHeat, r.heatStacks+count)
	bonus := heatPerStack * float64(r.heatStacks)
	c.Buff(c.Owner(), heat, "normalDamage", bonus, heatMS)
	c.Buff(c.Owner(), heat, "critRate", bonus, heatMS)
}

func (r *card) setAmmo(c combat.Context, value int) {
	r.ammo = min(magazine, value)
	c.Record("resource", "弹药", float64(r.ammo))
}

func (r *card) consume(c combat.Context, element string) int {
	n := c.ConsumeMarks(element, 1)
	if n > 0 {
		c.Overload("印记超限", element, overloadRatio)
		r.setAmmo(c, magazine)
	}
	return n
}

func (r *card) Plan(c combat.Context, action combat.Action, _ int) combat.Move {
	m := combat.Move{DurationMS: combat.Missing}
	switch action {
	case combat.Light:
		return r.light(c)
	case combat.Heavy:
		m.Name = "灵感的火花·装填"
		m.Apply = func(c combat.Context) {
			r.setAmmo(c, r.ammo+1)
			r.addHeat(c, 1)
			if c.Now() >= r.markReady {
				c.AddMarks("fire", 1)
				r.markReady = c.Now() + markIntervalMS
			}
			r.branch()
			r.heavyUntil = c.Now() + heavyWindowMS
		}
	case combat.Skill:
		m.Name = "艺术的舞曲"
		m.CooldownMS = skillCD
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			r.consume(c, "fire")
			r.branch()
		}
	case combat.Ultimate:
		m.Name = "封印，解除！"
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio("ultimate"))
			marks := r.consume(c, "thunder") + r.consume(c, "fire")
			if marks > 0 {
				c.Buff(c.Owner(), unlimited, "", 0, marks*infinitePerMarkMS)
			}
			r.addHeat(c, maxHeat)
			r.branch()
		}
	case combat.Enter:
		m.Name = "一瞬的灼热"
		m.CooldownMS = enterCD
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio("enter"))
			c.GainEnergy(enterEnergy)
			r.consume(c, "thunder")
			r.branch()
		}
	}
	return m
}

func (r *card) light(c combat.Context) combat.Move {
	free := c.HasBuff(c.Owner(), unlimited)
	if r.enhancedStep > 0 && (r.ammo > 0 || free) && (r.heavyUntil == 0 || c.Now() < r.heavyUntil) {
		stage := r.enhancedStep
		name := fmt.Sprintf("灵感的火花·强化普攻%d", stage)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			hits := enhancedHits[(stage-1)%len(enhancedHits)]
			pct := float64(enhancedHitPercent)
			if stage == magazine {
				pct = finisherHitPercent
			}
			c.Hit(name, "fire", c.Ratio("enhanced")*float64(hits)*pct/enhancedTotalPercent)
			c.GainEnergy(float64(hits) * enhancedHitEnergy)
			if !free {
				r.setAmmo(c, r.ammo-1)
			}
			r.addHeat(c, 1)
			r.heavyUntil = 0
			r.enhancedStep = stage + 1
			if stage == magazine {
				r.enhancedStep = 0
			}
		}}
	}
	stage := r.normalStep
	name := fmt.Sprintf("灵感的火花·第%d段", stage+1)
	return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
		c.Hit(name, "fire", c.Ratio("light")*lightPercent[stage]/lightTotalPercent)
		c.GainEnergy(lightEnergy[stage])
		r.normalStep = (stage + 1) % len(lightPercent)
		r.heavyUntil, r.enhancedStep = 0, 0
		if r.normalStep == 0 {
			r.enhancedStep = 1
		}
	}}
}
