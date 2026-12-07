package onslaughtduel

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	aboveThreshold bool
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "markAdded" && e.Kind != "markConsumed" {
		return
	}
	above := c.TotalMarks() >= requiredMarks
	if above == s.aboveThreshold {
		return
	}
	s.aboveThreshold = above
	duration := graceMS
	if above {
		duration = combat.Permanent
	}
	c.Buff(c.Owner(), name, "strengthPct", strengthPct, duration)
}
