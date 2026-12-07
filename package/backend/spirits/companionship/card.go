package companionship

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot == c.Owner() && e.Kind == "action" && e.Action == combat.Skill {
		c.Buff(c.Owner(), name, "heavyDamage", heavyDamage, durationMS)
	}
}
