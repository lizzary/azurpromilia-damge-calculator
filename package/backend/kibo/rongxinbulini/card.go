package rongxinbulini

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, cast)

func cast(c combat.Context) {
	// 全队共用印记池。弹跳甜心需要奇波实际造成伤害，首版不触发。
	c.AddMarks("light", lightMarks)
}
