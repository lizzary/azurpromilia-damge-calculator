package symphoria

import (
	"fmt"

	"azurpromilia/combat"
)

type card struct {
	whispers, blooms int
	lumiActive       bool
	lumiGeneration   int
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "switch" && c.Active() != c.Owner() {
		s.lumiActive = false
		s.lumiGeneration++
		return
	}
	if e.Kind != "start" || c.Active() != c.Owner() || s.lumiActive {
		return
	}
	// 露米只跟随场上的主人；精确间隔缺失，连续站场每秒一轮，切回重新计时。
	s.lumiActive = true
	s.scheduleLumi(c, s.lumiGeneration)
}

func (s *card) scheduleLumi(c combat.Context, generation int) {
	c.After(int(combat.Value(lumiIntervalMS, 1000)), func(c combat.Context) {
		if s.lumiGeneration != generation {
			return
		}
		c.HitAs(combat.Light, "露米·自动攻击", "wind", c.Ratio("lumiLight"))
		s.scheduleLumi(c, generation)
	})
}

func (s *card) Plan(_ combat.Context, action combat.Action, step int) combat.Move {
	m := combat.Move{DurationMS: combat.Missing}
	switch action {
	case combat.Light:
		stage := (step - 1) % len(lightPercent)
		m.Name = fmt.Sprintf("疾风之箭·第%d段", stage+1)
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "wind", c.Ratio("light")*lightPercent[stage]/111)
			c.GainEnergy(lightEnergy[stage])
			if c.HasBuff(c.Owner(), "风息") {
				return
			}
			s.whispers += lightHits[stage]
			if s.whispers >= whispersRequired {
				s.whispers, s.blooms = 0, 0
				c.AddMarks("wind", 1)
				c.Buff(c.Owner(), "风息", "overloadDamage", breathBonus, breathMS)
			}
			c.Record("state", "风语", float64(s.whispers))
		}
	case combat.Heavy:
		m.Name = "疾风之箭·重击"
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "wind", c.Ratio("heavy"))
			c.Hit("露米·重击", "wind", c.Ratio("lumiHeavy"))
			c.GainEnergy(heavyEnergy)
			if c.HasBuff(c.Owner(), "风息") {
				// 每次重击两支箭全中，按第四次命中触发绽放。
				s.blooms += 2
				if s.blooms >= bloomsRequired {
					s.blooms -= bloomsRequired
					c.Hit("绽放", "wood", c.Ratio("bloom"))
					c.GainEnergy(.6299)
					if !consume(c, "wind", 1) {
						consume(c, "wood", 1)
					}
				}
				c.Record("state", "绽放层数", float64(s.blooms))
			}
		}
	case combat.Skill:
		m.Name, m.CooldownMS = "穿流之舞", skillCooldownMS
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "wood", c.Ratio("skill"))
			consume(c, "wood", 1)
			c.Hit(m.Name+"·风", "wind", c.Ratio("skillWind"))
			c.Hit("露米·穿流之舞", "wind", c.Ratio("lumiSkill"))
			c.GainEnergy(skillEnergy)
		}
	case combat.Ultimate:
		m.Name = "烈风回旋曲"
		m.Apply = func(c combat.Context) {
			c.Hit(m.Name, "wind", c.Ratio("ultimate"))
			consume(c, "wind", 2)
			consume(c, "wood", 2)
		}
	case combat.Enter:
		m.Name, m.CooldownMS = "余音之痕", enterCooldownMS
		m.Apply = func(c combat.Context) {
			// 单目标采用一支箭及落地范围各命中一次。
			c.Hit(m.Name, "wind", c.Ratio("enter")+c.Ratio("ground"))
			c.GainEnergy(enterEnergy)
			c.AddMarks("wood", 1)
		}
	}
	return m
}

func consume(c combat.Context, el string, limit int) bool {
	n := c.ConsumeMarks(el, limit)
	if n > 0 {
		c.Overload("印记超限", el, overloadPerMark*float64(n))
	}
	return n > 0
}
