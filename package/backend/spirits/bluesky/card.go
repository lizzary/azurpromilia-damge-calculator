package bluesky

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	stacks int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() || e.Action == combat.Kibo {
		return
	}
	if e.Kind == "action" && e.EffectiveAction() == combat.Light {
		// 两层威势共用刷新后的三秒窗口。
		if !c.HasBuff(c.Owner(), "威势") {
			s.stacks = 0
		}
		s.stacks = min(maxStacks, s.stacks+1)
		c.Buff(c.Owner(), "威势", "breakEfficiency", float64(s.stacks)*breakPerStack, stackDurationMS)
	}
	if e.Kind == "markConsumed" && e.Element == "wind" && s.stacks == maxStacks && c.HasBuff(c.Owner(), "威势") {
		s.stacks = 0
		c.RemoveBuff(c.Owner(), "威势")
		c.Buff(combat.Team, "碧空之下", "attackPct", attackPct, attackDurationMS)
	}
}
