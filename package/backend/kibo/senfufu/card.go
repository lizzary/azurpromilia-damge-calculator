package senfufu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition: definition, SourceStages: public.SourceStages(),
	New: func(combat.Attachment) combat.Card { return &card{} },
}

type card struct{ public.EntryTrait }

func (*card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: skillName, Apply: cast}
}

func cast(c combat.Context) {
	if c.ConsumeMarks("wood", woodMarkCost) == woodMarkCost {
		c.Buff(combat.KiboTarget(c.Owner()), "暴击伤害提高·大", "critDamage", critDamage, durationMS)
	}
}
