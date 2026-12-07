package faridah

import (
	"fmt"

	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

type card struct {
	nextLight, pursuit, pursuitUntil int
	wingStacks                       int
}

func (f *card) resetChain() { f.nextLight, f.pursuit, f.pursuitUntil = 1, 0, 0 }

func (f *card) OnEvent(_ combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		f.resetChain()
	}
}

func (f *card) openPursuit(c combat.Context) {
	f.pursuit = 1
	f.pursuitUntil = c.Now() + pursuitWindowMS
}

func (f *card) Plan(c combat.Context, action combat.Action, _ int) combat.Move {
	switch action {
	case combat.Light:
		if f.pursuit > 0 && c.Now() < f.pursuitUntil {
			return f.followUp()
		}
		stage := max(f.nextLight, 1)
		name := fmt.Sprintf("疾风投羽·第%d段", stage)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit(name, "wind", c.Ratio("light")*lightRatios[stage-1]/lightTotal)
			c.GainEnergy(lightEnergy[stage-1])
			// 输入没有按键时机。默认抓住追击窗口，打完整套后衔接下一普攻段。
			f.nextLight = stage%len(lightRatios) + 1
			f.openPursuit(c)
		}}
	case combat.Heavy:
		return combat.Move{Name: "疾风投羽·重击", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			f.resetChain()
			c.Hit("疾风投羽·重击", "wind", c.Ratio("heavy"))
			c.GainEnergy(heavyEnergy)
		}}
	case combat.Skill:
		return combat.Move{Name: "斩彻裂空", CooldownMS: skillCooldownMS, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			f.resetChain()
			c.Hit("斩彻裂空", "wind", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			c.AddMarks("wind", skillMarks)
			// 木桩不进入架势破坏；记录待触发的烙印，伤害公式不读取该条件加成。
			c.Buff(combat.Enemy, "烙印", "brokenVulnerability", brandBonus, combat.Permanent)
			f.openPursuit(c)
		}}
	case combat.Ultimate:
		return combat.Move{Name: "风暴再临", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			f.resetChain()
			c.Hit("风暴再临", "wind", c.Ratio("ultimate"))
			if f.consume(c, ultimateMarks) {
				c.Buff(c.Owner(), "风暴再临", "breakEfficiency", c.Ratio("breakEfficiency"), exposedMS)
			}
		}}
	case combat.Enter:
		return combat.Move{Name: "追猎之翼", CooldownMS: enterCooldownMS, Apply: func(c combat.Context) {
			f.wing(c)
			c.Hit("追猎之翼", "wind", c.Ratio("enter"))
			c.GainEnergy(enterEnergy)
			f.openPursuit(c)
		}}
	}
	return combat.Move{}
}

func (f *card) followUp() combat.Move {
	stage := f.pursuit
	name := fmt.Sprintf("疾风投羽·追击%d", stage)
	key := fmt.Sprintf("pursuit%d", stage)
	return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
		f.wing(c)
		c.Hit(name, "wind", c.Ratio(key))
		c.GainEnergy(pursuitEnergy[stage-1])
		if stage >= 2 {
			f.consume(c, 1)
		}
		if stage == 3 {
			f.pursuit = 0
		} else {
			f.pursuit++
			f.pursuitUntil = c.Now() + pursuitWindowMS
		}
	}}
}

func (f *card) wing(c combat.Context) {
	if !c.HasBuff(c.Active(), "扬翼") {
		f.wingStacks = 0
	}
	f.wingStacks = min(maxStacks, f.wingStacks+1)
	c.Buff(c.Active(), "扬翼", "critDamage", wingCrit*float64(f.wingStacks), wingMS)
}

func (f *card) consume(c combat.Context, required int) bool {
	// 必须有完整的一组同属性印记。风雷均足够时按文案顺序优先风。
	for _, el := range []string{"wind", "thunder"} {
		if c.Marks(el) < required {
			continue
		}
		c.ConsumeMarks(el, required)
		c.Overload("印记超限", el, overloadPerMark*float64(required))
		public.Pursuit(c, required)
		return true
	}
	return false
}
