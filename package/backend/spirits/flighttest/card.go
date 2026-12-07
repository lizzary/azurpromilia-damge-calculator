package flighttest

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "damage" && e.Slot == c.Owner() && e.EffectiveAction() == combat.Heavy && e.Element != "true" && e.Value > 0 && c.Marks("thunder") >= requiredMarks {
		c.StackBuff(combat.Team, name, "thunderDamage", thunderDamagePerStack, maxStacks, durationMS)
	}
}
