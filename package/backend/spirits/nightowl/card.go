package nightowl

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	stacks int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	switch {
	case e.Kind == "markAdded" && c.Owner() == c.Active():
		// 原文按获得次数叠层，一次同时取得多枚仍记一层。
		s.stacks = min(maxStacks, s.stacks+1)
	case e.Kind == "action" && e.Slot == c.Owner() && e.Action == combat.Ultimate && s.stacks > 0:
		c.Buff(combat.Team, name, "overloadCrit", float64(s.stacks)*critPerStack, durationMS)
		s.stacks = 0
	}
}
