package carefulbudget

import "azurpromilia/combat"

const (
	name                = "精打细算"
	earthDamagePerStack = .032
	durationMS          = 5000
	maxStacks           = 4
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "carefulbudget", Name: name, Role: "爆发", Levels: levels,
		Parameters: map[string]float64{
			"earthDamagePerStack": earthDamagePerStack,
			"durationMS":          durationMS,
			"maxStacks":           maxStacks,
		},
	},
}

// 国服灵子 10248，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 57, Defense: 14, HP: 322, AttackPct: 0.027},
	10:  {Attack: 95, Defense: 24, HP: 539, AttackPct: 0.0423},
	20:  {Attack: 138, Defense: 35, HP: 779, AttackPct: 0.0576},
	30:  {Attack: 180, Defense: 45, HP: 1019, AttackPct: 0.0729},
	40:  {Attack: 222, Defense: 56, HP: 1259, AttackPct: 0.0882},
	50:  {Attack: 265, Defense: 67, HP: 1499, AttackPct: 0.1035},
	60:  {Attack: 307, Defense: 77, HP: 1739, AttackPct: 0.1188},
	70:  {Attack: 350, Defense: 88, HP: 1980, AttackPct: 0.1341},
	80:  {Attack: 392, Defense: 99, HP: 2220, AttackPct: 0.1494},
	90:  {Attack: 435, Defense: 109, HP: 2460, AttackPct: 0.1647},
	100: {Attack: 477, Defense: 120, HP: 2700, AttackPct: 0.18},
}
