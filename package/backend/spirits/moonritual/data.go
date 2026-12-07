package moonritual

import "azurpromilia/combat"

const (
	critRate           = .10
	rateMS             = 20000
	critDamagePerStack = .06
	stackMS            = 5000
	maxStacks          = 5
)

var Spirit = combat.Accessory{
	Rarity:  "金色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "moonritual", Name: "月下秘仪", Role: "猛攻", Levels: levels,
		Parameters: map[string]float64{"normalCritRate": critRate, "rateDurationMS": rateMS, "normalCritDamagePerStack": critDamagePerStack, "stackDurationMS": stackMS, "maxStacks": maxStacks},
	},
}

// 国服灵子 10154，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 78, Defense: 18, HP: 430, CritDamage: 0.075},
	10:  {Attack: 130, Defense: 30, HP: 718, CritDamage: 0.1175},
	20:  {Attack: 187, Defense: 43, HP: 1038, CritDamage: 0.16},
	30:  {Attack: 245, Defense: 56, HP: 1358, CritDamage: 0.2025},
	40:  {Attack: 303, Defense: 69, HP: 1679, CritDamage: 0.245},
	50:  {Attack: 361, Defense: 82, HP: 1999, CritDamage: 0.2875},
	60:  {Attack: 419, Defense: 95, HP: 2319, CritDamage: 0.33},
	70:  {Attack: 477, Defense: 109, HP: 2639, CritDamage: 0.3725},
	80:  {Attack: 534, Defense: 122, HP: 2960, CritDamage: 0.415},
	90:  {Attack: 592, Defense: 135, HP: 3280, CritDamage: 0.4575},
	100: {Attack: 650, Defense: 148, HP: 3600, CritDamage: 0.5},
}
