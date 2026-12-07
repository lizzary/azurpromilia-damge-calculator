package liaoyanchilong

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName            = "龙炎降世"
	critDamage           = .16
	durationMS           = 16000
	dragonFlamePerCharge = .18
	dragonFlameCharges   = 3
)

var definition = combat.Definition{
	ID: "liaoyanchilong", Name: "燎焰炽龙", Element: "fire",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"impactRatio":    {4.073, 4.885, 6.108, 7.331, 8.143},
		"breathRatio":    {5.433, 6.517, 8.142, 9.777, 10.861},
		"explosionRatio": {4.073, 4.886, 6.107, 7.331, 8.144},
	},
	SkillGroups: map[string]string{
		"impactRatio":    "active",
		"breathRatio":    "active",
		"explosionRatio": "active",
	},
	Parameters: map[string]float64{
		"critDamage":           critDamage,
		"durationMS":           durationMS,
		"dragonFlamePerCharge": dragonFlamePerCharge,
		"dragonFlameCharges":   dragonFlameCharges,
	},
}
