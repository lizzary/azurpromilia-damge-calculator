package dulutraining

import "azurpromilia/combat"

const (
	name       = "嘟噜的自我修养"
	energy     = 1.6
	cooldownMS = 6000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "dulutraining", Name: name, Levels: levels,
		Parameters: map[string]float64{
			"energy":     energy,
			"cooldownMS": cooldownMS,
		},
	},
}

// 国服灵子 10223，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 51, Defense: 13, HP: 314, HPPct: 0.0315},
	10:  {Attack: 86, Defense: 22, HP: 524, HPPct: 0.0494},
	20:  {Attack: 124, Defense: 32, HP: 758, HPPct: 0.0672},
	30:  {Attack: 162, Defense: 42, HP: 992, HPPct: 0.0851},
	40:  {Attack: 201, Defense: 52, HP: 1225, HPPct: 0.1029},
	50:  {Attack: 239, Defense: 62, HP: 1459, HPPct: 0.1208},
	60:  {Attack: 277, Defense: 72, HP: 1693, HPPct: 0.1386},
	70:  {Attack: 315, Defense: 82, HP: 1927, HPPct: 0.1565},
	80:  {Attack: 354, Defense: 92, HP: 2160, HPPct: 0.1743},
	90:  {Attack: 392, Defense: 102, HP: 2394, HPPct: 0.1922},
	100: {Attack: 430, Defense: 112, HP: 2628, HPPct: 0.21},
}
