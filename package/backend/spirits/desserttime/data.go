package desserttime

import "azurpromilia/combat"

const (
	name          = "甜点时光"
	attackPct     = .10
	durationMS    = 16000
	blockWindowMS = 5000
)

var Spirit = combat.Accessory{
	Rarity:  "紫色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "desserttime", Name: name, Role: "增幅", Levels: levels,
		Parameters: map[string]float64{"attackPct": attackPct, "durationMS": durationMS, "blockWindowMS": blockWindowMS},
	},
}

// 国服灵子 10095，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 59, Defense: 14, HP: 309, AttackPct: 0.027},
	10:  {Attack: 98, Defense: 24, HP: 517, AttackPct: 0.0423},
	20:  {Attack: 142, Defense: 35, HP: 748, AttackPct: 0.0576},
	30:  {Attack: 186, Defense: 45, HP: 978, AttackPct: 0.0729},
	40:  {Attack: 229, Defense: 56, HP: 1209, AttackPct: 0.0882},
	50:  {Attack: 273, Defense: 67, HP: 1439, AttackPct: 0.1035},
	60:  {Attack: 317, Defense: 77, HP: 1670, AttackPct: 0.1188},
	70:  {Attack: 361, Defense: 88, HP: 1900, AttackPct: 0.1341},
	80:  {Attack: 404, Defense: 99, HP: 2131, AttackPct: 0.1494},
	90:  {Attack: 448, Defense: 109, HP: 2361, AttackPct: 0.1647},
	100: {Attack: 492, Defense: 120, HP: 2592, AttackPct: 0.18},
}
