package dreampledge

import (
	"math"

	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	stacks, readyAt int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	// 同名全队效果共享层数；每个携带者独立计算触发间隔。
	if e.Kind == "buff" && e.Name == "一梦千约" && e.Target != nil && *e.Target == combat.Team {
		s.stacks = int(math.Round(e.Value / attackPctPerStack))
		return
	}
	if e.Slot != c.Owner() || e.Action == combat.Kibo || e.Element != "dark" || (e.Kind != "damage" && e.Kind != "overload") || e.Value <= 0 || c.Now() < s.readyAt {
		return
	}
	if !c.HasBuff(combat.Team, "一梦千约") {
		s.stacks = 0
	}
	s.readyAt = c.Now() + cooldownMS
	s.stacks = min(maxStacks, s.stacks+1)
	c.Buff(combat.Team, "一梦千约", "attackPct", float64(s.stacks)*attackPctPerStack, durationMS)
}
