package starseed

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "action" || e.Slot != c.Owner() {
		return
	}
	if e.Action == combat.Skill || (e.Action == combat.Kibo && c.HasKibo()) {
		c.Buff(c.Owner(), name, "fireDamage", fireDamage, durationMS)
		if c.HasKibo() {
			c.Buff(c.Owner(), name, "kiboFireDamage", fireDamage, durationMS)
		}
	}
}
