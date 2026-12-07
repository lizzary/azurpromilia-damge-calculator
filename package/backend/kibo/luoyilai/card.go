package luoyilai

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, func(c combat.Context) {
	// 光束逐段叠神圣惩戒。命中次数未列明，按固定木桩吃满十层并于施放时结算。
	c.Buff(combat.Enemy, "神圣惩戒", "lightVulnerability", vulnerabilityPerStack*maxStacks, durationMS)
})
