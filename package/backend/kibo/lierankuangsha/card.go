package lierankuangsha

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition: definition, SourceStages: public.SourceStages(),
	New: func(combat.Attachment) combat.Card { return &card{} },
}

type card struct{}

func (*card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: skillName, Apply: cast}
}

func (*card) Equip(c combat.Context, _ combat.Build) {
	// 按主动技能文案取 4% 和 8%。独立特性另列 5% 和 10%，两份描述均指同一「蓄力燃烧」。
	self := combat.KiboTarget(c.Owner())
	c.After(lowHeatMS, func(c combat.Context) {
		c.Buff(self, "低热", "critRate", lowCritRate, highHeatMS-lowHeatMS)
	})
	c.After(highHeatMS, func(c combat.Context) {
		c.Buff(self, "高热", "critRate", highCritRate, combat.Permanent)
	})
}

func cast(combat.Context) {
	// 高热只把奇波撞击切换为火伤；两阶段攻击均遵循首版奇波伤害规则。
}
