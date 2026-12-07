package maidrest

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot == c.Owner() && e.Element == "thunder" && e.Action != combat.Kibo && e.Value > 0 && (e.Kind == "damage" || e.Kind == "overload") {
		c.Buff(c.Owner(), name, "heavyDamage", heavyDamage, durationMS)
	}
}
