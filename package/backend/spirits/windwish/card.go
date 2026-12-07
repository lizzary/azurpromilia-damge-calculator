package windwish

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() || e.Kind != "action" || e.EffectiveAction() != combat.Heavy {
		return
	}
	c.StackBuff(c.Owner(), name, "strengthPct", strengthPctPerStack, maxStacks, durationMS)
}
