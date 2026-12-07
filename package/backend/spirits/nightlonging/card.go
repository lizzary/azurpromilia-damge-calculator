package nightlonging

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if (e.Kind != "markAdded" && e.Kind != "markConsumed") || (e.Element != "water" && e.Element != "light") {
		return
	}
	// 队伍共用印记。两枚水或两枚光满足条件，混色各一枚不满足。
	enabled := c.Marks("water") >= requiredMarks || c.Marks("light") >= requiredMarks
	if enabled == c.HasBuff(c.Owner(), "羽夜的思念") {
		return
	}
	if !enabled {
		c.RemoveBuff(c.Owner(), "羽夜的思念")
		return
	}
	c.Buff(c.Owner(), "羽夜的思念", "heavyCritRate", heavyCritRate, combat.Permanent)
	c.Buff(c.Owner(), "羽夜的思念", "heavyDamage", heavyDamage, combat.Permanent)
}
