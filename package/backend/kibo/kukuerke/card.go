package kukuerke

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, cast)

func cast(c combat.Context) {
	// 风暴区域持续命中木桩。一级总倍率 1363.6% 对应 28 次 48.7% 的命中，足以叠满风舞。
	c.Buff(combat.KiboTarget(c.Owner()), "风舞", "attackPct", attackPerStack*maxStacks, durationMS)
}
