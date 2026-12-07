package tiezongbazhu

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName   = "霸主奔袭"
	thunderBase = .03
	durationMS  = 16000
)

var definition = combat.Definition{
	ID: "tiezongbazhu", Name: "铁鬃霸主", Element: "thunder", SecondaryElement: "earth",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"extraThunderCap": {.20, .24, .30, .36, .40},
		// 雷电与冲刺各使用一次该档倍率。
		"attackRatioPerPart": {2.320, 2.783, 3.479, 4.175, 4.639},
	},
	SkillGroups: map[string]string{"extraThunderCap": "active", "attackRatioPerPart": "active"},
	Parameters:  map[string]float64{"thunderBase": thunderBase, "durationMS": durationMS},
}
