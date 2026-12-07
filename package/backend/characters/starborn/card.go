package starborn

import (
	"fmt"

	"azurpromilia/combat"
)

type card struct {
	lastMark  string
	nextLight int
	charged   bool
	thrustKey string
}

func (s *card) resetChain() {
	s.nextLight, s.charged, s.thrustKey = 1, false, ""
}

func (s *card) OnEvent(_ combat.Context, e combat.Event) {
	switch e.Kind {
	case "switch":
		s.resetChain()
	case "markAdded":
		s.lastMark = e.Element
	}
}

func (s *card) copyMark(c combat.Context) {
	if s.lastMark == "" {
		return
	}
	if c.Marks(s.lastMark) < 5 {
		c.AddMarks(s.lastMark, 1)
		return
	}
	// 原文随机选择其他属性。为保证复算一致，使用固定元素顺序选择未满的一种。
	for _, el := range markElements {
		if c.Marks(el) < 5 {
			c.AddMarks(el, 1)
			return
		}
	}
}

func glow(c combat.Context) {
	c.Buff(combat.Team, "辉映", "penetrationPct", glowPenetration, buffMS)
}

func (s *card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	switch action {
	case combat.Light:
		if key := s.thrustKey; key != "" {
			return combat.Move{Name: "跃动之星·突刺", DurationMS: combat.Missing, Apply: func(c combat.Context) {
				c.Hit("跃动之星·突刺", "none", c.Ratio(key))
				c.GainEnergy(combat.Value(thrustEnergy, 0))
				s.thrustKey, s.nextLight, s.charged = "", 3, false
			}}
		}
		stage := max(1, s.nextLight)
		name := fmt.Sprintf("跃动之星·第%d段", stage)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit(name, "none", c.Ratio("light")*lightRatios[stage-1]/202)
			c.GainEnergy(lightEnergy[stage-1])
			s.charged = stage >= 4
			s.nextLight = stage%len(lightRatios) + 1
		}}
	case combat.Heavy:
		charged := s.charged
		name, key, energy := "跃动之星·重击", "heavy", heavyEnergy
		if charged {
			name, key, energy = "跃动之星·派生重击", "charged", chargedEnergy
		}
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			s.resetChain()
			c.Hit(name, "none", c.Ratio(key))
			c.GainEnergy(energy)
			if charged {
				glow(c)
				s.thrustKey = "thrust"
			}
		}}
	case combat.Skill:
		return combat.Move{Name: "明耀之光", DurationMS: combat.Missing, CooldownMS: skillCooldownMS, Apply: func(c combat.Context) {
			s.resetChain()
			c.Hit("明耀之光", "none", c.Ratio("skill"))
			c.GainEnergy(skillEnergy)
			glow(c)
			c.Buff(combat.Enemy, "星之鸣响", "allElementVulnerability", skillVulnerability, buffMS)
			s.copyMark(c)
			s.thrustKey = "skillThrust"
		}}
	case combat.Ultimate:
		return combat.Move{Name: "终将归于星海", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			s.resetChain()
			c.Hit("终将归于星海", "none", c.Ratio("ultimate"))
			s.copyMark(c)
		}}
	case combat.Exit:
		return combat.Move{Name: "星辉之环", CooldownMS: exitCooldownMS, Apply: func(c combat.Context) {
			s.copyMark(c)
			c.Buff(combat.Team, "星辉之环", "attackPct", c.Ratio("exit"), buffMS)
		}}
	}
	return combat.Move{}
}
