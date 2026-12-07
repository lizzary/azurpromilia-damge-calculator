package mokongqiu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.ActiveMove(definition, combat.Move{Name: skillName, Apply: cast, Healing: true})

func cast(c combat.Context) {
	c.Heal(combat.Team, skillName, c.SourceStat("hp")*c.Ratio("healRatio"))
	c.Buff(combat.Team, skillName, "strengthPct", baseStrength+c.Ratio("extraStrengthCap"), durationMS)
	for _, target := range []int{combat.KiboTarget(c.Owner()), c.Owner()} {
		c.Buff(target, "风压", "windDamage", windBonus, windMS)
	}
}
