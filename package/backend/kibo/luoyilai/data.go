package luoyilai

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName             = "光耀连袭"
	vulnerabilityPerStack = .043
	maxStacks             = 10
	durationMS            = 5000
)

var definition = combat.Definition{
	ID: "luoyilai", Name: "洛伊莱", Element: "light",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"beamRatio": {4.104, 4.948, 6.196, 7.404, 8.248},
	},
	SkillGroups: map[string]string{"beamRatio": "active"},
	Parameters: map[string]float64{
		"lightVulnerabilityPerStack": vulnerabilityPerStack, "maxStacks": maxStacks, "durationMS": durationMS,
	},
}
