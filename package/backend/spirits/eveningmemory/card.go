package eveningmemory

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if (e.Kind != "markAdded" && e.Kind != "markConsumed") || e.Element != "thunder" {
		return
	}
	active := c.Marks("thunder") >= requiredMarks
	if active == c.HasBuff(c.Owner(), name) {
		return
	}
	if active {
		c.Buff(c.Owner(), name, "skillDamage", skillBonus, combat.Permanent)
		c.Buff(c.Owner(), name, "ultimateDamage", skillBonus, combat.Permanent)
	} else {
		c.RemoveBuff(c.Owner(), name)
	}
}
