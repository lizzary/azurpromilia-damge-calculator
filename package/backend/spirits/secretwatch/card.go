package secretwatch

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "heal" || e.Action == combat.Kibo || e.Slot != c.Owner() || e.Target == nil || e.Value <= 0 {
		return
	}
	if *e.Target == combat.Team {
		for member := 0; member < c.TeamSize(); member++ {
			c.Buff(member, name, "attackPct", attackPct, durationMS)
		}
		return
	}
	c.Buff(*e.Target, name, "attackPct", attackPct, durationMS)
}
