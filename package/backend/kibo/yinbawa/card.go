// Package yinbawa implements 音霸蛙的风暴音域与演奏家。
package yinbawa

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition:   definition,
	SourceStages: public.SourceStages(),
	New:          func(combat.Attachment) combat.Card { return &card{} },
}

type card struct{ performance int }

func (k *card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: songName, Apply: k.play, Healing: true}
}

func (k *card) play(c combat.Context) {
	// 单人场上模型以施放时的主控为演奏家受益者。风印记由全队共享。
	c.Buff(c.Active(), traitName, "attackPct", attackBonus, attackBuffMS)
	c.AddMarks("wind", windMarks)

	// 重施替换上一轮，包括原定的终曲治疗。
	k.performance++
	current := k.performance
	energy := 100 * c.Ratio("windEnergyRatio")
	tickHeal, finalHeal := c.Ratio("tickHealRatio"), c.Ratio("finalHealRatio")
	for tick := 1; tick <= ticks; tick++ {
		c.After(tick*tickMS, func(c combat.Context) {
			if current != k.performance {
				return
			}
			hp := c.SourceStat("hp")
			c.Heal(combat.Team, songName, hp*tickHeal)
			if tick == ticks {
				c.Heal(combat.Team, songName+"·终曲", hp*finalHeal)
			}
			for slot := 0; slot < c.TeamSize(); slot++ {
				if c.HasElement(slot, "wind") {
					c.GainEnergyFor(slot, energy)
				}
			}
		})
	}
}
