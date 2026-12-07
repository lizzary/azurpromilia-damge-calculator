package yanzongbazhu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, func(c combat.Context) {
	// 视为施放时命中木桩。木桩保持架势，时间轴只记录破坏效率的生效与失效。
	c.Buff(combat.Enemy, debuffName, "breakVulnerability", breakVulnerability, durationMS)
})
