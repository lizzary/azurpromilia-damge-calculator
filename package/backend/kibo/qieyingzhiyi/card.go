package qieyingzhiyi

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, cast)

func cast(c combat.Context) {
	// 单目标命中后挂裂伤；奇波攻击及裂伤的周期伤害均不参与首版伤害结算。
	c.StackBuff(combat.Enemy, "裂伤", "lacerationStacks", 1, maxStacks, woundDurationMS)
}
