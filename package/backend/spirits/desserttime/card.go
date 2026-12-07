package desserttime

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	blockUntil int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "block" && e.Slot == c.Owner() {
		s.blockUntil = c.Now() + blockWindowMS
	}
	// 印记由队伍共享；仅成功格挡后的首个风印触发。
	if e.Kind == "markAdded" && e.Element == "wind" && e.Value > 0 && c.Now() < s.blockUntil {
		s.blockUntil = 0
		c.Buff(combat.Team, name, "attackPct", attackPct, durationMS)
	}
}
