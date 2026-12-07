package luoxingmao

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const skillName = "星光璀璨"

var definition = combat.Definition{
	ID: "luoxingmao", Name: "落星猫", Element: "light",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"bulletRatio":   {.407, .489, .611, .733, .814},
		"finisherRatio": {4.886, 5.864, 7.33, 8.796, 9.773},
	},
	SkillGroups: map[string]string{"bulletRatio": "active", "finisherRatio": "active"},
}
