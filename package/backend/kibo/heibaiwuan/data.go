package heibaiwuan

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName      = "摄灵领域"
	baseCritDamage = .048
	teamCritRate   = .095
	durationMS     = 16000
	darkMarks      = 1
)

var definition = combat.Definition{
	ID: "heibaiwuan", Name: "黑白无安", Element: "dark",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"fieldRatio":             {.91, 1.09, 1.36, 1.635, 1.815},
		"extraCritDamageCap":     {.32, .384, .48, .576, .64},
		"extraPerTenPctCritRate": {.039, .048, .062, .075, .085},
	},
	SkillGroups: map[string]string{
		"fieldRatio":             "active",
		"extraCritDamageCap":     "active",
		"extraPerTenPctCritRate": "active",
	},
	Parameters: map[string]float64{
		"baseCritDamage": baseCritDamage,
		"teamCritRate":   teamCritRate,
		"durationMS":     durationMS,
		"darkMarks":      darkMarks,
	},
}
