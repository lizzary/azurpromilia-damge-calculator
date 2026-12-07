package calmday

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	expiresAt int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "action" || e.Slot != c.Owner() {
		return
	}
	switch e.Action {
	case combat.Skill:
		s.expiresAt = c.Now() + durationMS
		c.Buff(combat.Team, name+"·攻击", "attackPct", attackPct, durationMS)
	case combat.Ultimate:
		if c.Now() < s.expiresAt {
			c.Buff(combat.Team, name+"·伤害", "damage", damageBonus, durationMS)
		}
	}
}
