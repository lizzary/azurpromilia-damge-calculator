package futurestar

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

var Spirit = combat.Accessory{
	Definition: definition,
	Rarity:     "紫色",
	Tunings:    []int{0},
	New:        func(combat.Attachment) combat.Card { return card{} },
}

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "action" || e.Action != combat.Skill || e.Slot != c.Owner() {
		return
	}
	// 文案未区分每层计时，按全队同名效果共用两层，再次触发刷新整组。
	stacks := 1
	if c.HasBuff(combat.Team, buffName) {
		stacks = maxStacks
	}
	c.Buff(combat.Team, buffName, "attackPct", float64(stacks)*attackPctPerStack, buffDurationMS)
}
