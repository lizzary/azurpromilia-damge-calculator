package forestball

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "action" && e.Slot == c.Owner() && (e.Action == combat.Enter || e.Action == combat.Exit) {
		c.Buff(combat.Team, name, "damage", damageBonus, durationMS)
		c.Buff(combat.Team, name, "damageReduction", damageReduction, durationMS)
	}
}
