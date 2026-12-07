package kitchensecret

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	stacks int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() || e.Kind != "action" || e.Action != combat.Skill {
		return
	}
	// 未标明逐层计时，新层刷新整组持续时间。
	if !c.HasBuff(c.Owner(), "厨房的秘密") {
		s.stacks = 0
	}
	s.stacks = min(maxStacks, s.stacks+1)
	c.Buff(c.Owner(), "厨房的秘密", "strengthPct", float64(s.stacks)*strengthPctPerStack, durationMS)
}
