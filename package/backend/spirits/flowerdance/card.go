// Package flowerdance implements the passive effects of 花之舞.
package flowerdance

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
	stacks int
}

func (c *card) OnEvent(ctx combat.Context, e combat.Event) {
	if e.Slot != ctx.Owner() || e.Action == combat.Kibo {
		return
	}
	switch e.Kind {
	case "overload":
		if e.Value > 0 && (e.Element == "wind" || e.Element == "light") {
			ctx.Buff(ctx.Owner(), "花之舞", "strengthPct", strengthBonus, strengthDuration)
		}
	case "action":
		switch e.EffectiveAction() {
		case combat.Light:
			// 文案未区分每层计时，新层刷新整组花舞的四秒持续时间。
			if !ctx.HasBuff(ctx.Owner(), "花舞") {
				c.stacks = 0
			}
			c.stacks = min(c.stacks+1, maxStacks)
		case combat.Skill, combat.Ultimate:
			c.stacks = maxStacks
		default:
			return
		}
		ctx.Buff(ctx.Owner(), "花舞", "overloadCrit", float64(c.stacks)*critPerStack, danceDuration)
	}
}
