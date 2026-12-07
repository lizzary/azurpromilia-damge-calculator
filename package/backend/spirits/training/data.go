package training

import "azurpromilia/combat"

const (
	lightDamage = .25
	heavyDamage = .20
	durationMS  = 5000
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "training", Name: "修行中", Role: "爆发", Levels: levels,
		Parameters: map[string]float64{
			"lightDamage": lightDamage,
			"heavyDamage": heavyDamage,
			"durationMS":  durationMS,
		},
	},
}

// 国服灵子 10021，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 78, Defense: 19, HP: 417, CritDamage: 0.075},
	10:  {Attack: 130, Defense: 32, HP: 697, CritDamage: 0.1175},
	20:  {Attack: 187, Defense: 46, HP: 1007, CritDamage: 0.16},
	30:  {Attack: 245, Defense: 60, HP: 1318, CritDamage: 0.2025},
	40:  {Attack: 303, Defense: 75, HP: 1628, CritDamage: 0.245},
	50:  {Attack: 361, Defense: 89, HP: 1939, CritDamage: 0.2875},
	60:  {Attack: 419, Defense: 103, HP: 2250, CritDamage: 0.33},
	70:  {Attack: 477, Defense: 117, HP: 2560, CritDamage: 0.3725},
	80:  {Attack: 534, Defense: 132, HP: 2871, CritDamage: 0.415},
	90:  {Attack: 592, Defense: 146, HP: 3181, CritDamage: 0.4575},
	100: {Attack: 650, Defense: 160, HP: 3492, CritDamage: 0.5},
}
