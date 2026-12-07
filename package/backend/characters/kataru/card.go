package kataru

import (
	"fmt"

	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

type card struct {
	guard, ultimateShield, attack public.InheritedBuff
	talentReady                   int
}

func (k *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		k.guard.Transfer(c)
		k.ultimateShield.Transfer(c)
		k.attack.Transfer(c)
	}
}

func (k *card) gainShield(c combat.Context, shield *public.InheritedBuff, name string, ratio float64) {
	shield.Grant(c, name, "shield", c.Stat(c.Owner(), "defense")*ratio, effectMS)
	if c.Now() >= k.talentReady {
		k.talentReady = c.Now() + talentCooldownMS
		for slot := 0; slot < c.TeamSize(); slot++ {
			c.ReduceSkillCooldown(slot, skillReductionMS)
		}
	}
}

func (k *card) hasShield(c combat.Context) bool {
	return k.guard.Active(c) || k.ultimateShield.Active(c)
}

func (k *card) Plan(_ combat.Context, action combat.Action, step int) combat.Move {
	switch action {
	case combat.Light:
		stage := (step - 1) % len(lightFire)
		name := fmt.Sprintf("坚盾乱打·第%d段", stage+1)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit(name, "fire", c.Ratio("light")*lightFire[stage]/107)
			if stage == 2 {
				c.Hit(name, "earth", c.Ratio("lightEarth"))
			}
			c.GainEnergy(lightEnergy[stage])
		}}
	case combat.Heavy:
		// 木桩不攻击。重击输入按蓄满三秒后立即松手反击。
		return combat.Move{Name: "坚盾乱打·反击", DurationMS: counterDurationMS, Apply: func(c combat.Context) {
			c.Hit("坚盾乱打·反击", "fire", c.Ratio("heavy"))
			c.GainEnergy(heavyEnergy)
			k.gainShield(c, &k.guard, "坚盾乱打·护盾", guardShieldRatio)
		}}
	case combat.Skill:
		return combat.Move{Name: "掩身冲锋", DurationMS: combat.Missing, CooldownMS: skillCooldownMS, Apply: func(c combat.Context) {
			c.HitWithStat("掩身冲锋", "earth", "defense", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			if k.hasShield(c) {
				for _, element := range []string{"fire", "earth"} {
					if c.ConsumeMarks(element, 1) > 0 {
						c.Overload("掩身冲锋·超限", element, overloadRatio)
						c.Buff(combat.Enemy, "掩身冲锋", "vulnerability", skillVulnerability, effectMS)
						break
					}
				}
			}
			c.AddMarks("earth", 1)
		}}
	case combat.Ultimate:
		return combat.Move{Name: "弯角的意志", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.HitWithStat("弯角的意志", "earth", "defense", c.Ratio("ultimate"))
			c.AddMarks("earth", 1)
			k.gainShield(c, &k.ultimateShield, "弯角的意志·护盾", ultimateShieldRatio)
		}}
	case combat.Exit:
		return combat.Move{Name: "不屈者", CooldownMS: exitCooldownMS, Apply: func(c combat.Context) {
			c.HitWithStat("不屈者", "earth", "defense", c.Ratio("exit"))
			c.GainEnergy(exitEnergy)
			if k.hasShield(c) {
				k.attack.Grant(c, "不屈者", "attack", c.Stat(c.Owner(), "defense")*exitAttackRatio, effectMS)
			}
		}}
	}
	return combat.Move{}
}
