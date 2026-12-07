package starseed

import "azurpromilia/combat"

const (
	name       = "星之种"
	fireDamage = .07
	durationMS = 8000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "starseed", Name: name, Levels: levels,
		Parameters: map[string]float64{
			"fireDamage": fireDamage,
			"durationMS": durationMS,
		},
	},
}

// 国服灵子 10198，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 53, Defense: 13, HP: 301, CritRate: 0.0263},
	10:  {Attack: 89, Defense: 22, HP: 503, CritRate: 0.0411},
	20:  {Attack: 128, Defense: 32, HP: 727, CritRate: 0.056},
	30:  {Attack: 168, Defense: 42, HP: 951, CritRate: 0.0709},
	40:  {Attack: 208, Defense: 52, HP: 1175, CritRate: 0.0858},
	50:  {Attack: 247, Defense: 62, HP: 1399, CritRate: 0.1006},
	60:  {Attack: 287, Defense: 72, HP: 1623, CritRate: 0.1155},
	70:  {Attack: 326, Defense: 82, HP: 1848, CritRate: 0.1304},
	80:  {Attack: 366, Defense: 92, HP: 2072, CritRate: 0.1453},
	90:  {Attack: 405, Defense: 102, HP: 2296, CritRate: 0.1601},
	100: {Attack: 445, Defense: 112, HP: 2520, CritRate: 0.175},
}
