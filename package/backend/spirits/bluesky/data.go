package bluesky

import "azurpromilia/combat"

const (
	breakPerStack    = .10
	stackDurationMS  = 3000
	maxStacks        = 2
	attackPct        = .10
	attackDurationMS = 24000
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "bluesky", Name: "碧空之下", Role: "破坏", Levels: levels,
		Parameters: map[string]float64{
			"breakPerStack":    breakPerStack,
			"stackDurationMS":  stackDurationMS,
			"maxStacks":        maxStacks,
			"attackPct":        attackPct,
			"attackDurationMS": attackDurationMS,
		},
	},
}

// 国服灵子 10076，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 76, Defense: 18, HP: 443, BreakPower: 27},
	10:  {Attack: 127, Defense: 30, HP: 740, BreakPower: 42},
	20:  {Attack: 183, Defense: 43, HP: 1069, BreakPower: 58},
	30:  {Attack: 240, Defense: 56, HP: 1399, BreakPower: 73},
	40:  {Attack: 296, Defense: 69, HP: 1729, BreakPower: 88},
	50:  {Attack: 353, Defense: 82, HP: 2059, BreakPower: 104},
	60:  {Attack: 409, Defense: 95, HP: 2389, BreakPower: 119},
	70:  {Attack: 466, Defense: 109, HP: 2719, BreakPower: 134},
	80:  {Attack: 522, Defense: 122, HP: 3048, BreakPower: 149},
	90:  {Attack: 579, Defense: 135, HP: 3378, BreakPower: 165},
	100: {Attack: 635, Defense: 148, HP: 3708, BreakPower: 180},
}
