package carefulbudget

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "action" || e.Slot != c.Owner() || e.EffectiveAction() != combat.Heavy {
		return
	}
	c.StackBuff(c.Owner(), name, "earthDamage", earthDamagePerStack, maxStacks, durationMS)
}
