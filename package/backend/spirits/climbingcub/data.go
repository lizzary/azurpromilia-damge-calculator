package climbingcub

import "azurpromilia/combat"

const (
	name       = "攀高的幼崽"
	attackPct  = .10
	durationMS = 20000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "climbingcub", Name: name, Role: "赋予", Levels: levels,
		Parameters: map[string]float64{
			"attackPct":  attackPct,
			"durationMS": durationMS,
		},
	},
}

// 国服灵子 10170，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 59, Defense: 13, HP: 322, DefensePct: 0.027},
	10:  {Attack: 98, Defense: 22, HP: 539, DefensePct: 0.0423},
	20:  {Attack: 142, Defense: 31, HP: 779, DefensePct: 0.0576},
	30:  {Attack: 186, Defense: 41, HP: 1019, DefensePct: 0.0729},
	40:  {Attack: 229, Defense: 50, HP: 1259, DefensePct: 0.0882},
	50:  {Attack: 273, Defense: 60, HP: 1499, DefensePct: 0.1035},
	60:  {Attack: 317, Defense: 70, HP: 1739, DefensePct: 0.1188},
	70:  {Attack: 361, Defense: 79, HP: 1980, DefensePct: 0.1341},
	80:  {Attack: 404, Defense: 89, HP: 2220, DefensePct: 0.1494},
	90:  {Attack: 448, Defense: 98, HP: 2460, DefensePct: 0.1647},
	100: {Attack: 492, Defense: 108, HP: 2700, DefensePct: 0.18},
}
