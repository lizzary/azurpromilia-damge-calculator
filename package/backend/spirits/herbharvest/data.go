package herbharvest

import "azurpromilia/combat"

const (
	name        = "药草大丰收"
	healHPRatio = .06
	critDamage  = .12
	durationMS  = 15000
)

var Spirit = combat.Accessory{
	Rarity:  "紫色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "herbharvest", Name: name, Role: "赋予", Levels: levels,
		Parameters: map[string]float64{"healHPRatio": healHPRatio, "critDamage": critDamage, "durationMS": durationMS},
	},
}

// 国服灵子 10107，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 57, Defense: 13, HP: 335, HPPct: 0.0338},
	10:  {Attack: 95, Defense: 22, HP: 560, HPPct: 0.0529},
	20:  {Attack: 138, Defense: 31, HP: 810, HPPct: 0.072},
	30:  {Attack: 180, Defense: 41, HP: 1060, HPPct: 0.0911},
	40:  {Attack: 222, Defense: 50, HP: 1309, HPPct: 0.1103},
	50:  {Attack: 265, Defense: 60, HP: 1559, HPPct: 0.1294},
	60:  {Attack: 307, Defense: 70, HP: 1809, HPPct: 0.1485},
	70:  {Attack: 350, Defense: 79, HP: 2059, HPPct: 0.1676},
	80:  {Attack: 392, Defense: 89, HP: 2308, HPPct: 0.1868},
	90:  {Attack: 435, Defense: 98, HP: 2558, HPPct: 0.2059},
	100: {Attack: 477, Defense: 108, HP: 2808, HPPct: 0.225},
}
