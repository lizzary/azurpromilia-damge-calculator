package chargetime

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() || e.Action == combat.Kibo {
		return
	}
	if e.Kind == "action" && e.Action == combat.Enter {
		c.Buff(c.Owner(), "充能时间·破势", "heavyBreakEfficiency", breakPct, breakMS)
	}
	if e.Kind == "markConsumed" && (e.Element == "water" || e.Element == "wood") {
		c.Buff(combat.Team, "充能时间·重击", "heavyDamage", heavyDamage, damageMS)
	}
}
