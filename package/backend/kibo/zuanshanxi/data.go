package zuanshanxi

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName       = "钻山猛击"
	baseDefense     = .036
	durationMS      = 16000
	tauntMS         = 8000
	damageReduction = .60
)

var definition = combat.Definition{
	ID: "zuanshanxi", Name: "钻山蜥", Element: "earth",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"hitRatio":        {2.613, 3.136, 3.920, 4.704, 5.227},
		"extraDefenseCap": {.24, .288, .36, .432, .48},
	},
	SkillGroups: map[string]string{"hitRatio": "active", "extraDefenseCap": "active"},
	Parameters: map[string]float64{
		"hits": 4, "baseDefense": baseDefense, "durationMS": durationMS, "tauntMS": tauntMS,
		"hpThreshold": .80, "damageReduction": damageReduction,
	},
}
