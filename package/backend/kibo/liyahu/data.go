package liyahu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName        = "冰牙横扫"
	critRate         = .04
	durationMS       = 16000
	brokenCritDamage = .32
)

var definition = combat.Definition{
	ID: "liyahu", Name: "利牙虎", Element: "ice",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"sweepRatio": {11.338, 13.602, 16.998, 20.4, 22.668},
	},
	SkillGroups: map[string]string{
		"sweepRatio": "active",
	},
	Parameters: map[string]float64{
		"critRate":         critRate,
		"durationMS":       durationMS,
		"brokenCritDamage": brokenCritDamage,
	},
}
