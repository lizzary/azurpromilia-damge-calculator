package keruixia

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName = "丰收领域"
	baseBonus = .036
	fieldMS   = 7500
	tickMS    = 500
)

var definition = combat.Definition{
	ID: "keruixia", Name: "柯瑞夏", Element: "wood", SecondaryElement: "light",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"extraBonusCap": {.24, .288, .36, .432, .48},
		"tickHealRatio": {.038, .046, .057, .069, .077},
	},
	SkillGroups: map[string]string{"extraBonusCap": "active", "tickHealRatio": "active"},
	Parameters: map[string]float64{
		"baseBonus": baseBonus, "fieldMS": fieldMS, "tickMS": tickMS,
	},
}
