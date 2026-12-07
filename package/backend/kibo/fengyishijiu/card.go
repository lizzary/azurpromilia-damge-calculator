package fengyishijiu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, cast)

func cast(c combat.Context) {
	// 暴击增益的短暂延迟并入瞬发动作结算。
	self := combat.KiboTarget(c.Owner())
	for _, target := range []int{self, c.Owner()} {
		c.Buff(target, "暴击率提高·大", "critRate", critBonus, critMS)
		c.Buff(target, "风压", "windDamage", windBonus, windMS)
	}
	c.Buff(self, "天空领主", "penetrationPct", penetrationBonus, penetrationMS)
}
