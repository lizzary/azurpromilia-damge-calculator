// Package sencailingdie implements 森彩灵蝶's active skill and traits.
package sencailingdie

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition: definition, SourceStages: public.SourceStages(),
	New: func(combat.Attachment) combat.Card { return &card{} },
}

type card struct{ public.EntryTrait }

func (*card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: "幻惑之风", Apply: cast}
}

func cast(ctx combat.Context) {
	owner := ctx.Owner()
	if ctx.HasElement(owner, "wind") {
		// 按项目约定，奇波面板提供的额外加成始终取当前技能等级的上限。
		ctx.Buff(owner, "幻惑之风", "strengthPct", strengthBase+ctx.Ratio("strengthBonusCap"), strengthDurationMS)
	}
	// 活性磷粉适用于所有属性的搭档。文案未区分逐层计时，重施刷新整组持续时间。
	for _, target := range []int{owner, combat.KiboTarget(owner)} {
		ctx.StackBuff(target, "活性磷粉", "attackPct", attackPerStack, maxPollenStacks, pollenDurationMS)
	}
}
