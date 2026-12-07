package spiritcall

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot == c.Owner() && e.Kind == "action" && e.Action == combat.Exit {
		// 木桩不造成失血，记录全队每名队员的理论回复量。
		c.Heal(combat.Team, "唤灵", c.Stat(c.Owner(), "hp")*healRatio)
		c.Buff(combat.Team, "唤灵", "attackPct", attackPct, durationMS)
	}
}
