package suibingtu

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

func (*card) Equip(c combat.Context, _ combat.Build) {
	self := combat.KiboTarget(c.Owner())
	c.Buff(self, "元素亲和", "allElementDamage", affinityBonus, combat.Permanent)
	c.Buff(self, "元素亲和", "allElementDamageReduction", affinityBonus, combat.Permanent)
}

func cast(c combat.Context) {
	for slot := 0; slot < c.TeamSize(); slot++ {
		for _, target := range []int{slot, combat.KiboTarget(slot)} {
			if c.HasElement(target, "ice") {
				c.Buff(target, "架势破坏效率提高·大", "breakEfficiency", breakEfficiency, durationMS)
			}
		}
	}
	c.AddMarks("ice", iceMarks)
}
