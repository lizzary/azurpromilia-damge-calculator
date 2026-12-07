package juedouxi

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const skillName = "角斗重锤"
const brokenAttack = .15

var definition = combat.Definition{
	ID: "juedouxi", Name: "角斗蜥", Element: "earth",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"slamRatio": {19.953, 23.943, 29.928, 35.916, 39.906},
	},
	SkillGroups: map[string]string{"slamRatio": "active"},
	Parameters:  map[string]float64{"brokenAttackPct": brokenAttack},
}
