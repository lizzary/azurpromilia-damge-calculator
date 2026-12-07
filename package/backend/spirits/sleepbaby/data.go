package sleepbaby

import "azurpromilia/combat"

const (
	name       = "安睡吧，宝贝"
	kiboDamage = .14
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "sleepbaby", Name: name, Levels: levels,
		Parameters: map[string]float64{
			"kiboDamage": kiboDamage,
		},
	},
}

// 国服灵子 10197，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 55, Defense: 12, HP: 301, AttackPct: 0.0252},
	10:  {Attack: 92, Defense: 20, HP: 503, AttackPct: 0.0395},
	20:  {Attack: 133, Defense: 29, HP: 727, AttackPct: 0.0538},
	30:  {Attack: 174, Defense: 38, HP: 951, AttackPct: 0.068},
	40:  {Attack: 215, Defense: 47, HP: 1175, AttackPct: 0.0823},
	50:  {Attack: 255, Defense: 56, HP: 1399, AttackPct: 0.0966},
	60:  {Attack: 296, Defense: 64, HP: 1623, AttackPct: 0.1109},
	70:  {Attack: 337, Defense: 73, HP: 1848, AttackPct: 0.1252},
	80:  {Attack: 378, Defense: 82, HP: 2072, AttackPct: 0.1394},
	90:  {Attack: 419, Defense: 91, HP: 2296, AttackPct: 0.1537},
	100: {Attack: 460, Defense: 100, HP: 2520, AttackPct: 0.168},
}
