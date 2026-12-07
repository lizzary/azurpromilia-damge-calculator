// Package farmingtime implements 耕种之时 at tuning zero.
package farmingtime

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

func (card) OnEvent(c combat.Context, event combat.Event) {
	if event.Slot != c.Owner() || event.Kind != "action" {
		return
	}
	switch event.Action {
	case combat.Enter, combat.Exit:
		// 技能文案未给出护盾持续时间。木桩不攻击，护盾保留至下次施放刷新。
		shield := c.Stat(c.Owner(), "hp") * shieldRatio
		duration := combat.Value(definition.Parameters["shieldDurationMS"], combat.Permanent)
		c.Buff(combat.Team, definition.Name, "shield", shield, int(duration))
	}
}
