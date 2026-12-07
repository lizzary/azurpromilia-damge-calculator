package edible

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "markConsumed" && e.Slot == c.Owner() && e.EffectiveAction() == combat.Heavy && (e.Element == "water" || e.Element == "wood") {
		c.Buff(c.Owner(), name, "breakEfficiency", breakEfficiency, durationMS)
	}
}
