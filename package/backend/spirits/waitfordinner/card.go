package waitfordinner

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "markConsumed" && e.Action != combat.Kibo && e.Slot == c.Owner() {
		c.Buff(combat.Team, name, "attackPct", attackPct, durationMS)
	}
}
