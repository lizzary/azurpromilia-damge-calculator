package moonritual

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	stacks int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() {
		return
	}
	if e.Kind == "markConsumed" && e.Element == "fire" {
		c.Buff(c.Owner(), "月下秘仪·火印", "normalCritRate", critRate, rateMS)
	}
	if e.Kind == "action" && e.EffectiveAction() == combat.Light {
		// 文案未指定独立计时，按每次普攻刷新整组五秒处理。
		if !c.HasBuff(c.Owner(), "月下秘仪·普攻") {
			s.stacks = 0
		}
		s.stacks = min(maxStacks, s.stacks+1)
		c.Buff(c.Owner(), "月下秘仪·普攻", "normalCritDamage", float64(s.stacks)*critDamagePerStack, stackMS)
	}
}
