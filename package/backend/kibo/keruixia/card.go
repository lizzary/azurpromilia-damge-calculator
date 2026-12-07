package keruixia

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition: definition, SourceStages: public.SourceStages(),
	New: func(combat.Attachment) combat.Card { return &card{} },
}

type card struct{ generation int }

func (k *card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: skillName, Apply: k.cast, Healing: true}
}

func (k *card) cast(c combat.Context) {
	bonus := baseBonus + c.Ratio("extraBonusCap")
	c.Buff(combat.Team, skillName, "attackPct", bonus, fieldMS)
	c.Buff(combat.Team, skillName, "defensePct", bonus, fieldMS)
	// 全队视为在领域内。同一只奇波重新布场时，重新计算治疗时点。
	k.generation++
	current := k.generation
	healRatio := c.Ratio("tickHealRatio")
	for delay := tickMS; delay <= fieldMS; delay += tickMS {
		c.After(delay, func(c combat.Context) {
			if current == k.generation {
				c.Heal(combat.Team, skillName, c.SourceStat("hp")*healRatio)
			}
		})
	}
}
