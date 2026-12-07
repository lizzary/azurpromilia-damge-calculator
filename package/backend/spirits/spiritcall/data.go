package spiritcall

import "azurpromilia/combat"

const (
	healRatio  = .13
	attackPct  = .13
	durationMS = 24000
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "spiritcall", Name: "唤灵", Role: "赋予", Levels: levels,
		Parameters: map[string]float64{
			"healRatio":  healRatio,
			"attackPct":  attackPct,
			"durationMS": durationMS,
		},
	},
}

// 国服灵子 10032，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 76, Defense: 18, HP: 443, HPPct: 0.045},
	10:  {Attack: 127, Defense: 30, HP: 740, HPPct: 0.0705},
	20:  {Attack: 183, Defense: 43, HP: 1069, HPPct: 0.096},
	30:  {Attack: 240, Defense: 56, HP: 1399, HPPct: 0.1215},
	40:  {Attack: 296, Defense: 69, HP: 1729, HPPct: 0.147},
	50:  {Attack: 353, Defense: 82, HP: 2059, HPPct: 0.1725},
	60:  {Attack: 409, Defense: 95, HP: 2389, HPPct: 0.198},
	70:  {Attack: 466, Defense: 109, HP: 2719, HPPct: 0.2235},
	80:  {Attack: 522, Defense: 122, HP: 3048, HPPct: 0.249},
	90:  {Attack: 579, Defense: 135, HP: 3378, HPPct: 0.2745},
	100: {Attack: 635, Defense: 148, HP: 3708, HPPct: 0.3},
}
