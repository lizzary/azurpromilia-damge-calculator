package menghuajiuwei

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, cast)

func cast(c combat.Context) {
	// 特性在施放时给一层，主动整招命中再给三层。不同赋予者共用全队的「缘」。
	const perStack = basePerStack + extraPerStackCap
	for i := 0; i < castStacks+hitStacks; i++ {
		amount := c.StackBuff(combat.Team, "缘", "fireDamage", perStack, threshold, buffMS)
		if amount >= threshold*perStack-1e-9 {
			c.RemoveBuff(combat.Team, "缘")
			// 文案未单列「缘聚」时长，沿用「缘」的 16 秒窗口。
			c.Buff(combat.Team, "缘聚", "fireDamage", gatheredBonus, buffMS)
		}
	}
}
