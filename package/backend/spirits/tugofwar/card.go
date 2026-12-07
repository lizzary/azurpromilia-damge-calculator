package tugofwar

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	started bool
	readyAt int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	// 轴开始前可反复选首发。首个动作确定登场者，其后每次实际换人均算入场。
	switch {
	case e.Kind == "start" && !s.started:
		s.started = true
	case e.Kind == "switch" && s.started:
	default:
		return
	}
	if c.Active() == c.Owner() && c.Now() >= s.readyAt {
		s.readyAt = c.Now() + cooldownMS
		c.Buff(c.Owner(), name, "attackPct", attackPct, durationMS)
	}
}
