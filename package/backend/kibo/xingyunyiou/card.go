package xingyunyiou

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = public.Active(definition, skillName, cast)

func cast(c combat.Context) {
	attack := baseAttack + c.Ratio("extraAttackCap")
	for slot := 0; slot < c.TeamSize(); slot++ {
		for _, target := range []int{slot, combat.KiboTarget(slot)} {
			if c.HasElement(target, "dark") {
				c.Buff(target, skillName, "attackPct", attack, attackDurationMS)
			}
		}
	}
	for _, target := range []int{c.Owner(), combat.KiboTarget(c.Owner())} {
		c.Buff(target, "幽暗氛围", "darkDamage", darkDamage, darkDamageDurationMS)
	}

	// 一级漩涡碰撞每段 85.9%，总计 773.1%。按木桩吃满九段、每次碰撞授一层估算。
	stacks := vortexHits
	if c.HasBuff(combat.Enemy, "黑暗星云") {
		stacks = maxStacks
	}
	c.Buff(combat.Enemy, "黑暗星云", "darkVulnerability", float64(stacks)*vulnerabilityPerStack, vulnerabilityDurationMS)

	// 混沌星云触发后随机中毒、裂伤、冰冻或麻痹；木桩不行动，首版奇波不造成伤害。
	c.Record("procChance", "混沌星云", chaosChance)
}
