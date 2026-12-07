package lanxiangzi

import (
	"fmt"

	"azurpromilia/combat"
)

const courage = "鼓起勇气"

var Character = combat.Character{Definition: definition, New: func(combat.Build) combat.Card { return &card{} }}

type card struct {
	form, end, shocks, stacks int
}

func (l *card) Plan(c combat.Context, action combat.Action, step int) combat.Move {
	m := combat.Move{DurationMS: combat.Missing}
	switch action {
	case combat.Light:
		stage := (step - 1) % len(lightPercent)
		m.Name = fmt.Sprintf("湮魂·第%d段", stage+1)
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "ice", c.Ratio("light")*lightPercent[stage]/lightTotalPercent)
			c.GainEnergy(lightEnergy[stage])
			if stage == 3 && c.Now() < l.end {
				l.upgrade(c, 1)
			}
		}
	case combat.Heavy:
		m.Name = "湮魂·重击"
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "ice", c.Ratio("heavy"))
			c.GainEnergy(heavyEnergy)
		}
	case combat.Skill:
		m.Name = "幽寒柩"
		m.CooldownMS = skillCD
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "ice", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			c.AddMarks("ice", 1)
			if c.Now() >= l.end {
				l.summon(c, 1)
			} else {
				l.upgrade(c, 1)
			}
		}
	case combat.Ultimate:
		m.Name = "深窟幽兰"
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "dark", c.Ratio("ultimate"))
			if c.Now() >= l.end {
				// 空场按从零提升两级召唤第二型，已有木棺时只升级且不重置18秒计时。
				c.Hit("深窟幽兰·召棺", "ice", c.Ratio("summon"))
				c.GainEnergy(summonEnergy)
				l.summon(c, 2)
			} else {
				l.upgrade(c, 2)
			}
			c.AddMarks("dark", 2)
			c.Buff(combat.Team, m.Name, "damage", c.Ratio("partyDamage"), buffMS)
		}
	case combat.Exit:
		m.Name = "护影箓"
		m.CooldownMS = exitCD
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "ice", c.Ratio("exit"))
			c.GainEnergy(exitEnergy)
			c.AddMarks("ice", 1)
			c.Buff(combat.Enemy, "护影箓·冰冻", "frozen", 1, freezeMS)
			if c.Now() < l.end {
				l.upgrade(c, 1)
			}
		}
	}
	return m
}

func (l *card) summon(c combat.Context, form int) {
	l.form, l.end, l.shocks = form, c.Now()+coffinMS, 0
	l.grantCourage(c)
	for delay := tickMS; delay <= coffinMS; delay += tickMS {
		c.After(delay, l.tick)
	}
}

func (l *card) upgrade(c combat.Context, levels int) {
	if l.form >= 3 {
		return
	}
	l.form = min(3, l.form+levels)
	l.grantCourage(c)
}

func (l *card) grantCourage(c combat.Context) {
	c.Record("resource", "幽寒柩·木棺型态", float64(l.form))
	if !c.HasBuff(combat.Team, courage) {
		l.stacks = 0
	}
	l.stacks = min(maxStacks, l.stacks+1)
	perStack := min(courageCap, courageBase+float64(int(c.BaseStat(c.Owner(), "strength"))/strengthStep)*courageStep)
	c.Buff(combat.Team, courage, "allElementDamage", float64(l.stacks)*perStack, buffMS)
}

func (l *card) tick(c combat.Context) {
	switch l.form {
	case 1:
		c.Hit("幽寒柩·初始型", "dark", c.Ratio("coffin1"))
		c.GainEnergy(firstTickEnergy)
	case 2:
		c.Hit("幽寒柩·第二型", "dark", c.Ratio("coffin2"))
		c.GainEnergy(secondTickEnergy)
	case 3:
		c.Hit("幽寒柩·第三型", "dark", c.Ratio("coffin3"))
		c.Hit("幽寒柩·冲击", "ice", c.Ratio("shock"))
		c.GainEnergy(thirdTickEnergy)
		l.shocks++
		if l.shocks%2 == 0 {
			c.AddMarks("ice", 1)
		}
	}
}
