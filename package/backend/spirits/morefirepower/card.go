package morefirepower

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "action" && e.Action == combat.Skill && e.Slot == c.Owner() {
		c.Buff(c.Owner(), name, "breakEfficiency", breakEfficiency, durationMS)
	}
}
