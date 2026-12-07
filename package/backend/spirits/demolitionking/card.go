package demolitionking

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	// 当前训练木桩保持架势；只有实际的破架事件才能触发。
	if e.Kind == "stanceBroken" && e.Slot == c.Owner() {
		c.Buff(combat.Team, name, "attackPct", attackPct, durationMS)
	}
}
