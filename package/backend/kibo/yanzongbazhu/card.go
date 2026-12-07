package yanzongbazhu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, func(c combat.Context) {
	// 施放即视为命中，后续攻击在效果期间获得对该目标的削韧加成。
	c.Buff(combat.Enemy, debuffName, "breakVulnerability", breakVulnerability, durationMS)
})
