// Package sencailingdie implements 森彩灵蝶's active skill and its on-cast trait.
package sencailingdie

import "azurpromilia/combat"

type card struct {
	pollenStacks int
}

func (c *card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: "幻惑之风", Apply: c.cast}
}

func (c *card) cast(ctx combat.Context) {
	owner := ctx.Owner()
	if ctx.HasElement(owner, "wind") {
		// 按项目约定，奇波面板提供的额外加成始终取当前技能等级的上限。
		ctx.Buff(owner, "幻惑之风", "strengthPct", strengthBase+ctx.Ratio("strengthBonusCap"), strengthDurationMS)
	}
	// 活性磷粉适用于所有属性的搭档。文案未区分逐层计时，重施刷新整组持续时间。
	if !ctx.HasBuff(owner, "活性磷粉") {
		c.pollenStacks = 0
	}
	c.pollenStacks = min(c.pollenStacks+1, maxPollenStacks)
	ctx.Buff(owner, "活性磷粉", "attackPct", float64(c.pollenStacks)*attackPerStack, pollenDurationMS)
}
