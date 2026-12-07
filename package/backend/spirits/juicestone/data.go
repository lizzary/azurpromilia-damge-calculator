package juicestone

import "azurpromilia/combat"

const (
	name            = "汁石就是力量"
	breakEfficiency = 0.12
	durationMS      = 10000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return card{} },
	Definition: combat.Definition{
		ID: "juicestone", Name: name, Role: "破坏", Levels: levels,
		Parameters: map[string]float64{
			"breakEfficiency": breakEfficiency,
			"durationMS":      durationMS,
		},
	},
}

// 国服灵子 10001，定弦 0 的可选等级面板。
var levels = map[int]combat.Stats{
	1:   {Attack: 57, Defense: 16, HP: 309, BreakPower: 20},
	10:  {Attack: 95, Defense: 27, HP: 517, BreakPower: 32},
	20:  {Attack: 138, Defense: 38, HP: 748, BreakPower: 43},
	30:  {Attack: 180, Defense: 50, HP: 978, BreakPower: 55},
	40:  {Attack: 222, Defense: 62, HP: 1209, BreakPower: 66},
	50:  {Attack: 265, Defense: 74, HP: 1439, BreakPower: 78},
	60:  {Attack: 307, Defense: 86, HP: 1670, BreakPower: 89},
	70:  {Attack: 350, Defense: 98, HP: 1900, BreakPower: 101},
	80:  {Attack: 392, Defense: 109, HP: 2131, BreakPower: 112},
	90:  {Attack: 435, Defense: 121, HP: 2361, BreakPower: 124},
	100: {Attack: 477, Defense: 133, HP: 2592, BreakPower: 135},
}
