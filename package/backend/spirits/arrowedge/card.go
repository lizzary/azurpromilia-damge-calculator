package arrowedge

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	actions map[combat.Action]bool
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "action" || e.Slot != c.Owner() {
		return
	}
	switch action := e.EffectiveAction(); action {
	case combat.Light, combat.Heavy, combat.Skill, combat.Ultimate:
		s.actions[action] = true
		if len(s.actions) == 4 {
			clear(s.actions)
			c.Buff(c.Owner(), "利箭锋芒", "damage", damageBonus, durationMS)
		}
	}
}
