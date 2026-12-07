package tuotuolong

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName       = "震地回响"
	baseAttackBonus = 0.018
	durationMS      = 8000
	lightMarks      = 1
)

var definition = combat.Definition{
	ID:      "tuotuolong",
	Name:    "驮驮龙",
	Element: "light",
	Levels:  public.Levels(),
	Skills: map[string][]float64{
		"extraAttackCap": {0.12, 0.144, 0.18, 0.216, 0.24},
	},
	SkillGroups: map[string]string{"extraAttackCap": "active"},
	Parameters: map[string]float64{
		"baseAttackBonus": baseAttackBonus,
		"durationMS":      durationMS,
		"lightMarks":      lightMarks,
	},
}
