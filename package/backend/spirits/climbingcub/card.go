package climbingcub

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "buff" || e.Stat != "shield" || e.Value <= 0 || c.Owner() != c.Active() || e.Target == nil {
		return
	}
	if *e.Target == c.Owner() || *e.Target == combat.Team {
		c.Buff(combat.Team, name, "attackPct", attackPct, durationMS)
	}
}
