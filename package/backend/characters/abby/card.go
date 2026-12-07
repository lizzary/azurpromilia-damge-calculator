package abby

import (
	"fmt"

	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

var Character = combat.Character{Definition: definition, New: func(combat.Build) combat.Card { return &card{} }}

type card struct {
	nextHeavy int
}

func (a *card) Plan(_ combat.Context, action combat.Action, step int) combat.Move {
	switch action {
	case combat.Light:
		stage := (step - 1) % lightSteps
		name := fmt.Sprintf("阿比快打·第%d段", stage+1)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit(name, "water", c.Ratio("light")*lightWeights[stage]/269)
			c.GainEnergy(lightEnergy[stage])
			a.nextHeavy = [lightSteps]int{1, 2, 3, 3}[stage]
		}}
	case combat.Heavy:
		return a.heavy()
	case combat.Skill:
		return combat.Move{Name: "阿比突击", DurationMS: combat.Missing, CooldownMS: skillCooldownMS, Apply: func(c combat.Context) {
			c.Hit("阿比突击", "water", c.Ratio("skill"))
			c.AddMarks("water", 2)
			c.GainEnergy(skillEnergy)
			a.nextHeavy = 2
		}}
	case combat.Enter:
		return combat.Move{Name: "阿比咆哮", CooldownMS: enterCooldownMS, Apply: func(c combat.Context) {
			c.Hit("阿比咆哮", "water", c.Ratio("enter"))
			c.GainEnergy(enterEnergy)
			a.nextHeavy = 3
		}}
	case combat.Ultimate:
		return combat.Move{Name: "饿龙吐息", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			a.nextHeavy = 1
			c.Hit("饿龙吐息", "water", c.Ratio("ultimate"))
			a.consume(c, 1, ultimateMarkBreak)
			c.Buff(combat.Enemy, "饿龙吐息", "vulnerability", c.Ratio("vulnerability"), vulnerabilityMS)
		}}
	}
	return combat.Move{}
}

func (a *card) heavy() combat.Move {
	form := max(1, a.nextHeavy)
	name := []string{"重击第一型", "重击第二型", "重击第三型"}[form-1]
	return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
		a.nextHeavy = 1
		switch form {
		case 1:
			c.Hit(name, "water", c.Ratio("heavy"))
			c.GainEnergy(heavyOneEnergy)
		case 2:
			c.Hit(name, "water", c.Ratio("heavyTwo"))
			c.GainEnergy(heavyTwoEnergy)
		case 3:
			c.HitGroup(name, "water", c.Ratio("heavyThreeStart")/10, 10)
			c.HitGroup(name, "water", c.Ratio("heavyThreeMiddle")/6, 6)
			c.HitGroup(name, "water", c.Ratio("heavyThreeEnd")/4, 4)
			c.GainEnergy(heavyThreeEnergy)
			a.consume(c, 2, heavyMarkBreak)
		}
		c.Buff(combat.Enemy, "灵龙之息", "breakVulnerability", breakBonus, breakBuffMS)
	}}
}

func (a *card) consume(c combat.Context, minMarks int, extraBreak float64) {
	// 优先消耗较多的一种；同量优先水。第三型必须有两枚同色印记，Q 可消耗一枚。
	element := "water"
	if min(2, c.Marks("wood")) > min(2, c.Marks("water")) {
		element = "wood"
	}
	if c.Marks(element) < minMarks {
		return
	}
	count := c.ConsumeMarks(element, 2)
	public.Pursuit(c, count)
	// 消耗多印仍为一次引爆，将终结命中的强化破韧差额计入此次结算。
	c.OverloadWithBreak("印记超限", element, float64(count)*overloadPerMark, extraBreak)
}

func (a *card) OnEvent(_ combat.Context, e combat.Event) {
	// 派生窗口按紧随技能的下一次角色输入处理。瞬发奇波保留窗口，切人清空。
	if e.Kind == "switch" {
		a.nextHeavy = 1
	}
}
