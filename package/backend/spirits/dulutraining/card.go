package dulutraining

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	readyAt int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "action" && e.Action != combat.Kibo && e.Slot == c.Owner() && e.Healing && c.Now() >= s.readyAt {
		s.readyAt = c.Now() + cooldownMS
		c.GainEnergy(energy)
	}
}
