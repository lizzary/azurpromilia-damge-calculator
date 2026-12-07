package xingyunyiou

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName               = "星云连射"
	baseAttack              = .036
	attackDurationMS        = 16000
	darkDamage              = .34
	darkDamageDurationMS    = 10000
	vulnerabilityPerStack   = .008
	maxStacks               = 10
	vortexHits              = 9
	vulnerabilityDurationMS = 12000
	chaosChance             = .20
)

var definition = combat.Definition{
	ID: "xingyunyiou", Name: "星云伊欧", Element: "dark", SecondaryElement: "thunder",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"extraAttackCap": {0.24, 0.288, 0.36, 0.432, 0.48},
	},
	SkillGroups: map[string]string{
		"extraAttackCap": "active",
	},
	Parameters: map[string]float64{
		"baseAttack":              baseAttack,
		"attackDurationMS":        attackDurationMS,
		"darkDamage":              darkDamage,
		"darkDamageDurationMS":    darkDamageDurationMS,
		"vulnerabilityPerStack":   vulnerabilityPerStack,
		"maxStacks":               maxStacks,
		"vortexHits":              vortexHits,
		"vulnerabilityDurationMS": vulnerabilityDurationMS,
		"chaosChance":             chaosChance,
	},
}
