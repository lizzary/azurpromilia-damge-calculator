package tingyushou

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, func(c combat.Context) {
	c.Buff(combat.Enemy, "受到伤害提高·大", "vulnerability", vulnerability, durationMS)
	c.AddMarks("thunder", thunderMarks)
})
