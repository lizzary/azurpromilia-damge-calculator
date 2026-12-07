package painless

import "azurpromilia/combat"

const (
	name       = "一点都不痛"
	attackPct  = .10
	durationMS = 20000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "painless", Name: name, Role: "赋予", Levels: levels,
		Parameters: map[string]float64{
			"attackPct":  attackPct,
			"durationMS": durationMS,
		},
	},
}

// 国服灵子 10175，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 57, Defense: 14, HP: 322, HPPct: 0.0338},
	10:  {Attack: 95, Defense: 24, HP: 539, HPPct: 0.0529},
	20:  {Attack: 138, Defense: 35, HP: 779, HPPct: 0.072},
	30:  {Attack: 180, Defense: 45, HP: 1019, HPPct: 0.0911},
	40:  {Attack: 222, Defense: 56, HP: 1259, HPPct: 0.1103},
	50:  {Attack: 265, Defense: 67, HP: 1499, HPPct: 0.1294},
	60:  {Attack: 307, Defense: 77, HP: 1739, HPPct: 0.1485},
	70:  {Attack: 350, Defense: 88, HP: 1980, HPPct: 0.1676},
	80:  {Attack: 392, Defense: 99, HP: 2220, HPPct: 0.1868},
	90:  {Attack: 435, Defense: 109, HP: 2460, HPPct: 0.2059},
	100: {Attack: 477, Defense: 120, HP: 2700, HPPct: 0.225},
}
