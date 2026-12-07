package runawayflight

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "markAdded" && e.Element == "fire" && e.Value > 0 && c.Owner() == c.Active() {
		c.Buff(combat.Team, name, "strengthPct", strengthPct, durationMS)
	}
}
