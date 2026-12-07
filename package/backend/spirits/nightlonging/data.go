package nightlonging

import "azurpromilia/combat"

const (
	requiredMarks = 2
	heavyCritRate = .10
	heavyDamage   = .20
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "nightlonging", Name: "羽夜的思念", Role: "爆发", Levels: levels,
		Parameters: map[string]float64{
			"requiredMarks": requiredMarks,
			"heavyCritRate": heavyCritRate,
			"heavyDamage":   heavyDamage,
		},
	},
}

// 国服灵子 10071，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 78, Defense: 18, HP: 430, AttackPct: 0.036},
	10:  {Attack: 130, Defense: 30, HP: 718, AttackPct: 0.0564},
	20:  {Attack: 187, Defense: 43, HP: 1038, AttackPct: 0.0768},
	30:  {Attack: 245, Defense: 56, HP: 1358, AttackPct: 0.0972},
	40:  {Attack: 303, Defense: 69, HP: 1679, AttackPct: 0.1176},
	50:  {Attack: 361, Defense: 82, HP: 1999, AttackPct: 0.138},
	60:  {Attack: 419, Defense: 95, HP: 2319, AttackPct: 0.1584},
	70:  {Attack: 477, Defense: 109, HP: 2639, AttackPct: 0.1788},
	80:  {Attack: 534, Defense: 122, HP: 2960, AttackPct: 0.1992},
	90:  {Attack: 592, Defense: 135, HP: 3280, AttackPct: 0.2196},
	100: {Attack: 650, Defense: 148, HP: 3600, AttackPct: 0.24},
}
