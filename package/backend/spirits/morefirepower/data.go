package morefirepower

import "azurpromilia/combat"

const (
	name            = "加大火力"
	breakEfficiency = .06
	durationMS      = 16000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "morefirepower", Name: name, Levels: levels,
		Parameters: map[string]float64{
			"breakEfficiency": breakEfficiency,
			"durationMS":      durationMS,
		},
	},
}

// 国服灵子 10224，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 53, Defense: 13, HP: 301, BreakPower: 19},
	10:  {Attack: 89, Defense: 22, HP: 503, BreakPower: 30},
	20:  {Attack: 128, Defense: 32, HP: 727, BreakPower: 40},
	30:  {Attack: 168, Defense: 42, HP: 951, BreakPower: 51},
	40:  {Attack: 208, Defense: 52, HP: 1175, BreakPower: 62},
	50:  {Attack: 247, Defense: 62, HP: 1399, BreakPower: 72},
	60:  {Attack: 287, Defense: 72, HP: 1623, BreakPower: 83},
	70:  {Attack: 326, Defense: 82, HP: 1848, BreakPower: 94},
	80:  {Attack: 366, Defense: 92, HP: 2072, BreakPower: 105},
	90:  {Attack: 405, Defense: 102, HP: 2296, BreakPower: 115},
	100: {Attack: 445, Defense: 112, HP: 2520, BreakPower: 126},
}
