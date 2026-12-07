package amaerdiya

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, cast)

func cast(c combat.Context) {
	bonus := baseBonus + c.Ratio("extraDamageCap")
	c.Buff(combat.Team, skillName, "waterDamage", bonus, buffMS)
	c.Buff(combat.Team, skillName, "lightDamage", bonus, buffMS)
	c.Heal(combat.Team, skillName, c.SourceStat("hp")*healRatio)
}
