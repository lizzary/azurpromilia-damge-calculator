package hanyouyou

import (
	"fmt"

	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

var Character = combat.Character{Definition: definition, New: func(combat.Build) combat.Card { return &card{} }}

type card struct {
	nextMark  bool
	stacks    int
	fireBonus public.InheritedBuff
}

func (p *card) glow(c combat.Context, stacks int) {
	if !c.HasBuff(combat.Team, "灼灼") {
		p.stacks = 0
	}
	p.stacks = min(maxGlow, p.stacks+stacks)
	c.Buff(combat.Team, "灼灼", "strengthPct", strengthPerGlow*float64(p.stacks), buffMS)
}

func (p *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		p.fireBonus.Transfer(c)
	}
}

func (p *card) Plan(_ combat.Context, action combat.Action, step int) combat.Move {
	m := combat.Move{DurationMS: combat.Missing}
	switch action {
	case combat.Light:
		stage := (step - 1) % len(lightEnergy)
		m.Name = fmt.Sprintf("鸢回影·第%d段", stage+1)
		m.Apply = func(c combat.Context) {
			// 弹体轨道缺少完整命中数，按五段均摊总倍率；回能按已知弹数。
			c.Hit(m.Name, "fire", c.Ratio("light")/float64(len(lightEnergy)))
			c.GainEnergy(lightEnergy[stage])
		}
	case combat.Heavy:
		stage := (step - 1) % len(heavyHits)
		second := stage == 1
		m.Name = "鸢回影·重击一段"
		if second {
			m.Name = "鸢回影·重击二段"
		}
		m.Apply = func(c combat.Context) {
			key := [...]string{"heavy", "secondHeavy"}[stage]
			c.Hit(m.Name, "fire", heavyHits[stage]*c.Ratio(key))
			c.GainEnergy(heavyEnergy[stage])
			if c.HasBuff(combat.Enemy, "焰火") {
				detonation := [...]string{"焰火·一段引爆", "焰火·二段引爆"}[stage]
				c.Hit(detonation, "fire", fireworkHits*c.Ratio("firework"))
				c.GainEnergy(fireworkEnergy[stage])
				p.glow(c, 1)
				p.fireBonus.Grant(c, "来点好玩的！", "fireDamage", talentFireBonus, buffMS)
			}
			if second && p.nextMark {
				p.nextMark = false
				c.AddMarks("fire", 1)
			}
		}
	case combat.Skill:
		m.Name = "花照夜"
		m.CooldownMS = skillCooldown
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "fire", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			c.Buff(combat.Enemy, "焰火", "", 0, fireworkMS)
			c.AddMarks("fire", 1)
			p.nextMark = true
		}
	case combat.Ultimate:
		m.Name = "沐星雨"
		m.Apply = func(c combat.Context) {
			// 公测七次命中的一级轨道为 6×40% + 150%，公示倍率即总倍率。
			c.Hit(m.Name, "fire", c.Ratio("ultimate"))
			p.glow(c, maxGlow)
			c.AddMarks("fire", 3)
			c.Buff(combat.Team, "沐星雨", "strengthPct", ultimateStrength, ultimateBuffMS)
		}
	case combat.Exit:
		m.Name = "缚风烟"
		m.CooldownMS = handoffCooldown
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "wood", c.Ratio("exit"))
			c.GainEnergy(exitEnergy)
			c.AddMarks("fire", 1)
			// 文案将“施放后”列在精准防御项下，离场不触发灼灼。
		}
	}
	return m
}
