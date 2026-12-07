package jingjingying

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName   = "晶萤之舞"
	shieldRatio = .05
	shieldMS    = 10000
	tickMS      = 1000
	ticks       = 4
	traitHeal   = .27
)

var definition = combat.Definition{
	ID: "jingjingying", Name: "晶晶萤", Element: "light",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"tickHealRatio":  {.019, .023, .029, .035, .039},
		"finalHealRatio": {.033, .04, .05, .06, .066},
	},
	SkillGroups: map[string]string{"tickHealRatio": "active", "finalHealRatio": "active"},
	Parameters:  map[string]float64{"shieldRatio": shieldRatio, "shieldMS": shieldMS, "tickMS": tickMS, "ticks": ticks, "traitHeal": traitHeal, "lightMarks": 1},
}
