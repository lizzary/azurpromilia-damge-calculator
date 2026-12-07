package sirong

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const skillName = "绒心光线"

var definition = combat.Definition{
	ID: "sirong", Name: "丝绒", Element: "light", SecondaryElement: "fire",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"beamRatio": {17.592, 21.108, 26.388, 31.664, 35.180},
	},
	SkillGroups: map[string]string{"beamRatio": "active"},
}
