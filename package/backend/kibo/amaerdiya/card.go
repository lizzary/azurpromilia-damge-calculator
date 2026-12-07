package amaerdiya

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.ActiveMove(definition, combat.Move{Name: skillName, Apply: cast, Healing: true})

func cast(c combat.Context) {
	bonus := baseBonus + c.Ratio("extraDamageCap")
	c.Buff(combat.Team, skillName, "waterDamage", bonus, buffMS)
	c.Buff(combat.Team, skillName, "lightDamage", bonus, buffMS)
	c.Heal(combat.Team, skillName, c.SourceStat("hp")*healRatio)
}
