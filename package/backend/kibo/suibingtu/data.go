package suibingtu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName       = "雪律"
	spearCount      = 7
	iceMarks        = 1
	breakEfficiency = .35
	durationMS      = 16000
	affinityBonus   = .07
)

var definition = combat.Definition{
	ID: "suibingtu", Name: "碎冰兔", Element: "ice",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"spearRatio": {.648, .778, .972, 1.166, 1.296},
	},
	SkillGroups: map[string]string{
		"spearRatio": "active",
	},
	Parameters: map[string]float64{
		"spearCount":      spearCount,
		"iceMarks":        iceMarks,
		"breakEfficiency": breakEfficiency,
		"durationMS":      durationMS,
		"affinityBonus":   affinityBonus,
		"entryBonus":      public.EntryTraitBonus,
		"entryBuffMS":     public.EntryTraitMS,
	},
}
