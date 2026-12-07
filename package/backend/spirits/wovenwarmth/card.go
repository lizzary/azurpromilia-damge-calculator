package wovenwarmth

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "damageTaken" && e.Slot == c.Owner() && e.Value > 0 {
		c.Buff(c.Owner(), name, "defensePct", defensePct, durationMS)
		c.Buff(c.Owner(), name, "healingReceived", healingReceived, durationMS)
	}
}
