package liuguangjinmiexingmiao

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName        = "流光烬灭"
	defenseReduction = .016
	maxStacks        = 10
	durationMS       = 16000
)

// 国服公测五档，BWIKI 的单档展示与其中的三级相符。
var definition = combat.Definition{
	ID: "liuguangjinmiexingmiao", Name: "流光烬灭星喵", Element: "dark", SecondaryElement: "fire",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"bulletRatio":   {.446, .535, .669, .803, .892},
		"finisherRatio": {1.416, 1.70, 2.125, 2.55, 2.833},
	},
	SkillGroups: map[string]string{"bulletRatio": "active", "finisherRatio": "active"},
	Parameters:  map[string]float64{"defenseReduction": defenseReduction, "maxStacks": maxStacks, "durationMS": durationMS},
}
