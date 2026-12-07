package herbharvest

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() || e.Kind != "action" || e.Action != combat.Skill {
		return
	}
	for member := 0; member < c.TeamSize(); member++ {
		c.Heal(member, name, c.Stat(member, "hp")*healHPRatio)
	}
	c.Buff(combat.Team, name, "critDamage", critDamage, durationMS)
}
