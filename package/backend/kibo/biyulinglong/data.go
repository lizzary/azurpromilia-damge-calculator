package biyulinglong

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName       = "碧灵激流"
	breakEfficiency = .70
	hpThreshold     = .80
	durationMS      = 16000
)

var definition = combat.Definition{
	ID: "biyulinglong", Name: "碧羽灵龙", Element: "water", SecondaryElement: "wood",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"torrentRatio": {17.57, 21.087, 26.361, 31.628, 35.14},
	},
	SkillGroups: map[string]string{
		"torrentRatio": "active",
	},
	Parameters: map[string]float64{
		"breakEfficiency": breakEfficiency,
		"hpThreshold":     hpThreshold,
		"durationMS":      durationMS,
	},
}
