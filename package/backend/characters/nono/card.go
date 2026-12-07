package nono

import (
	"fmt"

	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

type card struct{ chargeFollow bool }

// E/Q 后的派生按紧随其后的角色输入处理，瞬发奇波不占用该窗口。
func (n *card) OnEvent(_ combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		n.chargeFollow = false
	}
}

func (n *card) Plan(_ combat.Context, action combat.Action, step int) combat.Move {
	switch action {
	case combat.Light:
		if n.chargeFollow {
			m := n.charged()
			m.DamageAction, m.PreserveCombo = combat.Heavy, true
			return m
		}
		stage := (step - 1) % len(lightWeights)
		name := fmt.Sprintf("咻咻嘿咻·第%d段", stage+1)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit(name, "earth", c.Ratio("light")*lightWeights[stage]/336)
			c.GainEnergy(lightEnergy[stage])
		}}
	case combat.Heavy:
		return n.charged()
	case combat.Skill:
		return combat.Move{Name: "轰隆隆锤", DurationMS: combat.Missing, CooldownMS: skillCD, Apply: func(c combat.Context) {
			c.Hit("轰隆隆锤", "earth", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			c.AddMarks("earth", 1)
			n.chargeFollow = true
		}}
	case combat.Ultimate:
		return combat.Move{Name: "呼拉拉猛锤", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit("呼拉拉猛锤", "earth", c.Ratio("ultimate"))
			consume(c, 3, ultimateMarkBreak)
			n.chargeFollow = true
		}}
	case combat.Enter:
		return combat.Move{Name: "嘭咚锤", CooldownMS: enterCD, Apply: func(c combat.Context) {
			c.Hit("嘭咚锤", "earth", c.Ratio("enter"))
			c.GainEnergy(enterEnergy)
		}}
	}
	return combat.Move{}
}

// 轴输入没有蓄力时长。主动重击默认蓄满，与 E/Q 后的派生使用相同倍率。
func (n *card) charged() combat.Move {
	const name = "咻咻嘿咻·三段蓄力"
	return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
		n.chargeFollow = false
		c.Hit(name, "earth", c.Ratio("heavy"))
		c.GainEnergy(heavyEnergy)
		consume(c, 1, heavyMarkBreak)
		c.Buff(combat.Team, "铛铛铛", "attackPct", attackBuff, attackBuffMS)
	}}
}

func consume(c combat.Context, limit int, extraBreak float64) {
	if count := c.ConsumeMarks("earth", limit); count > 0 {
		public.Pursuit(c, count)
		c.OverloadWithBreak("地印超限", "earth", float64(count)*overloadPerMark, extraBreak)
	}
}
