// Package tuotuolong implements the support effects of 驮驮龙's active skill.
package tuotuolong

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition:   definition,
	SourceStages: public.SourceStages(),
	New:          func(combat.Attachment) combat.Card { return card{} },
}

type card struct{}

func (card) Equip(c combat.Context, _ combat.Build) {
	c.Buff(combat.Team, "折光表皮", "lightOverloadDamage", lightOverloadBonus, combat.Permanent)
}

func (card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: skillName, Apply: func(c combat.Context) {
		// 按首版约定取奇波生命加成上限。全队共用一个光印记池。
		c.Buff(combat.Team, skillName, "attackPct", baseAttackBonus+c.Ratio("extraAttackCap"), durationMS)
		c.AddMarks("light", lightMarks)
	}}
}
