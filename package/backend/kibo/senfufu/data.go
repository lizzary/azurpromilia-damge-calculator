package senfufu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName    = "荆棘领域"
	woodMarkCost = 1
	critDamage   = .16
	durationMS   = 16000
	seedCount    = 15
)

var definition = combat.Definition{
	ID: "senfufu", Name: "森浮浮", Element: "wood",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"seedRatio":  {.219, .263, .329, .394, .438},
		"thornRatio": {.493, .591, .739, .887, .986},
	},
	SkillGroups: map[string]string{
		"seedRatio":  "active",
		"thornRatio": "active",
	},
	Parameters: map[string]float64{
		"woodMarkCost": woodMarkCost,
		"critDamage":   critDamage,
		"durationMS":   durationMS,
		"seedCount":    seedCount,
		"entryBonus":   public.EntryTraitBonus,
		"entryBuffMS":  public.EntryTraitMS,
	},
}
