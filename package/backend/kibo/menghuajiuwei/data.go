package menghuajiuwei

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName        = "绯霞炽炎"
	basePerStack     = .005
	extraPerStackCap = .045
	gatheredBonus    = .10
	buffMS           = 16000
	castStacks       = 1
	hitStacks        = 3
	threshold        = 9
)

var definition = combat.Definition{
	ID: "menghuajiuwei", Name: "梦华九尾", Element: "fire", SecondaryElement: "wind",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"flameRatio":         {1.809, 2.171, 2.714, 3.257, 3.618},
		"enhancedFlameRatio": {2.513, 3.015, 3.769, 4.523, 5.026},
	},
	SkillGroups: map[string]string{"flameRatio": "active", "enhancedFlameRatio": "active"},
	Parameters: map[string]float64{
		"basePerStack": basePerStack, "extraPerStackCap": extraPerStackCap, "buffMS": buffMS,
		"castStacks": castStacks, "hitStacks": hitStacks, "threshold": threshold, "gatheredBonus": gatheredBonus,
	},
}
