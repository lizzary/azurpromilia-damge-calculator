package juicestone

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "action" && e.Slot == c.Owner() && e.EffectiveAction() == combat.Heavy {
		c.Buff(c.Owner(), name, "breakEfficiency", breakEfficiency, durationMS)
	}
}
