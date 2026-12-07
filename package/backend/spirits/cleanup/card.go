package cleanup

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "markConsumed" || e.Slot != c.Owner() || (e.Element != "thunder" && e.Element != "dark") {
		return
	}
	switch e.EffectiveAction() {
	case combat.Heavy:
		c.Buff(c.Owner(), name, "breakEfficiency", breakEfficiency, durationMS)
	case combat.Ultimate:
		c.Buff(combat.Team, name, "critRate", critRate, durationMS)
	}
}
