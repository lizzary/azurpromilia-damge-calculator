package luoxingmao

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.StarVolley(definition, skillName, cast)

func cast(c combat.Context, _ int) {
	// 光弹数量只影响奇波直伤。终结光弹整招最多消耗一枚共享光印记。
	c.ConsumeMarks("light", 1)
}
