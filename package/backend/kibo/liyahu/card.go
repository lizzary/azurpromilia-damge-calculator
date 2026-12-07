package liyahu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, cast)

func cast(c combat.Context) {
	// 「獠牙」需要对已破架敌方造成奇波伤害，当前木桩保持架势。
	c.Buff(combat.KiboTarget(c.Owner()), "暴击率提高·小", "critRate", critRate, durationMS)
}
