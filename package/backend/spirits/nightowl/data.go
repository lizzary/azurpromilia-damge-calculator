package nightowl

import "azurpromilia/combat"

const (
	name         = "夜栖鸮语"
	maxStacks    = 5
	critPerStack = .03
	durationMS   = 24000
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "nightowl", Name: name, Role: "增幅", Levels: levels,
		Parameters: map[string]float64{
			"maxStacks":    maxStacks,
			"critPerStack": critPerStack,
			"durationMS":   durationMS,
		},
	},
}

// 国服灵子 10241，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 72, Defense: 18, HP: 408, AttackPct: 0.0342},
	10:  {Attack: 120, Defense: 30, HP: 682, AttackPct: 0.0536},
	20:  {Attack: 174, Defense: 44, HP: 986, AttackPct: 0.073},
	30:  {Attack: 228, Defense: 57, HP: 1291, AttackPct: 0.0923},
	40:  {Attack: 282, Defense: 71, HP: 1595, AttackPct: 0.1117},
	50:  {Attack: 335, Defense: 84, HP: 1899, AttackPct: 0.1311},
	60:  {Attack: 389, Defense: 98, HP: 2203, AttackPct: 0.1505},
	70:  {Attack: 443, Defense: 111, HP: 2507, AttackPct: 0.1699},
	80:  {Attack: 497, Defense: 125, HP: 2812, AttackPct: 0.1892},
	90:  {Attack: 550, Defense: 138, HP: 3116, AttackPct: 0.2086},
	100: {Attack: 604, Defense: 152, HP: 3420, AttackPct: 0.228},
}
