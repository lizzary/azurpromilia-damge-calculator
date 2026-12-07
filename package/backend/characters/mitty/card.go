package mitty

import (
	"fmt"

	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

type card struct {
	hunt, energyGeneration int
	attack, thunder        public.InheritedBuff
}

func (m *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		m.attack.Transfer(c)
		m.thunder.Transfer(c)
	}
}

func (m *card) Plan(c combat.Context, action combat.Action, step int) combat.Move {
	move := combat.Move{DurationMS: combat.Missing}
	switch action {
	case combat.Light:
		stage := (step - 1) % len(lightPercent)
		move.Name = fmt.Sprintf("破空箭·第%d段", stage+1)
		move.Apply = func(c combat.Context) {
			c.Hit(move.Name, "thunder", c.Ratio("light")*lightPercent[stage]/170)
			c.GainEnergy(lightEnergy[stage])
		}
	case combat.Heavy:
		// 输入没有蓄力时长，重击按满蓄力。蓄电在开始动作时决定此招的分支。
		charged := c.HasBuff(c.Owner(), "蓄电")
		move.Name = "破空箭·满蓄力"
		move.Apply = func(c combat.Context) {
			arrows := 1
			if charged {
				arrows = 3
			}
			// 三箭均命中同一木桩，额外两箭沿用满蓄力的直击倍率。
			c.Hit(move.Name, "thunder", float64(arrows)*c.Ratio("heavy"))
			c.GainEnergy(float64(arrows) * arrowEnergy)
			if charged {
				c.RemoveBuff(c.Owner(), "蓄电")
				c.AddMarks("thunder", 1)
			}
			if !c.HasBuff(combat.Enemy, "追猎") {
				m.hunt = 0
			}
			m.hunt = min(maxHunt, m.hunt+arrows)
			c.Buff(combat.Enemy, "追猎", "thunderVulnerability", float64(m.hunt)*huntPerStack, buffMS)
			// 每颗独立存续两秒并放电十二次；固定木桩上同帧的多球伤害合并记录。
			for tick := 1; tick <= orbHits; tick++ {
				c.After(tick*orbMS/orbHits, func(c combat.Context) {
					c.Hit("闪电球", "thunder", float64(arrows)*c.Ratio("orb"))
				})
			}
		}
	case combat.Skill:
		move.Name, move.CooldownMS = "迅风箭", skillCooldownMS
		move.Apply = func(c combat.Context) {
			c.Hit(move.Name, "thunder", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			c.AddMarks("thunder", 1)
			c.Buff(c.Owner(), "蓄电", "state", 1, buffMS)
			m.attack.Grant(c, "破穹之翼", "attackPct", attackBonus, buffMS)
			m.energyGeneration++
			cast := m.energyGeneration
			for sec := 1; sec <= energySeconds; sec++ {
				c.After(sec*1000, func(c combat.Context) {
					if cast != m.energyGeneration {
						return
					}
					for slot := 0; slot < c.TeamSize(); slot++ {
						c.GainEnergyFor(slot, energyPerTick)
					}
				})
			}
		}
	case combat.Ultimate:
		move.Name = "雷电强袭"
		move.Apply = func(c combat.Context) {
			c.Hit(move.Name, "thunder", c.Ratio("ultimate"))
			// 单目标的闪电箭矢可命中初始目标一次，场上没有下一个弹射目标。
			c.Hit("闪电链", "thunder", c.Ratio("chain"))
			c.AddMarks("thunder", 3)
			c.Buff(c.Owner(), "蓄电", "state", 1, buffMS)
			m.thunder.Grant(c, move.Name, "thunderDamage", thunderBonus, buffMS)
		}
	case combat.Exit:
		move.Name, move.CooldownMS = "唤雷箭", exitCooldownMS
		move.Apply = func(c combat.Context) {
			c.Hit(move.Name, "thunder", 11*c.Ratio("exit"))
			c.GainEnergy(exitEnergy)
			c.AddMarks("thunder", 1)
		}
	}
	return move
}
