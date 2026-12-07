package liaoyanchilong

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition: definition, SourceStages: public.SourceStages(),
	New: func(combat.Attachment) combat.Card { return &card{} },
}

type card struct{ flameCharges int }

func (k *card) Equip(c combat.Context, _ combat.Build) {
	k.flameCharges = dragonFlameCharges
	c.Buff(combat.KiboTarget(c.Owner()), "龙炎", "kiboSkillDamage", dragonFlamePerCharge*float64(k.flameCharges), combat.Permanent)
}

func (k *card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: skillName, Apply: k.cast}
}

func (k *card) cast(c combat.Context) {
	self := combat.KiboTarget(c.Owner())
	for _, target := range []int{self, c.Owner()} {
		c.Buff(target, "暴击伤害提高·大", "critDamage", critDamage, durationMS)
	}

	if k.flameCharges == 0 {
		return
	}
	k.flameCharges--
	if k.flameCharges == 0 {
		c.RemoveBuff(self, "龙炎")
		return
	}
	c.Buff(self, "龙炎", "kiboSkillDamage", dragonFlamePerCharge*float64(k.flameCharges), combat.Permanent)
}
