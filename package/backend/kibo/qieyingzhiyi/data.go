package qieyingzhiyi

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName       = "暗影爪袭"
	maxStacks       = 3
	woundDurationMS = 30000
)

var definition = combat.Definition{
	ID: "qieyingzhiyi", Name: "怯影之翼", Element: "dark", SecondaryElement: "wind",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"clawRatio": {5.016, 6.018, 7.524, 9.030, 10.032},
		"diveRatio": {5.016, 6.020, 7.524, 9.028, 10.032},
	},
	SkillGroups: map[string]string{"clawRatio": "active", "diveRatio": "active"},
	Parameters: map[string]float64{
		"maxStacks": maxStacks, "woundDurationMS": woundDurationMS,
		"woundTickRatio": .02, "woundTickIntervalMS": 1000,
	},
}
