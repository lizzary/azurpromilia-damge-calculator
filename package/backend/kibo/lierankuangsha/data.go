package lierankuangsha

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName    = "潜行狂鲨"
	lowHeatMS    = 20000
	highHeatMS   = 40000
	lowCritRate  = .04
	highCritRate = .08
)

var definition = combat.Definition{
	ID: "lierankuangsha", Name: "猎燃狂鲨", Element: "water", SecondaryElement: "fire",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"swipeRatio":  {5.43, 6.516, 8.144, 9.772, 10.858},
		"impactRatio": {8.142, 9.774, 12.216, 14.658, 16.29},
	},
	SkillGroups: map[string]string{
		"swipeRatio":  "active",
		"impactRatio": "active",
	},
	Parameters: map[string]float64{
		"lowHeatMS":    lowHeatMS,
		"highHeatMS":   highHeatMS,
		"lowCritRate":  lowCritRate,
		"highCritRate": highCritRate,
	},
}
