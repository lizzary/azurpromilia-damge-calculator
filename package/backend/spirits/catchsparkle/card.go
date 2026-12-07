package catchsparkle

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	started   bool
	recoverAt int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	const name = "捕捉「闪亮」"
	if e.Kind == "start" && !s.started {
		s.started = true
		c.Buff(c.Owner(), name, "attackPct", attackPct, combat.Permanent)
	}
	// 目前木桩不反击。若轴上出现携带者受伤事件，从最近一次受伤起计时。
	if e.Kind == "damageTaken" && e.Slot == c.Owner() && e.Value > 0 && s.started {
		c.RemoveBuff(c.Owner(), name)
		s.recoverAt = c.Now() + recoveryMS
		c.After(recoveryMS, func(c combat.Context) {
			if c.Now() == s.recoverAt && !c.HasBuff(c.Owner(), name) {
				c.Buff(c.Owner(), name, "attackPct", attackPct, combat.Permanent)
			}
		})
	}
}
