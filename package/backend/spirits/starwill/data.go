package starwill

import "azurpromilia/combat"

const (
	name   = "星之意志"
	energy = 1.6
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "starwill", Name: name, Role: "增幅", Levels: levels,
		Parameters: map[string]float64{
			"energy": energy,
		},
	},
}

// 国服灵子 10253，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 57, Defense: 12, HP: 288, AttackPct: 0.0252},
	10:  {Attack: 95, Defense: 20, HP: 481, AttackPct: 0.0395},
	20:  {Attack: 137, Defense: 29, HP: 696, AttackPct: 0.0538},
	30:  {Attack: 179, Defense: 38, HP: 910, AttackPct: 0.068},
	40:  {Attack: 221, Defense: 47, HP: 1125, AttackPct: 0.0823},
	50:  {Attack: 264, Defense: 56, HP: 1339, AttackPct: 0.0966},
	60:  {Attack: 306, Defense: 64, HP: 1554, AttackPct: 0.1109},
	70:  {Attack: 348, Defense: 73, HP: 1768, AttackPct: 0.1252},
	80:  {Attack: 390, Defense: 82, HP: 1983, AttackPct: 0.1394},
	90:  {Attack: 433, Defense: 91, HP: 2197, AttackPct: 0.1537},
	100: {Attack: 475, Defense: 100, HP: 2412, AttackPct: 0.168},
}
