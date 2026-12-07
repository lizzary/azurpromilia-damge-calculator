package dianjutang

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName           = "雷暴旋风"
	attackBonus         = .06
	attackDurationMS    = 16000
	thunderBonus        = .14
	overloadCritPerMark = .024
	maxChargeStacks     = 3
	chargeDurationMS    = 20000
	marksConsumed       = 1
)

var definition = combat.Definition{
	ID: "dianjutang", Name: "电锯螳", Element: "thunder", SecondaryElement: "light",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"slashRatio": {18.301, 21.961, 27.451, 32.945, 36.605},
	},
	SkillGroups: map[string]string{"slashRatio": "active"},
	Parameters: map[string]float64{
		"attackPct": attackBonus, "attackDurationMS": attackDurationMS, "thunderDamage": thunderBonus,
		"overloadCritPerMark": overloadCritPerMark, "maxChargeStacks": maxChargeStacks, "chargeDurationMS": chargeDurationMS, "marksConsumed": marksConsumed,
	},
}
