package homecoming

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() || e.Kind != "damage" || e.EffectiveAction() != combat.Light || e.Element == "true" || e.Value <= 0 {
		return
	}
	c.StackBuff(c.Owner(), name, "normalBreakEfficiency", breakPctPerStack, maxStacks, durationMS)
}
