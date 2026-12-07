package demolitionking

import "azurpromilia/combat"

const (
	name       = "破坏大王"
	attackPct  = .15
	durationMS = 24000
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "demolitionking", Name: name, Role: "破坏", Levels: levels,
		Parameters: map[string]float64{
			"attackPct":  attackPct,
			"durationMS": durationMS,
		},
	},
}

// 国服灵子 10238，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 72, Defense: 18, HP: 408, BreakPower: 26},
	10:  {Attack: 120, Defense: 30, HP: 682, BreakPower: 40},
	20:  {Attack: 174, Defense: 44, HP: 986, BreakPower: 55},
	30:  {Attack: 228, Defense: 57, HP: 1291, BreakPower: 69},
	40:  {Attack: 282, Defense: 71, HP: 1595, BreakPower: 84},
	50:  {Attack: 335, Defense: 84, HP: 1899, BreakPower: 98},
	60:  {Attack: 389, Defense: 98, HP: 2203, BreakPower: 113},
	70:  {Attack: 443, Defense: 111, HP: 2507, BreakPower: 127},
	80:  {Attack: 497, Defense: 125, HP: 2812, BreakPower: 142},
	90:  {Attack: 550, Defense: 138, HP: 3116, BreakPower: 156},
	100: {Attack: 604, Defense: 152, HP: 3420, BreakPower: 171},
}
