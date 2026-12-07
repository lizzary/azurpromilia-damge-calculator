package fengyishijiu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName        = "疾风圣羽"
	critBonus        = .08
	critMS           = 16000
	windBonus        = .43
	windMS           = 8000
	penetrationBonus = .18
	penetrationMS    = 16000
)

var definition = combat.Definition{
	ID: "fengyishijiu", Name: "风翼狮鹫", Element: "wind", SecondaryElement: "light",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"featherRatio": {3.778, 4.534, 5.667, 6.801, 7.556},
		"burstRatio":   {.840, 1.008, 1.259, 1.511, 1.679},
	},
	SkillGroups: map[string]string{"featherRatio": "active", "burstRatio": "active"},
	Parameters: map[string]float64{
		"critRate": critBonus, "critMS": critMS, "windDamage": windBonus, "windMS": windMS,
		"penetrationPct": penetrationBonus, "penetrationMS": penetrationMS,
	},
}
