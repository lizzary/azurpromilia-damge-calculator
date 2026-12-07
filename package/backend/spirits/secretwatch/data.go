package secretwatch

import "azurpromilia/combat"

const (
	name       = "暗中观察"
	attackPct  = .09
	durationMS = 8000
)

var Spirit = combat.Accessory{
	Rarity:  "紫色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "secretwatch", Name: name, Role: "赋予", Levels: levels,
		Parameters: map[string]float64{"attackPct": attackPct, "durationMS": durationMS},
	},
}

// 国服灵子 10132，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 55, Defense: 14, HP: 335, HPPct: 0.0338},
	10:  {Attack: 92, Defense: 24, HP: 560, HPPct: 0.0529},
	20:  {Attack: 133, Defense: 35, HP: 810, HPPct: 0.072},
	30:  {Attack: 174, Defense: 45, HP: 1060, HPPct: 0.0911},
	40:  {Attack: 215, Defense: 56, HP: 1309, HPPct: 0.1103},
	50:  {Attack: 257, Defense: 67, HP: 1559, HPPct: 0.1294},
	60:  {Attack: 298, Defense: 77, HP: 1809, HPPct: 0.1485},
	70:  {Attack: 339, Defense: 88, HP: 2059, HPPct: 0.1676},
	80:  {Attack: 380, Defense: 99, HP: 2308, HPPct: 0.1868},
	90:  {Attack: 421, Defense: 109, HP: 2558, HPPct: 0.2059},
	100: {Attack: 462, Defense: 120, HP: 2808, HPPct: 0.225},
}
