package leiguanmao

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const skillName = "雷冠之力"

var definition = combat.Definition{
	ID: "leiguanmao", Name: "雷冠牦", Element: "thunder", SecondaryElement: "earth",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"stompRatio": {7.980, 9.576, 11.973, 14.367, 15.963},
		"orbRatio":   {3.991, 4.789, 5.986, 7.183, 7.981},
	},
	SkillGroups: map[string]string{"stompRatio": "active", "orbRatio": "active"},
}
