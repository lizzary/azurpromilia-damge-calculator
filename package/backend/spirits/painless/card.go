package painless

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "heal" || e.Action != combat.Ultimate || e.Slot != c.Owner() || e.Target == nil || e.Value <= 0 {
		return
	}
	// 每位受治疗者分别刷新，交替全队与单体治疗时仍只有一份加成。
	if *e.Target == combat.Team {
		for slot := 0; slot < c.TeamSize(); slot++ {
			c.Buff(slot, name, "attackPct", attackPct, durationMS)
		}
		return
	}
	c.Buff(*e.Target, name, "attackPct", attackPct, durationMS)
}
