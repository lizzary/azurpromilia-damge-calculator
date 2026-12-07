package sanjiaoxi

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const skillName = "砸地锤击"
const brokenAttack = .15

var definition = combat.Definition{
	ID: "sanjiaoxi", Name: "三角蜥", Element: "earth",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"slamRatio": {16.287, 19.545, 24.432, 29.319, 32.577},
	},
	SkillGroups: map[string]string{"slamRatio": "active"},
	Parameters:  map[string]float64{"brokenAttackPct": brokenAttack},
}
