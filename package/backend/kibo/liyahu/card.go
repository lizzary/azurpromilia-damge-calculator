package liyahu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.AgainstBrokenTarget(definition, skillName, cast, "獠牙", "brokenCritDamage", brokenCritDamage)

func cast(c combat.Context) {
	// 「獠牙」只修正利牙虎自身对已破架敌方造成的暴击伤害。
	c.Buff(combat.KiboTarget(c.Owner()), "暴击率提高·小", "critRate", critRate, durationMS)
}
