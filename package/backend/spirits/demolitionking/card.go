package demolitionking

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "stanceBroken" && e.Slot == c.Owner() {
		c.Buff(combat.Team, name, "attackPct", attackPct, durationMS)
	}
}
