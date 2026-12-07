package zuanshanxi

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition: definition, SourceStages: public.SourceStages(),
	New: func(combat.Attachment) combat.Card { return card{} },
}

type card struct{}

func (card) Equip(c combat.Context, _ combat.Build) {
	// 木桩不会反击，奇波保持在 80% 生命阈值以上。
	c.Buff(combat.KiboTarget(c.Owner()), "积层角质", "damageReduction", damageReduction, combat.Permanent)
}

func (card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: skillName, Apply: func(c combat.Context) {
		c.Buff(combat.Enemy, "嘲讽", "taunt", 1, tauntMS)
		c.Buff(combat.Team, skillName, "defensePct", baseDefense+c.Ratio("extraDefenseCap"), durationMS)
	}}
}
