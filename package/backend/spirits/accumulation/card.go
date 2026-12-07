package accumulation

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	started bool
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "start" || s.started {
		return
	}
	// 一条木桩轴是一场连续战斗。首个动作让全队入战，切人不脱战。
	s.started = true
	for stacks := 1; stacks <= maxStacks; stacks++ {
		c.After(stacks*intervalMS, func(c combat.Context) {
			c.Buff(c.Owner(), "积累", "attackPct", float64(stacks)*attackPctPerStack, combat.Permanent)
		})
	}
}
