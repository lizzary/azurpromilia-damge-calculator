package peachletter

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot == c.Owner() && e.Kind == "overload" && e.Action != combat.Kibo && e.Element == "wind" && e.Value > 0 {
		c.Buff(c.Owner(), name, "windDamage", windDamage, durationMS)
	}
}
