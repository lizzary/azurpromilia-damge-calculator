package heibaiwuan

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition: definition, SourceStages: public.SourceStages(),
	New: func(combat.Attachment) combat.Card { return &card{} },
}

type card struct{}

func (*card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: skillName, Apply: cast}
}

func (*card) Equip(c combat.Context, _ combat.Build) {
	c.Buff(combat.Team, "幽火", "critRate", teamCritRate, combat.Permanent)
}

func cast(c combat.Context) {
	c.Buff(combat.Team, skillName, "critDamage", baseCritDamage+c.Ratio("extraCritDamageCap"), durationMS)
	c.AddMarks("dark", darkMarks)
}
