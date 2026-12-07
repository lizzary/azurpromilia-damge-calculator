package yanzongbazhu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName          = "烈焰滚滚"
	debuffName         = "架势被破坏效率提高·大"
	breakVulnerability = .70
	durationMS         = 16000
)

var definition = combat.Definition{
	ID: "yanzongbazhu", Name: "炎鬃霸主", Element: "fire", SecondaryElement: "earth",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"rollRatioPerTick": {2.746, 3.295, 4.118, 4.942, 5.491},
		"slamRatio":        {8.236, 9.884, 12.356, 14.828, 18.476},
	},
	SkillGroups: map[string]string{"rollRatioPerTick": "active", "slamRatio": "active"},
	Parameters: map[string]float64{
		"breakVulnerability": breakVulnerability, "durationMS": durationMS, "rollIntervalMS": 200,
	},
}
