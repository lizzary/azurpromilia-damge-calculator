package amaerdiya

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName = "辉光甘泉"
	baseBonus = .03
	buffMS    = 16000
	healRatio = .317
)

var definition = combat.Definition{
	ID: "amaerdiya", Name: "阿玛尔蒂亚", Element: "water", SecondaryElement: "light",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"extraDamageCap": {.20, .24, .30, .36, .40},
	},
	SkillGroups: map[string]string{"extraDamageCap": "active"},
	Parameters: map[string]float64{
		"baseDamageBonus": baseBonus, "buffMS": buffMS, "healRatio": healRatio,
	},
}
