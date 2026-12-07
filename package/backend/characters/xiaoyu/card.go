// Package xiaoyu implements the zero-tuning form of 涂山小玉.
package xiaoyu

import (
	"fmt"

	"azurpromilia/combat"
)

const (
	bond = "与君结缘"
	jade = "玉未央"
)

type card struct {
	gauge, jadeStacks int
	// A skill or the last light attack can open a different heavy attack.
	branchFrom combat.Action
	nextLight  int
}

func (c *card) resetChain() {
	c.branchFrom = ""
	c.nextLight = 1
}

func (c *card) OnEvent(ctx combat.Context, e combat.Event) {
	// 切换即断连，包括星携技正处于冷却的二次入场。
	if e.Kind == "switch" || (e.Kind == "buffExpired" && e.Slot == ctx.Owner() && e.Name == bond) {
		c.resetChain()
	}
}

func (c *card) enterBond(ctx combat.Context) {
	c.gauge = 0
	c.resetChain()
	ctx.Record("resource", "缘结值", 0)
	ctx.Buff(ctx.Owner(), bond, "strengthPct", bondStrength, bondDuration)
}

func (c *card) gainGauge(ctx combat.Context, amount int) {
	c.gauge += amount
	if c.gauge >= bondThreshold {
		c.enterBond(ctx)
		ctx.AddMarks("wind", bondMarks)
		return
	}
	ctx.Record("resource", "缘结值", float64(c.gauge))
}

func (c *card) stackJade(ctx combat.Context) {
	// 文案只给了一个持续时间，按新叠层刷新整组八秒处理。
	if !ctx.HasBuff(ctx.Owner(), jade) {
		c.jadeStacks = 0
	}
	if c.jadeStacks < jadeMaxStacks {
		c.jadeStacks++
	}
	ctx.Buff(ctx.Owner(), jade, "attackPct", float64(c.jadeStacks)*jadeAttack, jadeDuration)
}

func consume(ctx combat.Context, element string, limit int) {
	count := ctx.ConsumeMarks(element, limit)
	for i := 0; i < count; i++ {
		ctx.Overload("印记超限", element, overloadPerMark)
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action, _ int) combat.Move {
	bonded := ctx.HasBuff(ctx.Owner(), bond)
	switch action {
	case combat.Light, combat.Heavy:
		if c.branchFrom != "" && (bonded || action == combat.Heavy) {
			return c.special(bonded)
		}
		if action == combat.Heavy {
			return c.heavy(bonded)
		}
		return c.light(bonded)
	case combat.Skill:
		return combat.Move{Name: "落花影", DurationMS: combat.Missing, CooldownMS: skillCooldown, Apply: func(ctx combat.Context) {
			c.resetChain()
			ctx.Hit("落花影", "wind", ctx.Ratio("skill"))
			ctx.GainEnergy(skillEnergy)
			consume(ctx, "light", 1)
			c.branchFrom = combat.Skill
		}}
	case combat.Ultimate:
		return combat.Move{Name: "世间缘", DurationMS: combat.Missing, Apply: func(ctx combat.Context) {
			ctx.Hit("世间缘", "wind", ctx.Ratio("ultimate"))
			consume(ctx, "wind", 3)
			consume(ctx, "light", 3)
			// 星决技直接进入或刷新状态；两枚风印记只在攒满缘结值时发放。
			c.enterBond(ctx)
			c.branchFrom = combat.Ultimate
			c.stackJade(ctx)
		}}
	case combat.Enter:
		return combat.Move{Name: "驭仙风", CooldownMS: enterCooldown, Apply: func(ctx combat.Context) {
			c.resetChain()
			ctx.Hit("驭仙风", "wind", ctx.Ratio("enter"))
			ctx.GainEnergy(enterEnergy)
			consume(ctx, "wind", 1)
			c.stackJade(ctx)
		}}
	}
	return combat.Move{}
}

func (c *card) light(bonded bool) combat.Move {
	key, label, stages := "light", "画扇春", ordinaryStages
	energy := lightEnergy[:]
	if bonded {
		key, label, stages = "bondLight", "结缘普攻", bondStages
		energy = bondLightEnergy[:]
	}
	stage := max(c.nextLight, 1)
	share := 1 / float64(stages)
	if bonded {
		share = bondLightShares[stage-1]
	}
	name := fmt.Sprintf("%s·%d", label, stage)
	return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(ctx combat.Context) {
		ctx.Hit(name, "wind", ctx.Ratio(key)*share)
		ctx.GainEnergy(energy[stage-1])
		c.resetChain()
		// 已起手的招式照常命中；强化在动作期间到期时，下次从普通第一段开始。
		if bonded && !ctx.HasBuff(ctx.Owner(), bond) {
			return
		}
		if stage < stages {
			c.nextLight = stage + 1
			return
		}
		c.branchFrom = combat.Light
		if !bonded {
			ctx.AddMarks("wind", 1)
		}
	}}
}

func (c *card) heavy(bonded bool) combat.Move {
	key, name := "heavy", "重击"
	energy := heavyEnergy
	if bonded {
		key, name = "bondHeavy", "强化重击"
		energy = bondHeavyEnergy
	}
	return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(ctx combat.Context) {
		ctx.Hit(name, "wind", ctx.Ratio(key))
		ctx.GainEnergy(energy)
		c.resetChain()
		if !bonded {
			c.gainGauge(ctx, gaugePerHeavy)
		}
		c.stackJade(ctx)
	}}
}

func (c *card) special(bonded bool) combat.Move {
	key, name := "specialHeavy", "特殊重击"
	energy := specialEnergy
	if bonded {
		key, name = "bondSpecial", "强化特殊重击"
		energy = bondSpecialEnergy
	}
	fromSkill := c.branchFrom == combat.Skill || c.branchFrom == combat.Ultimate
	return combat.Move{Name: name, DurationMS: combat.Missing, DamageAction: combat.Heavy, Apply: func(ctx combat.Context) {
		ctx.Hit(name, "wind", ctx.Ratio(key))
		ctx.GainEnergy(energy)
		consume(ctx, "wind", 1)
		c.resetChain()
		// 普通特殊重击能接普攻第三段。按需求的 Q E A A A 示例，
		// 技能接出的强化特殊重击也按此衔接，完整普攻接出的则从第一段重启。
		if !bonded || (fromSkill && ctx.HasBuff(ctx.Owner(), bond)) {
			c.nextLight = 3
		}
		if !bonded {
			c.gainGauge(ctx, gaugePerSpecial)
		}
		c.stackJade(ctx)
	}}
}
