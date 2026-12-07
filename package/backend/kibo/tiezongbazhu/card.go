package tiezongbazhu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, func(c combat.Context) {
	// 增益按攻击的雷属性生效，前后台队员均可受益。
	c.Buff(combat.Team, skillName, "thunderDamage", thunderBase+c.Ratio("extraThunderCap"), durationMS)
})
