package biyulinglong

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, cast)

func cast(c combat.Context) {
	// 木桩不反击，奇波保持满血，满足生命值高于 80% 的条件。
	c.Buff(combat.KiboTarget(c.Owner()), "架势破坏效率提高·大", "breakEfficiency", breakEfficiency, durationMS)
}
