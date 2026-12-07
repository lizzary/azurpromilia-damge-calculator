package liuguangjinmiexingmiao

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.StarVolley(definition, skillName, cast)

func cast(c combat.Context, bullets int) {
	// 单木桩承受全部星光弹，最后的璀璨光弹不附加烬灭。
	for i := 0; i < bullets; i++ {
		c.StackBuff(combat.Enemy, "烬灭", "defensePct", -defenseReduction, maxStacks, durationMS)
	}
}
