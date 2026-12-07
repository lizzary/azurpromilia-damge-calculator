package rebirth

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	heavyUntil int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	// 印记由队伍共享，只有后续重击要求携带者施放。
	if e.Kind == "markAdded" && (e.Element == "wood" || e.Element == "wind") {
		s.heavyUntil = c.Now() + windowMS
	}
	if e.Kind == "action" && e.Slot == c.Owner() && e.EffectiveAction() == combat.Heavy && c.Now() < s.heavyUntil {
		c.Buff(combat.Team, "新生", "attackPct", attackPct, durationMS)
	}
}
