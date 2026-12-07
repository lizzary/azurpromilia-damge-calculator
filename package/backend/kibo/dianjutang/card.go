package dianjutang

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition: definition, SourceStages: public.SourceStages(),
	New: func(combat.Attachment) combat.Card { return card{} },
}

type card struct{}

func (card) Equip(c combat.Context, _ combat.Build) {
	for slot := 0; slot < c.TeamSize(); slot++ {
		for _, target := range []int{slot, combat.KiboTarget(slot)} {
			if c.HasElement(target, "thunder") {
				c.Buff(target, "导电体", "thunderDamage", thunderBonus, combat.Permanent)
			}
		}
	}
}

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "markAdded" && e.Element == "thunder" {
		// 雷印记是队伍共享资源；一次获得多枚时，每枚分别计入层数。
		for i := 0; i < int(e.Value); i++ {
			c.StackBuff(combat.KiboTarget(c.Owner()), "快速充电", "overloadCrit", overloadCritPerMark, maxChargeStacks, chargeDurationMS)
		}
	}
}

func (card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: skillName, Apply: func(c combat.Context) {
		c.Buff(combat.KiboTarget(c.Owner()), skillName, "attackPct", attackBonus, attackDurationMS)
		// 有雷印时照常消耗并结算印记效果；奇波本身的超限攻击留待开放伤害后接入。
		c.ConsumeMarks("thunder", marksConsumed)
	}}
}
