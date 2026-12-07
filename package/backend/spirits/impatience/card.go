package impatience

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	remainder int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "markConsumed" || e.Action == combat.Kibo || e.Slot != c.Owner() {
		return
	}
	s.remainder += int(e.Value)
	if s.remainder >= marksPerProc {
		s.remainder %= marksPerProc
		c.Buff(c.Owner(), "迫不及待", "strengthPct", strengthPct, durationMS)
	}
}
