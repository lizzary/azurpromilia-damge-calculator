package kukuerke

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName      = "与风共舞"
	attackPerStack = .012
	maxStacks      = 15
	durationMS     = 16000
)

var definition = combat.Definition{
	ID: "kukuerke", Name: "库库尔克", Element: "wind", SecondaryElement: "water",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"stormRatio": {13.636, 16.352, 20.44, 24.528, 27.244},
		"burstRatio": {3.404, 4.088, 5.108, 6.132, 6.812},
	},
	SkillGroups: map[string]string{
		"stormRatio": "active",
		"burstRatio": "active",
	},
	Parameters: map[string]float64{
		"attackPerStack": attackPerStack,
		"maxStacks":      maxStacks,
		"durationMS":     durationMS,
	},
}
