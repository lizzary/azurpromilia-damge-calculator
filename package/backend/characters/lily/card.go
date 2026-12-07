// Package lily implements 莉莉 at tuning zero.
package lily

import (
	"fmt"

	"azurpromilia/combat"
)

var Character = combat.Character{
	Definition: definition,
	New:        func(combat.Build) combat.Card { return card{} },
}

type card struct{}

func (card) Plan(_ combat.Context, action combat.Action, step int) combat.Move {
	duration := int(definition.Parameters["actionDurationMS"])
	switch action {
	case combat.Light:
		stage := (step - 1) % lightSteps
		name := fmt.Sprintf("皇家枪术·第%d段", stage+1)
		ratioKey := fmt.Sprintf("light%d", stage+1)
		return combat.Move{Name: name, DurationMS: duration, Apply: func(c combat.Context) {
			c.Hit(name, "wind", c.Ratio(ratioKey))
			c.GainEnergy(lightEnergy[stage])
		}}
	case combat.Heavy:
		return combat.Move{Name: "皇家枪术·重击", DurationMS: duration, Apply: func(c combat.Context) {
			c.Hit("皇家枪术·重击", "wind", c.Ratio("heavy"))
			c.GainEnergy(heavyEnergy)
		}}
	case combat.Skill:
		return combat.Move{Name: "不屈之心", DurationMS: duration, CooldownMS: skillCooldownMS, Apply: func(c combat.Context) {
			c.Hit("不屈之心", "wind", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			c.AddMarks("wind", 1)
			c.Buff(combat.Team, "意志", "", 0, willMS)
			c.Buff(combat.Team, "不屈之心", "windDamage", windBonus, willMS)
		}}
	case combat.Ultimate:
		return combat.Move{Name: "绝境高墙", DurationMS: 0, Apply: func(c combat.Context) {
			// 木桩承受完整攻击，结算技能说明的印记上限。
			c.Hit("绝境高墙", "wind", c.Ratio("ultimate"))
			c.AddMarks("wind", 3)
			c.Buff(combat.Team, "意志", "", 0, willMS)
		}}
	case combat.Exit:
		// 离场交接即时生效。木桩不攻击，因此守护和意志都不会自行产生反击伤害。
		return combat.Move{Name: "骑士加护", DurationMS: 0, CooldownMS: guardCooldownMS, Apply: func(c combat.Context) {
			c.Buff(combat.Team, "守护", "damageReduction", c.Ratio("guard"), guardMS)
		}}
	default:
		return combat.Move{}
	}
}
