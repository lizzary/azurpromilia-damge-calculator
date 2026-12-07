package huntingstance

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "overload" && e.Slot == c.Owner() && e.Action != combat.Kibo && e.Value > 0 && (e.Element == "fire" || e.Element == "wind") {
		c.Buff(c.Owner(), name, "fireDamage", fireDamage, durationMS)
	}
}
