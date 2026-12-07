package sencailingdie

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	strengthBase       = .045
	strengthDurationMS = 16000
	attackPerStack     = .034
	maxPollenStacks    = 6
	pollenDurationMS   = 30000
)

var Kibo = combat.Accessory{
	SourceStages: public.SourceStages(),
	New:          func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "sencailingdie", Name: "森彩灵蝶", Element: "wind", SecondaryElement: "light",
		Levels: public.Levels(),
		Skills: map[string][]float64{
			"strengthBonusCap": {0.30, 0.36, 0.45, 0.54, 0.60},
		},
		SkillGroups: map[string]string{"strengthBonusCap": "active"},
		Parameters: map[string]float64{
			"strengthBase": strengthBase, "strengthDurationMS": strengthDurationMS,
			"attackPerStack": attackPerStack, "maxPollenStacks": maxPollenStacks, "pollenDurationMS": pollenDurationMS,
		},
	},
}
