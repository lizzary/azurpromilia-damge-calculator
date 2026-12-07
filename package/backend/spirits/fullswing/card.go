package fullswing

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (*card) OnEvent(c combat.Context, e combat.Event) {
	// 印记属于队伍。相同属性只刷新持续时间，各属性的效果共存。
	if e.Kind == "markAdded" {
		c.Buff(combat.Team, "热火朝天·"+e.Element, "attackPct", attackPct, durationMS)
	}
}
