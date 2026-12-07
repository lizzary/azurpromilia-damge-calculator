package mokongqiu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName    = "摩空速运"
	baseStrength = .045
	durationMS   = 16000
	windBonus    = .43
	windMS       = 8000
)

var definition = combat.Definition{
	ID: "mokongqiu", Name: "摩空球", Element: "wind",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"healRatio":        {.376, .451, .564, .676, .752},
		"extraStrengthCap": {.30, .36, .45, .54, .60},
	},
	SkillGroups: map[string]string{"healRatio": "active", "extraStrengthCap": "active"},
	Parameters:  map[string]float64{"baseStrength": baseStrength, "durationMS": durationMS, "windBonus": windBonus, "windMS": windMS},
}
