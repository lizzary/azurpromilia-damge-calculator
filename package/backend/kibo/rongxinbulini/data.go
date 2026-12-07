package rongxinbulini

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName  = "绒心炸弹"
	lightMarks = 2
)

var definition = combat.Definition{
	ID: "rongxinbulini", Name: "绒心布里尼", Element: "light", SecondaryElement: "fire",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"smallBombRatio": {0.333, 0.333, 0.333, 0.333, 0.333},
		"bigBombRatio":   {2, 2, 2, 2, 2},
	},
	SkillGroups: map[string]string{
		"smallBombRatio": "active",
		"bigBombRatio":   "active",
	},
	Parameters: map[string]float64{
		"lightMarks":             lightMarks,
		"sweetheartAttackPerHit": .008, "sweetheartMaxStacks": 20, "sweetheartDurationMS": 16000,
	},
}
