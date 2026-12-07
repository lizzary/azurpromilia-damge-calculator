package training

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() || e.Action == combat.Kibo || (e.Kind != "damage" && e.Kind != "overload") || e.Value <= 0 {
		return
	}
	switch e.Element {
	case "earth":
		c.Buff(c.Owner(), "修行中·光伤", "lightDamage", lightDamage, durationMS)
	case "light":
		c.Buff(c.Owner(), "修行中·重击", "heavyDamage", heavyDamage, durationMS)
	}
}
