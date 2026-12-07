package onslaughtduel

import "azurpromilia/combat"

const (
	name          = "猛攻对决"
	requiredMarks = 3
	strengthPct   = .15
	graceMS       = 8000
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "onslaughtduel", Name: name, Role: "猛攻", Levels: levels,
		Parameters: map[string]float64{
			"requiredMarks": requiredMarks,
			"strengthPct":   strengthPct,
			"graceMS":       graceMS,
		},
	},
}

// 国服灵子 10239，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 72, Defense: 18, HP: 408, Strength: 38},
	10:  {Attack: 120, Defense: 30, HP: 682, Strength: 60},
	20:  {Attack: 174, Defense: 44, HP: 986, Strength: 82},
	30:  {Attack: 228, Defense: 57, HP: 1291, Strength: 103},
	40:  {Attack: 282, Defense: 71, HP: 1595, Strength: 125},
	50:  {Attack: 335, Defense: 84, HP: 1899, Strength: 147},
	60:  {Attack: 389, Defense: 98, HP: 2203, Strength: 168},
	70:  {Attack: 443, Defense: 111, HP: 2507, Strength: 190},
	80:  {Attack: 497, Defense: 125, HP: 2812, Strength: 212},
	90:  {Attack: 550, Defense: 138, HP: 3116, Strength: 233},
	100: {Attack: 604, Defense: 152, HP: 3420, Strength: 255},
}
